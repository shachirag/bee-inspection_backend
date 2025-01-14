package district

import (
	"tbvAssistant/database"
	district "tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch districts
// @Description Fetch all districts with store names resolved
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} district.DistrictListingResDto
// @Router /admin/salesEntry/get-all-districts [get]
func FetchDistricts(c *fiber.Ctx) error {
	districtColl := database.GetCollection("district")
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")
	dealerColl := database.GetCollection("dealer")

	cursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var districts []entity.DistrictEntity
	if err = cursor.All(ctx, &districts); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to decode districts: " + err.Error(),
		})
	}

	storeIdsMap := map[primitive.ObjectID]struct{}{}
	dealerIdsMap := map[primitive.ObjectID]struct{}{}

	for _, districtData := range districts {
		for _, storeId := range districtData.StoreIds {
			storeIdsMap[storeId] = struct{}{}
		}
		dealerIdsMap[districtData.DealerId] = struct{}{}
	}

	var storeIds []primitive.ObjectID
	for id := range storeIdsMap {
		storeIds = append(storeIds, id)
	}

	var dealerIds []primitive.ObjectID
	for id := range dealerIdsMap {
		dealerIds = append(dealerIds, id)
	}

	storeMap := make(map[primitive.ObjectID]string)
	if len(storeIds) > 0 {
		cursor, err = storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to fetch stores: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		var stores []entity.StoreEntity
		if err = cursor.All(ctx, &stores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range stores {
			storeMap[store.Id] = store.BusinessName
		}
	}

	dealerMap := make(map[primitive.ObjectID]string)
	if len(dealerIds) > 0 {
		cursor, err = dealerColl.Find(ctx, bson.M{"_id": bson.M{"$in": dealerIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to fetch dealers: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		var dealers []entity.DealerEntity
		if err = cursor.All(ctx, &dealers); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to decode dealers: " + err.Error(),
			})
		}

		for _, dealer := range dealers {
			dealerMap[dealer.Id] = dealer.FirstName + " " + dealer.LastName
		}
	}

	districtManagerIdsMap := map[primitive.ObjectID]struct{}{}
	for _, districtData := range districts {
		for _, districtManagerId := range districtData.DistrictManagerIds {
			districtManagerIdsMap[districtManagerId] = struct{}{}
		}
	}

	var districtManagerIds []string
	for id := range districtManagerIdsMap {
		districtManagerIds = append(districtManagerIds, id.Hex())
	}

	districtManagerMap := make(map[string]string)
	if len(districtManagerIds) > 0 {
		cursor, err = userColl.Find(ctx, bson.M{"_id": bson.M{"$in": districtManagerIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to fetch district managers: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		var districtManagers []entity.UserEntity
		if err = cursor.All(ctx, &districtManagers); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to decode district managers: " + err.Error(),
			})
		}

		for _, districtManager := range districtManagers {
			districtManagerMap[districtManager.Id] = districtManager.FirstName + " " + districtManager.LastName
		}
	}

	var districtsRes []district.DistrictListingRes
	for _, districtData := range districts {
		var districtStores []district.Stores
		for _, storeId := range districtData.StoreIds {
			if name, exists := storeMap[storeId]; exists {
				districtStores = append(districtStores, district.Stores{
					Id:   storeId,
					Name: name,
				})
			}
		}

		var districtManagers []district.DistrictManagers
		for _, districtManagerId := range districtData.DistrictManagerIds {
			if name, exists := districtManagerMap[districtManagerId.Hex()]; exists {
				districtManagers = append(districtManagers, district.DistrictManagers{
					Id:   districtManagerId.Hex(),
					Name: name,
				})
			}
		}

		dealer := district.Dealer{}
		if dealerName, exists := dealerMap[districtData.DealerId]; exists {
			dealer = district.Dealer{
				Id:   districtData.DealerId,
				Name: dealerName,
			}
		}

		districtsRes = append(districtsRes, district.DistrictListingRes{
			Id:               districtData.Id,
			Name:             districtData.Name,
			Dealer:           dealer,
			Stores:           districtStores,
			DistrictManagers: districtManagers,
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
		Status:             true,
		Message:            "Districts fetched successfully",
		DistrictListingRes: districtsRes,
	})
}
