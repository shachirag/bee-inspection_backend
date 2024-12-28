package sales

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

func ExportSaleByStore(c *fiber.Ctx) error {
	storeId := c.Query("storeId")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "storeId is required",
		})
	}

	storeObjectID, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Invalid storeId format",
		})
	}

	incidentColl := database.GetCollection("sale")

	var incidents []entity.SalesEntity
	filter := bson.M{"store.id": storeObjectID}
	cursor, err := incidentColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to get sale " + err.Error(),
		})
	}

	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var incidentData entity.SalesEntity
		if err := cursor.Decode(&incidentData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
				Status:  false,
				Message: "failed to decode sales",
			})
		}
		incidents = append(incidents, incidentData)
	}

	fileBuffer, err := createExcelFileByStore(incidents)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to create excel file: " + err.Error(),
		})
	}

	fileName := "user_sales.xlsx"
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
	fileName = fmt.Sprintf("exportFile/%v-store-%s.xlsx", id.Hex(), exportTime)

	csvPath, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to upload to S3",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.ExportIncidentResDto{
		Status:       true,
		Message:      "Sales Exported Successfully",
		ExportedFile: csvPath,
	})
}

func createExcelFileByStore(incidents []entity.SalesEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)

	if len(incidents) == 0 {
		return nil, fmt.Errorf("no incidents to export")
	}

	headers := []string{"CustomerFirstName", "CustomerLastName", "CustomerEmail", "CustomerAddress", "DisplayDate", "LineNumber", "Plan", "Number", "ModelSku", "Imei", "Sim", "Carrier", "Port", "Today", "Monthly", "Pin", "Notes", "VpOrderNumber", "IdVerify", "AutoPay"}
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", columnNumberToName(i+1))
		f.SetCellValue(sheetName, cell, header)
	}

	boldStyle, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 12.00}})
	if err != nil {
		return nil, err
	}

	for i, header := range headers {
		cell := fmt.Sprintf("%s1", columnNumberToName(i+1))
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, boldStyle)
	}

	maxWidths := make([]int, len(headers))
	for i, header := range headers {
		maxWidths[i] = len(header) + 2
	}

	groupedIncidents := make(map[string][]entity.SalesEntity)
	for _, incident := range incidents {
		key := fmt.Sprintf("%s|%s|%s|%s",
			incident.Customer.FirstName,
			incident.Customer.LastName,
			incident.Customer.Email,
			incident.Customer.Address,
		)
		groupedIncidents[key] = append(groupedIncidents[key], incident)
	}

	row := 2
	for customerKey, customerIncidents := range groupedIncidents {
		customerData := strings.Split(customerKey, "|")
		customerFirstName, customerLastName, customerEmail, customerAddress := customerData[0], customerData[1], customerData[2], customerData[3]

		for _, incident := range customerIncidents {
			values := []string{
				customerFirstName,
				customerLastName,
				customerEmail,
				customerAddress,
				incident.DisplayedDate.Format("01/02/2006"),
				incident.Line,
				incident.Plan.Name,
				incident.Number,
				incident.ModelSku.CommonName,
				fmt.Sprintf("%d", incident.Imei),
				fmt.Sprintf("%d", incident.Sim),
				incident.Career.Name,
				incident.Port.Name,
				fmt.Sprintf("%.2f", incident.Today),
				fmt.Sprintf("%.2f", incident.Monthly),
				*incident.Pins,
				*incident.Notes,
				fmt.Sprintf("%d", incident.VpOrderNumber),
				func() string {
					if incident.IdVerify {
						return "Yes"
					}
					return "No"
				}(),
				func() string {
					if incident.Autopay {
						return "Yes"
					}
					return "No"
				}(),
			}

			for col, value := range values {
				cell := fmt.Sprintf("%s%d", columnNumberToName(col+1), row)
				f.SetCellValue(sheetName, cell, value)
				if len(value)+2 > maxWidths[col] {
					maxWidths[col] = len(value) + 2
				}
			}
			row++
		}
	}

	for i, width := range maxWidths {
		if width > 255 {
			width = 255
		}
		err := f.SetColWidth(sheetName, columnNumberToName(i+1), columnNumberToName(i+1), float64(width))
		if err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}
func columnNumberToName(n int) string {
	result := ""
	for n > 0 {
		n--
		result = string(rune('A'+n%26)) + result
		n /= 26
	}
	return result
}
