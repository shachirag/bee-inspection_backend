package salesEntry

import (
	"context"
	"fmt"
	"os"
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
)

// @Summary add AddModelSkuFromExcelData
// @Description add AddModelSkuFromExcelData
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param file formData file false "excel file"
// @Produce json
// @Success 200 {object} salesentry.AddPlanFromExcelResDto
// @Router /admin/salesEntry/add-modelSkus-from-excel [post]
func AddModelSkuFromExcelData(c *fiber.Ctx) error {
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

	var documents []interface{}
	var conflictRows []string
	for i, row := range rows[1:] {
		if len(row) < 9 {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid Excel format: Missing required columns or data"),
			})
		}

		modelSkuCommonName := strings.TrimSpace(row[0])
		modelSkuName := strings.TrimSpace(row[1])
		sku := strings.TrimSpace(row[2])
		modelSkuUpc := strings.TrimSpace(row[3])
		modelSkuProductId := strings.TrimSpace(row[4])
		modelSkuKitt := strings.TrimSpace(row[5])
		modelSkuType := strings.TrimSpace(row[6])

		if len(row) <= 4 || row[4] == "" {
			conflictRows = append(conflictRows, fmt.Sprintf("Start date is mandatory and missing in row %d", i+1))
			continue
		}
		modelSkuStartDate := strings.TrimSpace(row[7])

		if len(row) <= 5 || row[5] == "" {
			conflictRows = append(conflictRows, fmt.Sprintf("End date is mandatory and missing in row %d", i+1))
			continue
		}
		modelSkuEndDate := strings.TrimSpace(row[8])

		if modelSkuCommonName == "" || modelSkuName == "" || sku == "" || modelSkuUpc == "" || modelSkuProductId == "" || modelSkuKitt == "" || modelSkuType == "" || modelSkuStartDate == "" || modelSkuEndDate == "" {
			conflictRows = append(conflictRows, fmt.Sprintf("Missing required data in row %d: %v", i+2, row))
			continue
		}

		startDate, err := time.Parse("01/02/2006", modelSkuStartDate)
		fmt.Println(startDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format in row: %v", err),
			})
		}

		endDate, err := time.Parse("01/02/2006", modelSkuEndDate)
		fmt.Println(startDate)

		if err != nil {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format in row: %v", err),
			})
		}

		filter := bson.M{
			"modelSku.sku": sku,
			"modelSku.upc": modelSkuUpc,
			"$or": []bson.M{
				{"modelSku.startDate": bson.M{"$lte": endDate, "$gte": startDate}},
				{"modelSku.endDate": bson.M{"$gte": startDate, "$lte": endDate}},
				{"modelSku.startDate": bson.M{"$lte": startDate}, "modelSku.endDate": bson.M{"$gte": endDate}},
				{"modelSku.startDate": bson.M{"$gte": startDate}, "modelSku.endDate": bson.M{"$lte": endDate}},
			},
			"isDeleted": false,
		}

		conflictCount, err := database.GetCollection("salesEntry").CountDocuments(ctx, filter)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: "Failed to check existing plans: " + err.Error(),
			})
		}

		if conflictCount > 0 {
			conflictRows = append(conflictRows, fmt.Sprintf(
				"A Model/Sku with the sku '%s' and upc '%s' already exists in the date range from '%s' to '%s'.",
				sku,
				modelSkuUpc,
				startDate.Format("02-01-2006"),
				endDate.Format("02-01-2006"),
			))
			continue
		}

		if err := checkAndUpdateKittMiscCollection(modelSkuKitt); err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to update kitt in misc collection: " + err.Error(),
			})
		}

		if err := checkAndUpdateeModelSkuTypesMiscCollection(modelSkuType); err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to update modelSkuTypes in misc collection: " + err.Error(),
			})
		}

		document := entity.SalesEntryEntity{
			Id:        primitive.NewObjectID(),
			Type:      "Model/SKU",
			IsDeleted: false,
			ModelSku: &entity.ModelSkuEntity{
				CommonName: modelSkuCommonName,
				Name:       modelSkuName,
				Sku:        sku,
				Upc:        modelSkuUpc,
				ProductId:  modelSkuProductId,
				Kitt:       modelSkuKitt,
				Type:       modelSkuType,
				StartDate:  startDate,
				EndDate:    endDate,
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		documents = append(documents, document)
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		if len(documents) > 0 {
			_, err := database.GetCollection("salesEntry").InsertMany(sessCtx, documents)
			if err != nil {
				return nil, err
			}
		}

		return nil, nil
	}

	if len(conflictRows) > 0 {
		return c.Status(400).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "Conflicts found in the uploaded Excel file",
			Errors:  conflictRows,
		})
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Model Skus added successfully",
	})
}

func checkAndUpdateeModelSkuTypesMiscCollection(modelSkuType string) error {
	miscCollection := database.GetCollection("misc")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"_id":           "modelSkuTypes",
		"modelSkuTypes": modelSkuType,
	}

	var result entity.ModelSkuTypesEntity
	err := miscCollection.FindOne(ctx, filter).Decode(&result)

	if err == nil {
		return nil
	}

	if err != mongo.ErrNoDocuments {
		return fmt.Errorf("failed to query misc collection: %w", err)
	}
	_, err = miscCollection.UpdateOne(ctx, bson.M{"_id": "modelSkuTypes"}, bson.M{"$addToSet": bson.M{"modelSkuTypes": modelSkuType}})
	if err != nil {
		return fmt.Errorf("failed to add new model sku type to misc collection: %w", err)
	}

	return nil
}

func checkAndUpdateKittMiscCollection(kitt string) error {
	miscCollection := database.GetCollection("misc")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"_id":  "kitt",
		"kitt": kitt,
	}

	var result entity.KittEntity
	err := miscCollection.FindOne(ctx, filter).Decode(&result)

	if err == nil {
		return nil
	}

	if err != mongo.ErrNoDocuments {
		return fmt.Errorf("failed to query misc collection: %w", err)
	}

	_, err = miscCollection.UpdateOne(ctx, bson.M{"_id": "kitt"}, bson.M{"$addToSet": bson.M{"kitt": kitt}})
	if err != nil {
		return fmt.Errorf("failed to add new kitt to misc collection: %w", err)
	}

	return nil
}
