package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch kitt
// @Description Fetch kitt
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} salesentry.KittResDto
// @Router /admin/salesEntry/get-kitt [get]
func FetchKittTypes(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var kittEntity entity.KittEntity
	kittFilter := bson.M{"_id": "kitt"}

	err := miscColl.FindOne(ctx, kittFilter).Decode(&kittEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.KittResDto{
				Status:  false,
				Message: "No kitt found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.KittResDto{
			Status:  false,
			Message: "Failed to fetch kitt data: " + err.Error(),
		})
	}

	if len(kittEntity.Kitt) == 0 {
		return c.Status(fiber.StatusOK).JSON(salesentry.KittResDto{
			Status:  true,
			Message: "No kitt found",
			Data:    []string{},
		})
	}

	response := salesentry.KittResDto{
		Status:  true,
		Message: "kitt fetched successfully",
		Data:    kittEntity.Kitt,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
