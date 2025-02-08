package commonApis

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch store listings
// @Description Fetch store listings
// @Tags commonApis
// @Accept application/json
// @Param storeId query string true "storeId"
// @Param role query string true "role"
// @Param listingType query string true "listingType"
// @Produce json
// @Success 200 {object} dealer.GetDistrictManagerRes
// @Router /customerAdmin/common/get-store-listings [get]
func FetchStoreTabListing(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	storeColl := database.GetCollection("store")
	storeId := c.Query("storeId", "")
	listingType := c.Query("listingType", "")

	storeObjId, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to convert objectId",
		})
	}

	var storeData entity.VeryNewStoreEntity
	err = storeColl.FindOne(ctx, bson.M{"_id": storeObjId}).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch store data: " + err.Error(),
		})
	}

	var userIds []primitive.ObjectID
	switch listingType {
	case "districtManager":
		if storeData.DistrictManagers != nil {
			userIds = append(userIds, *storeData.DistrictManagers...)
		}
	case "storeManager":
		if storeData.StoreManagers != nil {
			userIds = append(userIds, *storeData.StoreManagers...)
		}
	case "storeAssistantManager":
		if storeData.StoreAssistantManagers != nil {
			userIds = append(userIds, *storeData.StoreAssistantManagers...)
		}
	case "storeAssociate":
		if storeData.StoreAssociates != nil {
			userIds = append(userIds, *storeData.StoreAssociates...)
		}
	case "operation":
		if storeData.Operations != nil {
			userIds = append(userIds, *storeData.Operations...)
		}
	}

	if len(userIds) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
			Status:  true,
			Message: "No Data Found",
			DataRes: []dealer.DistrictManagerRes{},
		})
	}

	var storeCursor *mongo.Cursor
	storeCountMap := make(map[primitive.ObjectID]int)
	firstStoreMap := make(map[primitive.ObjectID]string)
	switch listingType {
	case "districtManager":
		storeCursor, err = storeColl.Find(ctx, bson.M{"districtManagers": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch related stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		var allStores []entity.VeryNewStoreEntity
		if err := storeCursor.All(ctx, &allStores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range allStores {
			if store.DistrictManagers != nil {
				for _, managerID := range *store.DistrictManagers {
					storeCountMap[managerID]++
					if _, exists := firstStoreMap[managerID]; !exists {
						firstStoreMap[managerID] = store.BusinessName
					}
				}
			}
		}
	case "storeManager":
		storeCursor, err = storeColl.Find(ctx, bson.M{"storeManagers": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch related stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)
		var allStores []entity.VeryNewStoreEntity
		if err := storeCursor.All(ctx, &allStores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range allStores {
			if store.StoreManagers != nil {
				for _, managerID := range *store.StoreManagers {
					storeCountMap[managerID]++
					if _, exists := firstStoreMap[managerID]; !exists {
						firstStoreMap[managerID] = store.BusinessName
					}
				}
			}
		}
	case "storeAssistantManager":
		storeCursor, err = storeColl.Find(ctx, bson.M{"storeAssistantManagers": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch related stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)
		var allStores []entity.VeryNewStoreEntity
		if err := storeCursor.All(ctx, &allStores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range allStores {
			if store.StoreAssistantManagers != nil {
				for _, managerID := range *store.StoreAssistantManagers {
					storeCountMap[managerID]++
					if _, exists := firstStoreMap[managerID]; !exists {
						firstStoreMap[managerID] = store.BusinessName
					}
				}
			}
		}
	case "storeAssociate":
		storeCursor, err = storeColl.Find(ctx, bson.M{"storeAssociates": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch related stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)
		var allStores []entity.VeryNewStoreEntity
		if err := storeCursor.All(ctx, &allStores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range allStores {
			if store.StoreAssociates != nil {
				for _, managerID := range *store.StoreAssociates {
					storeCountMap[managerID]++
					if _, exists := firstStoreMap[managerID]; !exists {
						firstStoreMap[managerID] = store.BusinessName
					}
				}
			}
		}
	case "operation":
		storeCursor, err = storeColl.Find(ctx, bson.M{"operations": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch related stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)
		var allStores []entity.VeryNewStoreEntity
		if err := storeCursor.All(ctx, &allStores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range allStores {
			if store.Operations != nil {
				for _, managerID := range *store.Operations {
					storeCountMap[managerID]++
					if _, exists := firstStoreMap[managerID]; !exists {
						firstStoreMap[managerID] = store.BusinessName
					}
				}
			}
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Invalid Listing Type",
		})
	}

	cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": userIds}})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var users []entity.VeryUserEntity
	if err := cursor.All(ctx, &users); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to decode user data: " + err.Error(),
		})
	}

	var usersRes []dealer.DistrictManagerRes
	for _, user := range users {
		firstName, lastName, email, dialCode, number := "", "", "", "", ""
		switch user.Role {
		case "storeManager":
			firstName = user.StoreManager.FirstName
			lastName = user.StoreManager.LastName
			email = user.Login.Email
			dialCode = user.StoreManager.MobileNumber.DialCode
			number = user.StoreManager.MobileNumber.Number
			usersRes = append(usersRes, dealer.DistrictManagerRes{
				Id:        user.Id,
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				MobileNumber: dealer.MobileNumber{
					DialCode: dialCode,
					Number:   number,
				},
				FirstStoreName: firstStoreMap[user.Id],
				NumbOfStores:   int64(storeCountMap[user.Id]),
			})
		case "storeAssistantManager":
			firstName = user.StoreAssistantManager.FirstName
			lastName = user.StoreAssistantManager.LastName
			email = user.Login.Email
			dialCode = user.StoreAssistantManager.MobileNumber.DialCode
			number = user.StoreAssistantManager.MobileNumber.Number
			usersRes = append(usersRes, dealer.DistrictManagerRes{
				Id:        user.Id,
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				MobileNumber: dealer.MobileNumber{
					DialCode: dialCode,
					Number:   number,
				},
				FirstStoreName: firstStoreMap[user.Id],
				NumbOfStores:   int64(storeCountMap[user.Id]),
			})
		case "storeAssociate":
			firstName = user.StoreAssociate.FirstName
			lastName = user.StoreAssociate.LastName
			email = user.Login.Email
			dialCode = user.StoreAssociate.MobileNumber.DialCode
			number = user.StoreAssociate.MobileNumber.Number
			usersRes = append(usersRes, dealer.DistrictManagerRes{
				Id:        user.Id,
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				MobileNumber: dealer.MobileNumber{
					DialCode: dialCode,
					Number:   number,
				},
				FirstStoreName: firstStoreMap[user.Id],
				NumbOfStores:   int64(storeCountMap[user.Id]),
			})
		case "districtManager":
			firstName = user.DistrictManager.FirstName
			lastName = user.DistrictManager.LastName
			email = user.Login.Email
			dialCode = user.DistrictManager.MobileNumber.DialCode
			number = user.DistrictManager.MobileNumber.Number
			usersRes = append(usersRes, dealer.DistrictManagerRes{
				Id:        user.Id,
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				MobileNumber: dealer.MobileNumber{
					DialCode: dialCode,
					Number:   number,
				},
				FirstStoreName: firstStoreMap[user.Id],
				NumbOfStores:   int64(storeCountMap[user.Id]),
			})
		case "operation":
			firstName = user.Operation.FirstName
			lastName = user.Operation.LastName
			email = user.Login.Email
			dialCode = user.Operation.MobileNumber.DialCode
			number = user.Operation.MobileNumber.Number
			usersRes = append(usersRes, dealer.DistrictManagerRes{
				Id:        user.Id,
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				MobileNumber: dealer.MobileNumber{
					DialCode: dialCode,
					Number:   number,
				},
				FirstStoreName: firstStoreMap[user.Id],
				NumbOfStores:   int64(storeCountMap[user.Id]),
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Invalid Role",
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
