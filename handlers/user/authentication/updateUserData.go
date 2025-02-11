package usersHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	users "bee_inspection/dto/user/auth"

	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Update Customer
// @Description Update Customer
// @Tags user
// @Accept multipart/form-data
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param customer body users.EditUserReqDto true "Update data of customer"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/profile/update-user-data [put]
func UpdateUserData(c *fiber.Ctx) error {

	var (
		userColl = database.GetCollection("user")
		data     users.EditUserReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)
	filter := bson.M{"_id": middlewareData.Id}

	update := bson.M{
		"$set": bson.M{
			"userName":  data.UserName,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := userColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "failed to update user",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "no user found",
		})
	}

	response := users.UserPasswordResDto{
		Status:  true,
		Message: "Successfully updated user data",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
