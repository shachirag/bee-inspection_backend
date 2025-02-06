package dealer

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch FetchDealersDistrictsAndStores
// @Description Fetch FetchDealersDistrictsAndStores
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} dealer.GetDistrictsAndStoresRes
// @Router /admin/dealers/get-unused-dealers [get]
func FetchDealersDistrictsAndStores(c *fiber.Ctx) error {
	storeColl := database.GetCollection("store")
	dealerId := c.Query("dealerId", "")

	dealerObjId, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	filter := bson.M{
		"dealer.id": dealerObjId,
		"isDeleted": false,
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err = cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	var storesData []dealer.StoresData
	for _, store := range stores {
		storesData = append(storesData, dealer.StoresData{
			Id:   store.Id,
			Name: store.BusinessName,
		})
	}

	cursor, err = database.GetCollection("district").Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var districts []entity.DistrictEntity
	if err = cursor.All(ctx, &districts); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to decode districts: " + err.Error(),
		})
	}

	// Collect all store IDs from the districts
	var storeIds []primitive.ObjectID
	districtData := []dealer.DistrictsData{}
	for _, district := range districts {
		storeIds = append(storeIds, district.Stores...)
		districtData = append(districtData, dealer.DistrictsData{
			Id:     district.Id,
			Stores: []dealer.StoresData{},
		})
	}

	if len(storeIds) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  true,
			Message: "No stores found",
			DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
				Districts: districtData,
				Stores:    []dealer.StoresData{},
			},
		})
	}

	storeFilter := bson.M{"_id": bson.M{"$in": storeIds}, "isDeleted": false}
	storeCursor, err := storeColl.Find(ctx, storeFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer storeCursor.Close(ctx)

	var storesEntity []entity.VeryNewStoreEntity
	if err = storeCursor.All(ctx, &storesEntity); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	// Map stores to response structure
	storeMap := make(map[primitive.ObjectID]dealer.StoresData)
	for _, store := range storesEntity {
		storeMap[store.Id] = dealer.StoresData{
			Id:   store.Id,
			Name: store.BusinessName,
		}
	}

	// Populate stores inside their respective districts
	for i, district := range districts {
		for _, storeID := range district.Stores {
			if storeData, exists := storeMap[storeID]; exists {
				districtData[i].Stores = append(districtData[i].Stores, storeData)
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
		Status:  true,
		Message: "data fetched successfully",
		DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
			Stores:    storesData,
			Districts: districtData,
		},
	})
}
