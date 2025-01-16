package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func TempUpdateIncident(c *fiber.Ctx) error {

	var (
		tempColl = database.GetCollection("dealer")
	)

	filter := bson.M{}

	update := bson.M{
		"$unset": bson.M{
			"salesPermissions": "",
		},
	}

	updateRes, err := tempColl.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to update data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "data not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Success",
	})
}
