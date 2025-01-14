package auth

import (
	"context"
	"tbvAssistant/database"
	"tbvAssistant/dto/customer/auth"
	"tbvAssistant/dto/middleware"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Change customer Password
// @Description change customer Password
// @Tags customer authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body customerAuth.ChangeCustomerPasswordReqDto true "Change password of customer"
// @Produce json
// @Success 200 {object} customerAuth.ChangeCustomerPasswordResDto
// @Router /customerAdmin/profile/change-password [put]
func ChangeCustomerPassword(c *fiber.Ctx) error {

	var (
		data customerAuth.ChangeCustomerPasswordReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	var customerColl *mongo.Collection
	switch middlewareData.Position {
	case "dealer":
		customerColl = database.GetCollection("dealer")
	case "masterAgent":
		customerColl = database.GetCollection("masterAgent")
	default:
		customerColl = database.GetCollection("user")
	}

	filter := bson.M{"_id": middlewareData.Id}

	result := customerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: "Customer not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Error finding customer",
		})
	}

	var customer entity.UserEntity
	err = result.Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	if data.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(data.CurrentPassword))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: "Current password is incorrect",
			})
		}
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to hash the new password",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to update customer password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Customer not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Customer password updated successfully",
	})
}
