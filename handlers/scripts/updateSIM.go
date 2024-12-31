package scripts

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func UpdateSimToInt64(c *fiber.Ctx) error {
	userColl := database.GetCollection("sale")
	ctx := context.Background()

	// filter := bson.M{
	// 	"tspId": bson.M{"$exists": true},
	// 	"role":  bson.M{"$ne": "admin"},
	// }

	cursor, err := userColl.Find(ctx, bson.M{})
	if err != nil {
		log.Println("Error fetching user data:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(map[string]interface{}{
			"status":  false,
			"message": "Failed to fetch user data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var updatedCount int64
	var bulkOps []mongo.WriteModel

	for cursor.Next(ctx) {
		var user entity.OldSalesEntity

		if err := cursor.Decode(&user); err != nil {
			log.Println("Error decoding user:", err)
			continue
		}

		tspIdString := user.Sim
		vpOrderNumber := user.VpOrderNumber
		imeiString := user.Imei
		lineString := user.Line
		tspIdInt64, _ := strconv.ParseInt(tspIdString, 10, 64)
		vpOrderNumberInt64, _ := strconv.ParseInt(vpOrderNumber, 10, 64)
		lineNumberInt64, _ := strconv.ParseInt(lineString, 10, 64)
		imeiStringInt64, err := strconv.ParseInt(imeiString, 10, 64)
		if err != nil {
			log.Printf("Error converting tspId to int64 for user with id %s: %v\n", user.Id, err)
			continue
		}

		update := bson.M{
			"$set": bson.M{
				"sim":           tspIdInt64,
				"vpOrderNumber": vpOrderNumberInt64,
				"imei":          imeiStringInt64,
				"line":          lineNumberInt64,
			},
		}

		userFilter := bson.M{"_id": user.Id}

		bulkOps = append(bulkOps, mongo.NewUpdateOneModel().
			SetFilter(userFilter).
			SetUpdate(update),
		)
	}

	if len(bulkOps) > 0 {
		result, err := userColl.BulkWrite(ctx, bulkOps)
		if err != nil {
			log.Printf("Error in bulk update: %v\n", err)
			return c.Status(fiber.StatusInternalServerError).JSON(map[string]interface{}{
				"status":  false,
				"message": "Failed to perform bulk update: " + err.Error(),
			})
		}

		updatedCount = result.ModifiedCount
	}

	if err := cursor.Err(); err != nil {
		log.Println("Cursor iteration error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(map[string]interface{}{
			"status":  false,
			"message": "Error iterating cursor: " + err.Error(),
		})
	}

	response := map[string]interface{}{
		"status":       true,
		"message":      fmt.Sprintf("Successfully updated %d users with new TspId format.", updatedCount),
		"updatedCount": updatedCount,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
