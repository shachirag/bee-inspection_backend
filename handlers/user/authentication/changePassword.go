package usersHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Change user Password
// @Description change user Password
// @Tags user
// @Accept application/json
// @Param Authorization header	string true	"Authentication header"
// @Param customer body users.ChangeUserPasswordReqDto true "Change password of user"
// @Produce json
// @Success 200 {object} users.SignupResponseDto
// @Router /user/profile/change-password [put]
func ChangeUserPassword(c *fiber.Ctx) error {

	var (
		userColl = database.GetCollection("user")
		data     users.ChangeUserPasswordReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)
	filter := bson.M{"_id": middlewareData.Id}

	result := userColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(users.SignupResponseDto{
				Status:  false,
				Message: "user not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Error by finding user ",
		})
	}

	var user entity.UserEntity
	err = result.Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Failed to decode user data: " + err.Error(),
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data.CurrentPassword))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Current password is incorrect",
		})
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Failed to hash the new password",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := userColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Failed to update user password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "User not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(users.SignupResponseDto{
		Status:  true,
		Message: "User password updated successfully",
	})
}
