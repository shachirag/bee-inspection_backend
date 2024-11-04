package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch planTypes
// @Description Fetch planTypes
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} salesentry.PlanTypesResDto
// @Router /admin/salesEntry/get-portTypes [get]
func FetchPlanTypes(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var planTypesEntity entity.PlanTypesEntity
	planTypesFilter := bson.M{"_id": "planTypes"}

	err := miscColl.FindOne(ctx, planTypesFilter).Decode(&planTypesEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.PlanTypesResDto{
				Status:  false,
				Message: "No plan Types found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.PlanTypesResDto{
			Status:  false,
			Message: "Failed to fetch plan Types data: " + err.Error(),
		})
	}

	if len(planTypesEntity.PlanTypes) == 0 {
		return c.Status(fiber.StatusOK).JSON(salesentry.PlanTypesResDto{
			Status:  true,
			Message: "No plan Types found",
			Data:    []string{},
		})
	}

	response := salesentry.PlanTypesResDto{
		Status:  true,
		Message: "Plan Types fetched successfully",
		Data:    planTypesEntity.PlanTypes,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
