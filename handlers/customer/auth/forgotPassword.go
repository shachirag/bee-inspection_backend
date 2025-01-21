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

// @Summary Forgot Password
// @Description Forgot Password
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.CustomerForgotPasswordReqDto true "forgot password for Customer"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customerAdmin/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		dealerColl          = database.GetCollection("dealer")
		masterAgentColl     = database.GetCollection("masterAgent")
		userColl            = database.GetCollection("user")
		otpColl             = database.GetCollection("otp")
		data                customerAuth.CustomerForgotPasswordReqDto
		dealerCustomer      entity.DealerEntity
		masterAgentCustomer entity.MasterAgentEntity
		userCustomer        entity.NewUserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false, "status": "accepted"}
	err = dealerColl.FindOne(ctx, filter).Decode(&dealerCustomer)
	if err == nil {
		return handleOtpGenerationAndEmail(smallEmail, dealerCustomer.FirstName+" "+dealerCustomer.LastName, otpColl, c, "dealer")
	}

	err = masterAgentColl.FindOne(ctx, filter).Decode(&masterAgentCustomer)
	if err == nil {
		return handleOtpGenerationAndEmail(smallEmail, masterAgentCustomer.FirstName+" "+masterAgentCustomer.LastName, otpColl, c, "masterAgent")
	}

	err = userColl.FindOne(ctx, filter).Decode(&userCustomer)
	if err == nil {
		return handleOtpGenerationAndEmail(smallEmail, userCustomer.FirstName+" "+userCustomer.LastName, otpColl, c, "user")
	}

	return c.Status(404).JSON(customerAuth.CustomerResponseDto{
		Status:  false,
		Message: "No customer found with the provided email.",
	})
}

func handleOtpGenerationAndEmail(email, customerName string, otpColl *mongo.Collection, c *fiber.Ctx, customerType string) error {
	otp := utils.Generate6DigitOtp()
	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}

	_, err := otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	var sendErr error
	switch customerType {
	case "dealer":
		sendErr = utils.SendForgotPasswordEmail(email, customerName, otp)
	case "masterAgent":
		sendErr = utils.SendForgotPasswordEmail(email, customerName, otp)
	case "user":
		sendErr = utils.SendForgotPasswordEmail(email, customerName, otp)
	}

	if sendErr != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.CustomerResponseDto{
		Status:  true,
		Message: "Successfully sent 6 digit OTP.",
	})
}
