package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add portType
// @Description add portType
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body salesentry.AddPortTypeReqDto true "add portType"
// @Produce json
// @Success 200 {object} salesentry.AddPortTypeResDto
// @Router /admin/salesEntry/add-portTypes [post]
func AddPortTypes(c *fiber.Ctx) error {

	var (
		portTypeColl = database.GetCollection("misc")
		data         salesentry.AddPortTypeReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPortTypeResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"_id": "portTypes",
		"portTypes": bson.M{
			"$regex":   "^" + data.PortType + "$",
			"$options": "i",
		},
	}

	count, err := portTypeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "Failed to query existing port types: " + err.Error(),
		})
	}

	if count > 0 {
		return c.Status(fiber.StatusConflict).JSON(salesentry.AddPlanTypeResDto{
			Status:  false,
			Message: "This Port Type already exists",
		})
	}

	update := bson.M{
		"$addToSet": bson.M{
			"portTypes": data.PortType,
		},
	}

	upsert := true
	_, err = portTypeColl.UpdateOne(ctx, bson.M{"_id": "portTypes"}, update, &options.UpdateOptions{
		Upsert: &upsert,
	})
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPortTypeResDto{
			Status:  false,
			Message: "Failed to insert portType data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddPortTypeResDto{
		Status:  true,
		Message: "Port Type added successfully",
		Type:    data.PortType,
	})
}
