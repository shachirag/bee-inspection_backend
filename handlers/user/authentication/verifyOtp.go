package usersHandlers

import (
	"bee_inspection/database"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Verify user OTP
// @Description Verify the entered 6 digit OTP
// @Tags user
// @Accept application/json
// @Param user body users.VerifyOtpReqDto true "Verify 6 digit OTP"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/verify-otp [post]
func VerifyOtp(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    users.VerifyOtpReqDto
		otpData entity.OtpEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Please enter the OTP",
		})
	}

	err = otpColl.FindOne(ctx, bson.M{"email": primitive.Regex{Pattern:data.Email,Options: "i"}}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(users.UserPasswordResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	return c.Status(200).JSON(users.UserPasswordResDto{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
