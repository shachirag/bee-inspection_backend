package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add modelSku
// @Description add modelSku
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body salesentry.AddModelSkuTypesReqDto true "add modelSku"
// @Produce json
// @Success 200 {object} salesentry.AddModelSkuTypesResDto
// @Router /admin/salesEntry/add-portTypes [post]
func AddModelSku(c *fiber.Ctx) error {

	var (
		modelSkuColl = database.GetCollection("misc")
		data         salesentry.AddModelSkuTypesReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddModelSkuTypesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": "modelSkuTypes"}

	update := bson.M{
		"$addToSet": bson.M{
			"modelSkuTypes": bson.M{
				"$each": []string{data.ModelSkuTypes},
			},
		},
	}

	upsert := true
	_, err = modelSkuColl.UpdateOne(ctx, filter, update, &options.UpdateOptions{
		Upsert: &upsert,
	})
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to insert modelSkuTypes data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddModelSkuTypesResDto{
		Status:  true,
		Message: "ModelSku Types added successfully",
	})
}
