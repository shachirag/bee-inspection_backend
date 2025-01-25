package dealer

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch dealer listings
// @Description Fetch dealer listings
// @Tags admin
// @Accept application/json
// @Param dealerId query string true "dealerId"
// @Param listingType query string true "listingType"
// @Produce json
// @Success 200 {object} dealer.GetDistrictManagerRes
// @Router /admin/dealer/get-all-listings [get]
func FetchDealerTabListing(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	dealerId := c.Query("dealerId", "")
	listingType := c.Query("listingType", "")

	storeIds := []primitive.ObjectID{}

	var dealerData entity.DealerEntity
	dealerColl := database.GetCollection("dealer")
	err := dealerColl.FindOne(ctx, bson.M{"_id": dealerId}).Decode(&dealerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "dealer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch dealer data: " + err.Error(),
		})
	}
	if dealerData.Store != nil {
		storeIds = append(storeIds, dealerData.Store.StoreIds...)
	}

	cursor, err := database.GetCollection("store").Find(ctx, bson.M{
		"_id": bson.M{
			"$in": storeIds,
		},
		"isDeleted": false,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var stores []entity.StoreEntity
	if err = cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	var userIds []string
	storeNameMap := make(map[primitive.ObjectID]string)
	for _, store := range stores {
		storeNameMap[store.Id] = store.BusinessName
		switch listingType {
		case "districtManager":
			if store.DistrictManagers != nil {
				userIds = append(userIds, *store.DistrictManagers...)
			}
		case "storeManager":
			if store.StoreManagers != nil {
				userIds = append(userIds, *store.StoreManagers...)
			}
		case "storeAssociateManager":
			if store.StoreAssociateManagers != nil {
				userIds = append(userIds, *store.StoreAssociateManagers...)
			}
		case "storeAssociate":
			if store.StoreAssociate != nil {
				userIds = append(userIds, *store.StoreAssociate...)
			}
		case "operations":
			if store.Operations != nil {
				userIds = append(userIds, *store.Operations...)
			}
		}
	}

	var usersRes []dealer.DistrictManagerRes
	if len(userIds) > 0 {
		cursor, err = userColl.Find(ctx, bson.M{
			"_id": bson.M{"$in": userIds},
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch user data: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		var users []entity.NewUserEntity
		if err := cursor.All(ctx, &users); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode user data: " + err.Error(),
			})
		}

		for _, user := range users {
			var numbOStores int64
			var firstStoreName string
			stores := []primitive.ObjectID{}
			if listingType == "districtManager" {
				districtStoreIds := []primitive.ObjectID{}
				if user.StoreInformation.DistrictStores != nil {
					for _, districtStore := range *user.StoreInformation.DistrictStores {
						districtStoreIds = append(districtStoreIds, districtStore.StoreIds...)
					}
				}

				simpleStoreIds := []primitive.ObjectID{}
				if user.StoreInformation != nil {
					simpleStoreIds = user.StoreInformation.StoreIds
				}

				stores = append(districtStoreIds, simpleStoreIds...)
				numbOStores = int64(len(stores))
			} else if listingType == "storeManager" {
				if user.StoreInformation != nil {
					stores = user.StoreInformation.StoreIds
				}
				numbOStores = int64(len(stores))
			} else if listingType == "storeAssociateManager" {
				if user.StoreInformation != nil {
					stores = user.StoreInformation.StoreIds
				}
				numbOStores = int64(len(stores))
			} else if listingType == "storeAssociate" {
				if user.StoreInformation != nil {
					stores = user.StoreInformation.StoreIds
				}
				numbOStores = int64(len(stores))
			} else if listingType == "operations" {
				if user.StoreInformation != nil {
					stores = user.StoreInformation.StoreIds
				}
				numbOStores = int64(len(stores))
			}

			if len(stores) > 0 {
				firstStoreName = storeNameMap[stores[0]]
			}

			usersRes = append(usersRes, dealer.DistrictManagerRes{
				Id:             user.Id,
				FirstName:      user.FirstName,
				LastName:       user.LastName,
				Email:          user.Email,
				Number:         user.Number,
				FirstStoreName: firstStoreName,
				NumbOfStores:   numbOStores,
			})
		}
	}

	if len(usersRes) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
			Status:  true,
			Message: "No data found",
			DataRes: []dealer.DistrictManagerRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
		Status:  true,
		Message: "Users fetched successfully",
		DataRes: usersRes,
	})
}
