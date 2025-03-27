package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Get default Values
// @Description Fetch default Values
// @Tags home
// @Description Fetch default Values
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} home.GetDefaultValueResDto
// @Router /user/home/get-default-Values [get]
func GetDefaultValues(c *fiber.Ctx) error {

	middlewareData := middleware.GetMiddlewareData(c)
	defaultValueColl := database.GetCollection("defaultValue")

	var defaultValue entity.DefaultValueEntity
	err := defaultValueColl.FindOne(ctx, bson.M{"userId": middlewareData.Id}).Decode(&defaultValue)
	if err == mongo.ErrNoDocuments {
		return c.Status(fiber.StatusOK).JSON(home.GetDefaultValueResDto{
			Status:  true,
			Message: "No default values found",
			Data:    home.DefaultValueRes{},
		})
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetDefaultValueResDto{
			Status:  false,
			Message: "Internal server error" + err.Error(),
		})
	}

	userRes := home.GetDefaultValueResDto{
		Status:  true,
		Message: "data fetched successfully",
		Data: home.DefaultValueRes{
			Id:                 defaultValue.Id,
			ApairyName:         defaultValue.ApairyName,
			BeekeeperInspector: defaultValue.BeekeeperInspector,
			HiveIdentifier:     defaultValue.HiveIdentifier,
			RegistrationNumber: defaultValue.RegistrationNumber,
		},
	}

	return c.Status(fiber.StatusOK).JSON(userRes)
}
