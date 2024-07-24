package incidentHandlers

import (
	"tbvAssistant/database"
	incidents "tbvAssistant/dto/customer/incident"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch brands and types
// @Description Fetch brands and types
// @Tags customer
// @Accept application/json
// @Produce json
// @Success 200 {object} incidents.GetBrandsAndTypesResDto
// @Router /customer/incidents/get-brands-types [get]
func FetchbrandsAndTypes(c *fiber.Ctx) error {

	var brands entity.BrandsEntity

	miscColl := database.GetCollection("misc")
	err := miscColl.FindOne(ctx, bson.M{"_id": "brands"}).Decode(&brands)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incidents.GetBrandsAndTypesResDto{
			Status:  false,
			Message: "Failed to fetch brands from MongoDB: " + err.Error(),
		})
	}

	var incidentTypes entity.IncidentTypesEntity
	err = miscColl.FindOne(ctx, bson.M{"_id": "incidentTypes"}).Decode(&incidentTypes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incidents.GetBrandsAndTypesResDto{
			Status:  false,
			Message: "Failed to fetch incidentTpes from MongoDB: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(incidents.GetBrandsAndTypesResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data: incidents.BrandsAndTypesResponse{
			Brands:        brands.Brands,
			IncidentTypes: incidentTypes.IncidentTypes,
		},
	})
}
