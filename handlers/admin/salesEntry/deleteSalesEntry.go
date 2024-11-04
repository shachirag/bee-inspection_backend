package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary delete salesEntry
// @Description delete salesEntry
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param salesEntryId query string true "salesEntryId"
// @Produce json
// @Success 200 {object} salesentry.DeleteSalesEntryResDto
// @Router /admin/salesEntry/delete [delete]
func DeleteSalesEntry(c *fiber.Ctx) error {

	var (
		salesEntryColl = database.GetCollection("salesEntry")
	)

	salesEntryId := c.Query("salesEntryId", "")
	if salesEntryId == "" {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.DeleteSalesEntryResDto{
			Status:  false,
			Message: "salesEntryId is mandatory",
		})
	}

	id, err := primitive.ObjectIDFromHex(salesEntryId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.DeleteSalesEntryResDto{
			Status:  false,
			Message: "salesEntryId is mandatory",
		})
	}

	filter := bson.M{
		"_id": id,
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := salesEntryColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.DeleteSalesEntryResDto{
			Status:  false,
			Message: "Failed to update salesEntry data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.DeleteSalesEntryResDto{
			Status:  false,
			Message: "Sales Entry not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.DeleteSalesEntryResDto{
		Status:  true,
		Message: "Deleted Successfully",
	})
}
