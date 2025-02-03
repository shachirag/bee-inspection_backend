package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func TempUpdateIncident1(c *fiber.Ctx) error {
	var (
		tempColl = database.GetCollection("user")
	)

	filter := bson.M{
		"role": "masterAgent",
	}

	update := bson.M{
		"$set": bson.M{"masterAgent.landline": ""},
	}

	_, err := tempColl.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to delete duplicates: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Duplicate records removed successfully",
	})
}
