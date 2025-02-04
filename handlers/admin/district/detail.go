package district

import (
	"tbvAssistant/database"
	district "tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch district detail
// @Description Fetch district detail
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param districtId query string true "districtId"
// @Produce json
// @Success 200 {object} district.DistrictDetailResDto
// @Router /customerAdmin/district/get-district-detail [get]
func FetchDistrictById(c *fiber.Ctx) error {
	districtId := c.Query("districtId", "")
	if districtId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "districtId is mandatory",
		})
	}

	districtObjId, err := primitive.ObjectIDFromHex(districtId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "Invalid districtId format",
		})
	}

	// Fetch District Data
	var districtData entity.DistrictEntity
	districtColl := database.GetCollection("district")
	err = districtColl.FindOne(ctx, bson.M{"_id": districtObjId}).Decode(&districtData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "District not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "Failed to fetch district data: " + err.Error(),
		})
	}

	// Collect user IDs for fetching (Dealer + District Managers)
	userIds := []primitive.ObjectID{districtData.DealerId}
	userIds = append(userIds, districtData.DistrictManagers...)

	// Fetch all users (Dealer + District Managers) in a single query
	userColl := database.GetCollection("user")
	cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": userIds}})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "Failed to fetch users: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	// Map user details for quick access
	userMap := make(map[primitive.ObjectID]entity.VeryUserEntity)
	for cursor.Next(ctx) {
		var user entity.VeryUserEntity
		if err := cursor.Decode(&user); err == nil {
			userMap[user.Id] = user
		}
	}

	// Map Dealer details from userMap
	dealer, exists := userMap[districtData.DealerId]
	if !exists {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "Dealer details not found",
		})
	}

	// Map District Managers
	var districtManagerRes []district.DistrictManagers
	for _, managerId := range districtData.DistrictManagers {
		if manager, exists := userMap[managerId]; exists {
			districtManagerRes = append(districtManagerRes, district.DistrictManagers{
				Id:   manager.Id,
				Name: manager.DistrictManager.FirstName + " " + manager.DistrictManager.LastName,
			})
		}
	}

	// Fetch Stores
	storeColl := database.GetCollection("store")
	var stores []entity.StoreEntity
	if len(districtData.Stores) > 0 {
		cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": districtData.Stores}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "Failed to fetch stores: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &stores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "Failed to decode store data: " + err.Error(),
			})
		}
	}

	// Map Stores
	var storeRes []district.Stores
	for _, store := range stores {
		storeRes = append(storeRes, district.Stores{
			Id:   store.Id,
			Name: store.BusinessName,
		})
	}

	// Return Response
	return c.Status(fiber.StatusOK).JSON(district.DistrictDetailResDto{
		Status:  true,
		Message: "District data retrieved successfully",
		DistrictDetailRes: district.DistrictDetailRes{
			Id:   districtData.Id,
			Name: districtData.Name,
			Dealer: district.Dealer{
				Id:   districtData.DealerId,
				Name: dealer.DistrictManager.FirstName + " " + dealer.DistrictManager.LastName,
			},
			DistrictManagers: districtManagerRes,
			Stores:           storeRes,
		},
	})
}
