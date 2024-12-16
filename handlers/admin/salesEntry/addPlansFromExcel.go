package salesEntry

import (
	"context"
	"fmt"
	"os"
	"strconv"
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

	for rowIndex, row := range rows[1:] {
		if len(row) < 5 {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid data in row (missing columns): %v", row),
			})
		}

		planName := row[0]
		planCode := row[1]
		planValue := row[2]
		planType := row[3]

		if len(row) <= 4 || row[4] == "" {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Start date is mandatory and missing in row %d", rowIndex+1),
			})
		}
		planStartDate := row[4]

		if len(row) <= 5 || row[5] == "" {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("End date is mandatory and missing in row %d", rowIndex+1),
			})
		}
		planEndDate := row[5]

		planValueFloat, err := strconv.ParseFloat(planValue, 64)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid plan value format in row: %v", err),
			})
		}

		startDate, err := time.Parse("01-02-2006", planStartDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format in row: %v", err),
			})
		}

		endDate, err := time.Parse("01-02-2006", planEndDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format in row: %v", err),
			})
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
		}

		conflictCount, err := salesEntryCollection.CountDocuments(ctx, filter)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: "Failed to check existing plans: " + err.Error(),
			})
		}

		fmt.Println(conflictCount)

		if conflictCount > 0 {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status: false,
				Message: fmt.Sprintf(
					"A plan with the name '%s' and code '%s' already exists in the date range from '%s' to '%s'.",
					planName,
					planCode,
					startDate,
					endDate,
				),
			})
		}

		if err := checkAndUpdateMiscCollection(planType); err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Failed to update misc collection for plan type '%s': %v", planType, err),
			})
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
				StartDate: startDate,
				EndDate:   endDate,
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		_, err = salesEntryCollection.InsertOne(ctx, document)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Failed to insert plan '%s' into database: %v", planName, err),
			})
		}

		currentSerialNumber -= decrementStep
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Plans added successfully",
	})
}

func checkAndUpdateMiscCollection(planType string) error {
	miscCollection := database.GetCollection("misc")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var result entity.PlanEntity
	err := miscCollection.FindOne(ctx, bson.M{"_id": "planTypes"}).Decode(&result)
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
