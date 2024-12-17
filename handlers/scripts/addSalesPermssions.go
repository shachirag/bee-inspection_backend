package scripts

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func AddSalesPermssions(c *fiber.Ctx) error {

	var userColl = database.GetCollection("user")

	filter := bson.M{
		"role": bson.M{"$ne": "admin"},
	}

	update := bson.M{
		"$set": bson.M{
			"salesPermissions": []string{"Add/Edit", "Delete", "View"},
		},
	}

	updateRes, err := userColl.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "failed to update user",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "no user found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Success",
	})
}
