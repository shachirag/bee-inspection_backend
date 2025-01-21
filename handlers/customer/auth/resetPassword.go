package auth

import (
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Reset customer Password after OTP Verification
// @Description Reset customer password after OTP verification using the new password and confirm password
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.ResetPasswordAfterOtpReqDto true "Reset customer password after OTP verification"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customerAdmin/reset-password [Put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		dealerColl          = database.GetCollection("dealer")
		masterAgentColl     = database.GetCollection("masterAgent")
		userColl            = database.GetCollection("user")
		data                customerAuth.ResetPasswordAfterOtpReqDto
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

	err = dealerColl.FindOne(ctx, bson.M{"email": smallEmail, "isDeleted": false, "status": "accepted"}).Decode(&dealerCustomer)
	if err == nil {
		hashedPassword, err := utils.HashPassword(data.NewPassword)
		if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Failed to hash the password: " + err.Error(),
			})
		}

		_, err = dealerColl.UpdateOne(ctx, bson.M{"_id": dealerCustomer.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
		if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Failed to update password in the database: " + err.Error(),
			})
		}

		return c.Status(200).JSON(customerAuth.CustomerResponseDto{
			Status:  true,
			Message: "Password updated successfully for dealer",
		})
	}

	err = masterAgentColl.FindOne(ctx, bson.M{"email": smallEmail, "isDeleted": false, "status": "accepted"}).Decode(&masterAgentCustomer)
	if err == nil {
		hashedPassword, err := utils.HashPassword(data.NewPassword)
		if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Failed to hash the password: " + err.Error(),
			})
		}

		_, err = masterAgentColl.UpdateOne(ctx, bson.M{"_id": masterAgentCustomer.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
		if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Failed to update password in the database: " + err.Error(),
			})
		}

		return c.Status(200).JSON(customerAuth.CustomerResponseDto{
			Status:  true,
			Message: "Password updated successfully for master agent",
		})
	}

	err = userColl.FindOne(ctx, bson.M{"email": smallEmail, "isDeleted": false, "status": "accepted"}).Decode(&userCustomer)
	if err == nil {
		hashedPassword, err := utils.HashPassword(data.NewPassword)
		if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Failed to hash the password: " + err.Error(),
			})
		}

		_, err = userColl.UpdateOne(ctx, bson.M{"_id": userCustomer.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
		if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Failed to update password in the database: " + err.Error(),
			})
		}

		return c.Status(200).JSON(customerAuth.CustomerResponseDto{
			Status:  true,
			Message: "Password updated successfully for user",
		})
	}

	return c.Status(404).JSON(customerAuth.CustomerResponseDto{
		Status:  false,
		Message: "No customer found with the provided email.",
	})
}
