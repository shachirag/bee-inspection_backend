package incidentsHandlers

import (
	"context"
	"fmt"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UpdateDealerZipCodes ensures all dealer store zip codes are 5 digits
func UpdateDealerZipCodes(c *fiber.Ctx) error {
	var (
		tempColl = database.GetCollection("store")
		ctx      = context.Background()
	)

	// Filter to get all users with role "dealer" and stores with 4-digit zip codes
	filter := bson.M{
		"isDeleted": false,
	}

	// Fetch all dealers with incorrect zip codes
	cursor, err := tempColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to fetch dealers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to decode dealers: " + err.Error(),
		})
	}

	if len(stores) == 0 {
		return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
			Status:  true,
			Message: "No dealers found with 4-digit zip codes",
		})
	}

	var bulkUpdates []mongo.WriteModel
	for _, store := range stores {
		zipCode := store.StoreAddress.ZipCode
		if len(zipCode) == 4 {
			// Add leading zero
			newZip := fmt.Sprintf("0%s", zipCode)

			// Create an update query
			update := bson.M{"$set": bson.M{"businessAddress.zipCode": newZip}}
			bulkUpdates = append(bulkUpdates, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"_id": store.Id}).
				SetUpdate(update))
		}
	}

	// Perform bulk update if needed
	if len(bulkUpdates) > 0 {
		_, err = tempColl.BulkWrite(ctx, bulkUpdates, options.BulkWrite().SetOrdered(false))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
				Status:  false,
				Message: "Failed to update dealer store zip codes: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Dealer store zip codes updated successfully",
	})
}
