package incidentsHandlers

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary export incidents
// @Description export incidents
// @Tags admin
// @Accept multipart/form-data
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} incident.ExportIncidentResDto
// @Router /admin/incidents/export-incidents [post]
func ExportIncidents(c *fiber.Ctx) error {

	incidentColl := database.GetCollection("incident")

	var incidents []entity.IncidentEntity
	var userIds []string
	cursor, err := incidentColl.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to get incidents",
		})
	}

	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var incidentData entity.IncidentEntity
		if err := cursor.Decode(&incidentData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
				Status:  false,
				Message: "failed to decode incidents",
			})
		}
		incidents = append(incidents, incidentData)
		userIds = append(userIds, incidentData.UserId)
	}

	fileBuffer, err := createExcelFile(incidents)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to create excel file",
		})
	}

	fileName := "excelFile.xlsx"
	if err := os.WriteFile(fileName, fileBuffer.Bytes(), 0644); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to save Excel file",
		})
	}

	file, err := os.Open(fileName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to open excel file",
		})
	}
	defer file.Close()

	exportTime := time.Now().UTC()
	id := primitive.NewObjectID()
	fileName = fmt.Sprintf("exportFile/%v-incidents-%s.xlsx", id.Hex(), exportTime)

	csvPath, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to upload to S3",
		})
	}

	fmt.Println("uploaded successfully", csvPath)

	return c.Status(fiber.StatusOK).JSON(incident.ExportIncidentResDto{
		Status:       false,
		Message:      "Incidents Exported Successfully",
		ExportedFile: csvPath,
	})
}

func createExcelFile(incidents []entity.IncidentEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)

	headers := []string{"Type", "Brand", "Phone", "Esn", "Sim", "Short Desc", "Long Desc", "Date", "Paste Screenshots", "Upload Media"}
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", string('A'+i))
		f.SetCellValue(sheetName, cell, header)
	}

	for row, incident := range incidents {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row+2), incident.Type)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row+2), incident.Brand)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row+2), incident.Number)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row+2), incident.Esn)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row+2), incident.Sim)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row+2), incident.ShortDescription)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row+2), incident.LongDescription)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row+2), incident.CreatedAt.Format(time.DateOnly))
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row+2), strings.Join(incident.PasteScreenshots, ","))
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row+2), strings.Join(incident.UploadMedia, ","))
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}
