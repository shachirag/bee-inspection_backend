package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/user/home"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary delete inspection
// @Description delete inspection
// @Tags usehomer
// @Param user body home.AddDefaultValueReqDto true "add default value"
// @Accept json
// @Produce json
// @Success 200 {object} home.DeleteInspectionResDto
// @Router /user/home/delete-inspection [delete]
func DeleteInspection(c *fiber.Ctx) error {

	var (
		inspectionColl = database.GetCollection("inspection")
		data           home.DeleteInspectionReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.DeleteInspectionResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	filter := bson.M{
		"_id": bson.M{
			"$in": data.InspectionIds,
		},
	}

	updateRes, err := inspectionColl.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.DeleteInspectionResDto{
			Status:  false,
			Message: "failed to delete inspection",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(home.DeleteInspectionResDto{
			Status:  false,
			Message: "no inspection found",
		})
	}

	response := home.DeleteInspectionResDto{
		Status:  true,
		Message: "inspection deleted successfully",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
