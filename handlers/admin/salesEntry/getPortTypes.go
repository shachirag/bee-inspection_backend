package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch portTypes
// @Description Fetch portTypes
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} salesentry.PortTypesResDto
// @Router /admin/salesEntry/get-portTypes [get]
func FetchPortTypes(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var portTypesEntity entity.PortTypesEntity
	portTypesFilter := bson.M{"_id": "portTypes"}

	err := miscColl.FindOne(ctx, portTypesFilter).Decode(&portTypesEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.PortTypesResDto{
				Status:  false,
				Message: "No port Types found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.PortTypesResDto{
			Status:  false,
			Message: "Failed to fetch port Types data: " + err.Error(),
		})
	}

	if len(portTypesEntity.PortTypes) == 0 {
		return c.Status(fiber.StatusOK).JSON(salesentry.PortTypesResDto{
			Status:  true,
			Message: "No port Types found",
			Data:    []string{},
		})
	}

	response := salesentry.PortTypesResDto{
		Status:  true,
		Message: "Port Types fetched successfully",
		Data:    portTypesEntity.PortTypes,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
