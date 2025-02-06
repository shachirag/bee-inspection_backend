package storeHandlers

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch dealers
// @Description Fetch dealers
// @Tags admin
// @Accept application/json
// @Param role query string true "role"
// @Produce json
// @Success 200 {object} store.GetDealersRes
// @Router /admin/stores/get-unused-dealers-masterAgents [get]
func FetchUnusedMasterAgentsAndDealers(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	storeColl := database.GetCollection("store")

	role := c.Query("role", "")

	var stores []entity.VeryNewStoreEntity
	storeFilter := bson.M{}
	if role == "dealer" {
		storeFilter = bson.M{"dealer.id": bson.M{"$exists": true}}
	} else if role == "masterAgent" {
		storeFilter = bson.M{"masterAgent.id": bson.M{"$exists": true}}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	cursor, err := storeColl.Find(ctx, storeFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	var userIds []primitive.ObjectID
	for _, store := range stores {
		if role == "dealer" && store.Dealer.Id != primitive.NilObjectID {
			userIds = append(userIds, store.Dealer.Id)
		} else if role == "masterAgent" && store.MasterAgent.Id != primitive.NilObjectID {
			userIds = append(userIds, store.MasterAgent.Id)
		}
	}

	filter := bson.M{
		"role":             role,
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	if len(userIds) > 0 {
		filter["_id"] = bson.M{"$nin": userIds}
	}

	cursor, err = userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to fetch dealers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var users []entity.VeryUserEntity
	if err = cursor.All(ctx, &users); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to decode dealers: " + err.Error(),
		})
	}

	var usersData []store.DealersRes
	for _, user := range users {
		var firstName, lastName string
		switch user.Role {
		case "dealer":
			firstName = user.Dealer.FirstName
			lastName = user.Dealer.LastName
		case "masterAgent":
			firstName = user.MasterAgent.FirstName
			lastName = user.MasterAgent.LastName
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
				Status:  false,
				Message: "Invalid Role",
			})
		}

		usersData = append(usersData, store.DealersRes{
			Id:        user.Id,
			FirstName: firstName,
			LastName:  lastName,
		})
	}

	if len(usersData) == 0 {
		return c.Status(fiber.StatusOK).JSON(store.GetDealersRes{
			Status:  true,
			Message: "No Data Found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(store.GetDealersRes{
		Status:     true,
		Message:    "Data fetched successfully",
		DealersRes: usersData,
	})
}
