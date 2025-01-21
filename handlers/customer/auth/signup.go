package auth

import (
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Signup customer
// @Description SignupCustomer
// @Tags customer authorization
// @Param signup body customerAuth.CustomerReqDto true "send 6 digit otp to email for signup"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customer/signup [post]
func SignupCustomer(c *fiber.Ctx) error {
	var (
		customerColl *mongo.Collection
		otpColl      = database.GetCollection("otp")
		data         customerAuth.CustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	customerColl = database.GetCollection("dealer")
	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
		"status":    "accepted",
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Email is already in use in dealer collection",
		})
	}

	customerColl = database.GetCollection("masterAgent")
	exists, err = customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Email is already in use in master agent collection",
		})
	}

	customerColl = database.GetCollection("user")
	exists, err = customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	filter = bson.M{
		"number":    data.PhoneNumber,
		"isDeleted": false,
	}

	exists, err = customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Phone number is already in use",
		})
	}

	otp := utils.Generate6DigitOtp()

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     smallEmail,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	err = utils.SendSignupEmail(smallEmail, "User", otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.CustomerResponseDto{
		Status:  true,
		Message: "OTP sent successfully",
	})
}
