package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add kitt
// @Description add kitt
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body salesentry.AddKittReqDto true "add kitt"
// @Produce json
// @Success 200 {object} salesentry.AddKittResDto
// @Router /admin/salesEntry/add-kitt [post]
func AddKitt(c *fiber.Ctx) error {

	var (
		kittColl = database.GetCollection("misc")
		data     salesentry.AddKittReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddKittResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"_id": "kitt",
		"kitt": bson.M{
			"$regex":   "^" + data.KittType + "$",
			"$options": "i",
		},
	}

	count, err := kittColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "Failed to query existing kitt: " + err.Error(),
		})
	}

	if count > 0 {
		return c.Status(fiber.StatusConflict).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "This Kitt already exists",
		})
	}

	update := bson.M{
		"$addToSet": bson.M{
			"kitt": data.KittType,
		},
	}

	upsert := true
	_, err = kittColl.UpdateOne(ctx, bson.M{"_id": "kitt"}, update, &options.UpdateOptions{
		Upsert: &upsert,
	})
	if err != nil {
		return c.Status(500).JSON(salesentry.AddKittResDto{
			Status:  false,
			Message: "Failed to insert kitt data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddKittResDto{
		Status:  true,
		Message: "kitt added successfully",
		Kitt:    data.KittType,
	})
}
