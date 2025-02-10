package usersHandlers

import (
	"bee_inspection/database"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"
	"bee_inspection/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Reset User Password after OTP Verification
// @Description Reset User password after OTP verification using the new password and confirm password
// @Tags user
// @Accept application/json
// @Param user body users.ResetPasswordAfterOtpReqDto true "Reset user password after OTP verification"
// @Produce json
// @Success 200 {object} users.SignupResponseDto
// @Router /user/reset-password [Put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		data     users.ResetPasswordAfterOtpReqDto
		user     entity.UserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "failed to parse data:" + err.Error(),
		})
	}

	filter := bson.M{
		"email":     primitive.Regex{Pattern: data.Email, Options: "i"},
		"isDeleted": false,
	}

	err = userColl.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(users.SignupResponseDto{
				Status:  false,
				Message: "No user found",
			})
		}

		return c.Status(500).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	_, err = userColl.UpdateOne(ctx, bson.M{"_id": user.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return c.Status(500).JSON(users.SignupResponseDto{
			Status:  false,
			Message: "Failed to update password in the database: " + err.Error(),
		})
	}

	return c.Status(200).JSON(users.SignupResponseDto{
		Status:  true,
		Message: "Password updated successfully",
	})
}
