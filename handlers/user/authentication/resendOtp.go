package usersHandlers

import (
	"bee_inspection/database"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"
	"bee_inspection/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Resend OTP
// @Description Resend 6 digit OTP to email
// @Tags user
// @Accept application/json
// @Param user body users.ResendOtpReqDto true "Resend 6 digit OTP to email"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/resend-otp [post]
func ResendOTP(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    users.ResendOtpReqDto
		otpData entity.OtpEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	err = otpColl.FindOne(ctx, bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(users.UserPasswordResDto{
				Status:  false,
				Message: "No OTP found for the provided email. Please request a new OTP.",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Internal server error while fetching OTP data: " + err.Error(),
		})
	}

	newOTP := utils.Generate6DigitOtp()

	otpData.Otp = newOTP
	otpData.CreatedAt = time.Now().UTC()

	update := bson.M{"$set": bson.M{"otp": newOTP, "createdAt": otpData.CreatedAt}}

	_, err = otpColl.UpdateOne(ctx, bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Failed to update OTP in the database: " + err.Error(),
		})
	}

	_, err = utils.SendEmailResendOtp(data.Email, "User", newOTP)
	if err != nil {
		return c.Status(500).JSON(users.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(users.UserPasswordResDto{
		Status:  true,
		Message: "Successfully resent 6 digit OTP.",
	})
}
