package scripts

import (
	"log"
	"strings"
	"tbvAssistant/database"
	entity "tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddStoreIdInUserCollection(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	storeColl := database.GetCollection("store")

	filter := bson.M{"storeName": bson.M{"$exists": true, "$ne": nil}}
	cursor, err := userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch users",
		})
	}
	defer cursor.Close(ctx)

	var users []entity.UserEntityTesting
	if err := cursor.All(ctx, &users); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to decode users",
		})
	}

	for _, user := range users {
		if user.StoreName == nil {
			continue
		}

		storeFilter := bson.M{"storeName": primitive.Regex{Pattern: strings.TrimSpace(*user.StoreName),Options: "i"}}
		var store entity.StoreEntity
		err := storeColl.FindOne(ctx, storeFilter).Decode(&store)
		if err != nil {
			log.Printf("Store not found for storeName %s: %v", *user.StoreName, err)
			continue
		}

		update := bson.M{
			"$set": bson.M{
				"store": bson.M{
					"id":        store.Id,
					"storeName": store.StoreName,
				},
			},
			"$unset": bson.M{
				"storeName": "",
			},
		}

		_, err = userColl.UpdateByID(ctx, user.Id, update)
		if err != nil {
			log.Printf("Failed to update user %s: %v", user.Id, err)
			continue
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Successfully updated users with store information",
	})
}
