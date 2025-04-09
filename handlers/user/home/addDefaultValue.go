package homeHandlers

import (
	"context"
	"time"

	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Add or update default values
// @Tags home
// @Description Add or update default values for a user
// @Accept json
// @Param Authorization header string true "Authentication header"
// @Param user body home.AddDefaultValueReqDto true "Add or update default values"
// @Produce json
// @Success 200 {object} home.AddDefaultValueResDto
// @Router /user/home/add-default-values [post]
func AddDefaultValues(c *fiber.Ctx) error {
	var data home.AddDefaultValueReqDto

	middlewareData := middleware.GetMiddlewareData(c)

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	filter := bson.M{"userId": middlewareData.Id}

	update := bson.M{
		"$set": bson.M{
			"apairyName":         data.ApairyName,
			"beekeeperInspector": data.BeekeeperInspector,
			"hiveIdentifier":     data.HiveIdentifier,
			"registrationNumber": data.RegistrationNumber,
			"userId":             middlewareData.Id,
			"isDeleted":          false,
			"updatedAt":          time.Now().UTC(),
		},
		"$setOnInsert": bson.M{
			"createdAt": time.Now().UTC(),
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := database.GetCollection("defaultValue").UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to upsert default value: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(home.AddDefaultValueResDto{
		Status:  true,
		Message: "success",
	})
}
