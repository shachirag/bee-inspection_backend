package scripts

import (
	"fmt"
	"log"
	"tbvAssistant/database"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func UpdateTspIdToInt64(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")

	filter := bson.M{
		"tspId": bson.M{"$exists": true},
		"role":  bson.M{"$ne": "admin"},
	}

	update := []bson.M{
		{
			"$set": bson.M{
				"tspId": bson.M{"$toLong": "$tspId"},
			},
		},
	}

	result, err := userColl.UpdateMany(c.Context(), filter, update)
	if err != nil {
		log.Printf("Error in aggregation update: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(map[string]interface{}{
			"status":  false,
			"message": "Failed to perform aggregation update: " + err.Error(),
		})
	}

	response := map[string]interface{}{
		"status":       true,
		"message":      fmt.Sprintf("Successfully updated %d users with new TspId format.", result.ModifiedCount),
		"updatedCount": result.ModifiedCount,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
