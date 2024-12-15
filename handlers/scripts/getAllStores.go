package scripts

import (
	"tbvAssistant/database"
	"tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"context"
)

func GetUniqueStores(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	ctx := context.Background()

	cursor, err := userColl.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CareersResDto{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var users []entity.UserEntityTesting
	if err := cursor.All(ctx, &users); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CareersResDto{
			Status:  false,
			Message: "Error retrieving user data: " + err.Error(),
		})
	}

	storeMap := make(map[string]bool)
	var uniqueStores []string

	for _, user := range users {
		if user.StoreName != nil && *user.StoreName != "" {
			storeName := *user.StoreName
			if !storeMap[storeName] {
				storeMap[storeName] = true
				uniqueStores = append(uniqueStores, storeName)
			}
		}
	}

	for _, store := range uniqueStores {
		println(store)
	}

	response := sales.CareersResDto{
		Status:  true,
		Message: "Unique stores fetched successfully",
		
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
