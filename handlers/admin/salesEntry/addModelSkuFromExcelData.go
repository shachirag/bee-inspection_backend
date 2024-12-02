package salesEntry

import (
	"fmt"
	"os"
	"strings"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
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

	for i, row := range rows[1:] {
		if len(row) < 7 {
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

		if modelSkuCommonName == "" || modelSkuName == "" || sku == "" || modelSkuUpc == "" || modelSkuProductId == "" || modelSkuKitt == "" || modelSkuType == "" {
			return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: fmt.Sprintf("Missing required data in row %d: %v", i+2, row),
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
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		documents = append(documents, document)
	}

	if len(documents) > 0 {
		_, err := database.GetCollection("salesEntry").InsertMany(ctx, documents)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to insert model/skus into database: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Model Skus added successfully",
	})
}
