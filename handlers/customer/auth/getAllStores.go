package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch all stores
// @Description Fetch stores
// @Tags common apis
// @Accept application/json
// @Param search query string false "storeName"
// @Produce json
// @Success 200 {object} customerAuth.StoreRes
// @Router /get-all-stores [get]
func FetchAllStores(c *fiber.Ctx) error {
	storeColl := database.GetCollection("store")

	filter := bson.M{}

	search := c.Query("search", "")

	if search != "" {
		filter["storeName"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := storeColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.StoreRes{
			Status:  false,
			Message: "Failed to fetch store data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var storeData []customerAuth.GetStoreRes

	for cursor.Next(ctx) {
		var store entity.StoreEntity
		if err := cursor.Decode(&store); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.StoreRes{
				Status:  false,
				Message: "Failed to decode stores data: " + err.Error(),
			})
		}

		storeData = append(storeData, customerAuth.GetStoreRes{
			Id:        store.Id,
			StoreName: store.StoreName,
		})
	}

	if len(storeData) == 0 {
		return c.Status(fiber.StatusOK).JSON(customerAuth.StoreRes{
			Status:  false,
			Message: "No store found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.StoreRes{
		Status:  true,
		Message: "Successfully fetched stores",
		Data:    storeData,
	})
}
