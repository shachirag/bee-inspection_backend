package scripts

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func AddIsDeletedInSaleCollection(c *fiber.Ctx) error {

	var saleColl = database.GetCollection("sale")

	update := bson.M{
		"$set": bson.M{
			"isDeleted": false,
		},
	}

	updateRes, err := saleColl.UpdateMany(ctx, bson.M{}, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "failed to update sale",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "no sale found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Success",
	})
}
