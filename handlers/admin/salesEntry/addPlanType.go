package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add planType
// @Description add planType
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body salesentry.AddPlanTypeReqDto true "add planType"
// @Produce json
// @Success 200 {object} salesentry.AddPlanTypeResDto
// @Router /admin/salesEntry/add-planTypes [post]
func AddPlanTypes(c *fiber.Ctx) error {

	var (
		planTypeColl = database.GetCollection("misc")
		data         salesentry.AddPlanTypeReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"_id": "planTypes",
		"planTypes": bson.M{
			"$regex":   "^" + data.PlanType + "$",
			"$options": "i",
		},
	}

	count, err := planTypeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "Failed to query existing plan types: " + err.Error(),
		})
	}

	if count > 0 {
		return c.Status(fiber.StatusConflict).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "This Plan Type already exists",
		})
	}

	update := bson.M{
		"$addToSet": bson.M{
			"planTypes": data.PlanType,
		},
	}

	upsert := true
	_, err = planTypeColl.UpdateOne(ctx, bson.M{"_id": "planTypes"}, update, &options.UpdateOptions{
		Upsert: &upsert,
	})
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "Failed to insert planType data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddPlanTypeResDto{
		Status:  true,
		Message: "Plan Type added successfully",
		Type:    data.PlanType,
	})
}
