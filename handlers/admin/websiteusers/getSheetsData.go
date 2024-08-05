package websiteUsersHandlers

import (
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch sheets data
// @Description Fetch sheets data
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} websiteUsers.GetSheetsResDto
// @Router /admin/get-sheets-data [get]
func FetchSheetsData(c *fiber.Ctx) error {

	var sheets entity.SheetsEntity

	miscColl := database.GetCollection("misc")
	err := miscColl.FindOne(ctx, bson.M{"_id": "sheetId"}).Decode(&sheets)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.GetSheetsResDto{
			Status:  false,
			Message: "Failed to fetch sheets from MongoDB: " + err.Error(),
		})
	}

	sheetsResponse := make([]websiteUsers.SheetsResponse, len(sheets.Sheets))
	for i, sheet := range sheets.Sheets {
		sheetsResponse[i] = websiteUsers.SheetsResponse{
			ModifiedDateTime: sheet.ModifiedDateTime,
			Name:             sheet.Name,
			SheetId:          sheet.SheetId,
			SheetName:        sheet.SheetName,
		}
	}

	return c.Status(fiber.StatusOK).JSON(websiteUsers.GetSheetsResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data:    sheetsResponse,
	})
}
