package salesEntry

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add AddPlanFromExcelData
// @Description add AddPlanFromExcelData
// @Tags admin
// @Accept json
// @Param Authorization header string true "Authentication header"
// @Param file formData file false "excel file"
// @Produce json
// @Success 200 {object} salesentry.AddPlanFromExcelResDto
// @Router /admin/salesEntry/add-plans-from-excel [post]
func AddPlanFromExcelData(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to parse form data: " + err.Error(),
		})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "No file uploaded",
		})
	}

	filePath := fmt.Sprintf("%s/uploaded_excel.xlsx", os.TempDir())

	if err := c.SaveFile(files[0], filePath); err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to save uploaded file: " + err.Error(),
		})
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to open Excel file: " + err.Error(),
		})
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to read rows from Excel file: " + err.Error(),
		})
	}

	if len(rows) < 2 || len(rows[0]) < 5 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Invalid Excel format: Missing required columns or data",
		})
	}

	salesEntryCollection := database.GetCollection("salesEntry")

	var smallestSerialNumber int32
	filter := bson.M{"type": "Plan", "serialNumber": bson.M{"$ne": nil}}
	opts := options.FindOne().SetSort(bson.M{"serialNumber": 1})

	var result entity.SalesEntryEntity
	err = salesEntryCollection.FindOne(ctx, filter, opts).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			smallestSerialNumber = 1
		} else {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to fetch smallest serial number: " + err.Error(),
			})
		}
	} else {
		if result.SerialNumber != nil {
			smallestSerialNumber = *result.SerialNumber
		} else {
			smallestSerialNumber = 1
		}
	}

	decrementStep := int32(1)
	currentSerialNumber := smallestSerialNumber - decrementStep

	var errorMessages []string

	for rowIndex, row := range rows[1:] {
		if len(row) < 5 {
			errorMessages = append(errorMessages, fmt.Sprintf("Invalid data in row %d: missing required columns", rowIndex+2))
			continue
		}

		planName := strings.TrimSpace(row[0])
		planCode := strings.TrimSpace(row[1])
		planValue := strings.TrimSpace(row[2])
		planType := strings.TrimSpace(row[3])

		if len(row) <= 4 || row[4] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Start date is mandatory and missing in row %d", rowIndex+1))
			continue
		}

		if len(row) <= 5 || row[5] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("End date is mandatory and missing in row %d", rowIndex+1))
			continue
		}

		startDate, err := getExcelDate(strings.TrimSpace(row[4]))
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Invalid start date format in row %d: %v", rowIndex+2, err))
			continue
		}

		endDate, err := getExcelDate(strings.TrimSpace(row[5]))
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Invalid end date format in row %d: %v", rowIndex+1, err))
			continue
		}

		planValueFloat, err := strconv.ParseFloat(planValue, 64)
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Invalid plan value format in row %d: %v", rowIndex+1, err))
			continue
		}

		filter := bson.M{
			"plan.name": planName,
			"plan.code": planCode,
			"$or": []bson.M{
				{"plan.startDate": bson.M{"$lte": endDate, "$gte": startDate}},
				{"plan.endDate": bson.M{"$gte": startDate, "$lte": endDate}},
				{"plan.startDate": bson.M{"$lte": startDate}, "plan.endDate": bson.M{"$gte": endDate}},
				{"plan.startDate": bson.M{"$gte": startDate}, "plan.endDate": bson.M{"$lte": endDate}},
			},
			"isDeleted": false,
		}

		conflictCount, err := salesEntryCollection.CountDocuments(ctx, filter)
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Failed to check conflicts in row %d: %v", rowIndex+2, err))
			continue
		}

		if conflictCount > 0 {
			errorMessages = append(errorMessages, fmt.Sprintf(
				"A plan with the name '%s' and code '%s' already exists in the date range from '%s' to '%s' (row %d).",
				planName,
				planCode,
				startDate.Format("02-01-2006"),
				endDate.Format("02-01-2006"),
				rowIndex+2,
			))
			continue
		}

		if err := checkAndUpdateMiscCollection(planType); err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Failed to update misc collection in row %d: %v", rowIndex+2, err))
			continue
		}

		document := entity.SalesEntryEntity{
			Id:           primitive.NewObjectID(),
			Type:         "Plan",
			SerialNumber: &currentSerialNumber,
			IsDeleted:    false,
			Plan: &entity.PlanEntity{
				Name:      planName,
				Code:      planCode,
				Value:     planValueFloat,
				Type:      planType,
				StartDate: *startDate,
				EndDate:   *endDate,
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		_, err = salesEntryCollection.InsertOne(ctx, document)
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Failed to insert plan '%s' into database (row %d): %v", planName, rowIndex+2, err))
			continue
		}

		currentSerialNumber -= decrementStep
	}

	if len(errorMessages) > 0 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Some rows failed to process",
			Errors:  errorMessages,
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Plans added successfully",
	})

}

func getExcelDate(dateStr string) (*time.Time, error) {
	dateStrFinal := strings.ReplaceAll(strings.TrimSpace(dateStr), "-", "/")
	dateArr := strings.Split(dateStrFinal, "/")
	if len(dateArr) != 3 {
		return nil, errors.New("invalid date format: expected")
	}
	yearStr := dateArr[2]
	if len(yearStr) == 2 {
		yearStr = "20" + yearStr
	}
	dateFinal := dateArr[0] + "/" + dateArr[1] + "/" + yearStr
	finalDate, err := time.Parse("01/02/2006", dateFinal)
	if err != nil {
		return nil, errors.New("failed to parse date: " + err.Error())
	}

	return &finalDate, nil
}

func checkAndUpdateMiscCollection(planType string) error {
	miscCollection := database.GetCollection("misc")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"_id":       "planTypes",
		"planTypes": planType,
	}
	var result entity.PlanEntity
	err := miscCollection.FindOne(ctx, filter).Decode(&result)
	if err == nil {
		return nil
	}

	if err != mongo.ErrNoDocuments {
		return fmt.Errorf("failed to query misc collection: %w", err)
	}

	_, err = miscCollection.UpdateOne(ctx, bson.M{"_id": "planTypes"}, bson.M{"$addToSet": bson.M{"planTypes": planType}})
	if err != nil {
		return fmt.Errorf("failed to add new planType to misc collection: %w", err)
	}

	return nil
}
