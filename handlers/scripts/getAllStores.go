package scripts

import (
	"context"
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetUniqueStores(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	storeColl := database.GetCollection("store")
	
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
			if !storeMap[strings.TrimSpace(strings.ToLower(storeName))] {
				storeMap[strings.TrimSpace(strings.ToLower(storeName))] = true
				uniqueStores = append(uniqueStores, strings.TrimSpace(storeName))
			}
		}
	}

	for _, store := range uniqueStores {
		println(store)
	}



	var storesToInsert []interface{}
	for _, storeName := range uniqueStores {
		store := entity.StoreEntity{
			Id:        primitive.NewObjectID(),
			StoreName: storeName,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
		storesToInsert = append(storesToInsert, store)
	}

	if len(storesToInsert) > 0 {
		_, err := storeColl.InsertMany(ctx, storesToInsert)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: "Failed to add stores: " + err.Error(),
			})
		}
	}

	response := sales.CareersResDto{
		Status:  true,
		Message: "Unique stores fetched successfully",
		
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
