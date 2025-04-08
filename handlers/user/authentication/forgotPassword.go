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

// @Summary Forgot Password
// @Description Forgot Password
// @Tags user
// @Accept application/json
// @Param user body users.CustomerForgotPasswordReqDto true "forgot password for user"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		otpColl  = database.GetCollection("otp")
		data     users.CustomerForgotPasswordReqDto
		user     entity.UserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"email":     primitive.Regex{Pattern: data.Email, Options: "i"},
		"isDeleted": false,
	}

	err = userColl.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(users.UserPasswordResDto{
				Status:  false,
				Message: "This Email is not registered",
			})
		}

		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	otp := utils.Generate6DigitOtp()

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	_, err = utils.SendEmailForgotPassword(data.Email, user.UserName, otp)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(users.UserPasswordResDto{
		Status:  true,
		Message: "Successfully sent 6 digit OTP.",
	})
}
