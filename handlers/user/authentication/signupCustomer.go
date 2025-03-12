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
)

// @Summary Signup user
// @Description Signup user
// @Tags user
// @Param signup body users.SignupCustomerReqDto true "send 6 digit otp to email for signup"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/signup-user [post]
func SignupUser(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		otpColl  = database.GetCollection("otp")
		data     users.SignupCustomerReqDto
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

	exists, err := userColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Email is already in use",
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
			Message: "failed to store OTP in the database: " + err.Error(),
		})
	}

	_, err = utils.SendEmailSignupUser(data.Email, "User", otp)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(users.UserPasswordResDto{
		Status:  true,
		Message: "OTP send successfully",
	})
}
