package homeHandlers

import (
	"context"
	"time"

	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary Add default value
// @Tags home
// @Description Add Incident
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param user body home.AddDefaultValueReqDto true "add default value"
// @Produce json
// @Success 200 {object} home.AddDefaultValueResDto
// @Router /user/home/add-default-values [post]
func AddDefaultValues(c *fiber.Ctx) error {

	var (
		data             home.AddDefaultValueReqDto
		defaultValueData entity.DefaultValueEntity
	)

	middlewareData := middleware.GetMiddlewareData(c)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	counts, err := database.GetCollection("defaultValue").CountDocuments(ctx, bson.M{"userId": middlewareData.Id, "isDeleted": false})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetDefaultValueResDto{
			Status:  false,
			Message: "failed to get counts",
		})
	}

	if counts > 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetDefaultValueResDto{
			Status:  false,
			Message: "yo have already added your default values",
		})
	}

	defaultValueData = entity.DefaultValueEntity{
		Id:                 primitive.NewObjectID(),
		ApairyName:         data.ApairyName,
		BeekeeperInspector: data.BeekeeperInspector,
		HiveIdentifier:     data.HiveIdentifier,
		UserId:             middlewareData.Id,
		RegistrationNumber: data.RegistrationNumber,
		IsDeleted:          false,
		UpdatedAt:          time.Now().UTC(),
		CreatedAt:          time.Now().UTC(),
	}

	_, err = database.GetCollection("defaultValue").InsertOne(ctx, defaultValueData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to add defualt value: " + err.Error(),
		})
	}

	fitnessRes := home.AddDefaultValueResDto{
		Status:  true,
		Message: "Default values added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}
