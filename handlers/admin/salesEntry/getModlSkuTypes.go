package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch modelSkuTypes
// @Description Fetch modelSkuTypes
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} salesentry.ModelSkuTypesResDto
// @Router /admin/salesEntry/get-modelSkuTypes [get]
func FetchModelSkuTypes(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var modelSkusEntity entity.ModelSkuTypesEntity
	modelSkusFilter := bson.M{"_id": "modelSkuTypes"}

	err := miscColl.FindOne(ctx, modelSkusFilter).Decode(&modelSkusEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.ModelSkuTypesResDto{
				Status:  false,
				Message: "No modelSku found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.ModelSkuTypesResDto{
			Status:  false,
			Message: "Failed to fetch modelSku data: " + err.Error(),
		})
	}

	if len(modelSkusEntity.ModelSkuTypes) == 0 {
		return c.Status(fiber.StatusOK).JSON(salesentry.ModelSkuTypesResDto{
			Status:  true,
			Message: "No model sku Types found",
			Data:    []string{},
		})
	}

	response := salesentry.ModelSkuTypesResDto{
		Status:  true,
		Message: "ModelSku fetched successfully",
		Data:    modelSkusEntity.ModelSkuTypes,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
