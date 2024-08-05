package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update incident
// @Description Update incident
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body incident.UpdateIncidentReqDto true "Update data of Incident"
// @Param incidentId query string true "incidentId"
// @Produce json
// @Success 200 {object} incident.UpdateIncidentResDto
// @Router /admin/incidents/update-incident [put]
func UpdateIncident(c *fiber.Ctx) error {

	var (
		incidentColl = database.GetCollection("incident")
		data         incident.UpdateIncidentReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	incidentId := c.Query("incidentId", "")
	if incidentId == "" {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "incidentId is mandatory",
		})
	}

	id, err := primitive.ObjectIDFromHex(incidentId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "incidentId is mandatory",
		})
	}

	filter := bson.M{"_id": id}

	update := bson.M{
		"$set": bson.M{
			"brand":            data.Brand,
			"number":           data.Number,
			"type":             data.Type,
			"esn":              data.Esn,
			"sim":              data.Sim,
			"longDescription":  data.LongDescription,
			"shortDescription": data.ShortDescription,
			"updatedAt":        time.Now().UTC(),
		},
	}

	updateRes, err := incidentColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to update incident data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "incident not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Incident updated successfully",
	})
}
