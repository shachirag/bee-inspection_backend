package scripts

import (
	"fmt"
	"log"
	"tbvAssistant/database"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func UpdateSimToInt64(c *fiber.Ctx) error {
	saleColl := database.GetCollection("sale")

	update := []bson.M{
		{
			"$set": bson.M{
				"sim":           bson.M{"$toLong": "$sim"},
				"vpOrderNumber": bson.M{"$toLong": "$vpOrderNumber"},
				"imei":          bson.M{"$toLong": "$imei"},
				"line":          bson.M{"$toLong": "$line"},
			},
		},
	}

	result, err := saleColl.UpdateMany(c.Context(), bson.M{}, update)
	if err != nil {
		log.Printf("Error in aggregation update: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(map[string]interface{}{
			"status":  false,
			"message": "Failed to perform aggregation update: " + err.Error(),
		})
	}

	response := map[string]interface{}{
		"status":       true,
		"message":      fmt.Sprintf("Successfully updated %d sales with new formats.", result.ModifiedCount),
		"updatedCount": result.ModifiedCount,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
