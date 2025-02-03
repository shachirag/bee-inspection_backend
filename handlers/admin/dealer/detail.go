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

// @Summary Fetch inbox detail
// @Description Fetch inbox detail
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param id query string true "id"
// @Param role query string true "role"
// @Produce json
// @Success 200 {object} dealer.DealerDetailResDto
// @Router /admin/dealer/get-dealer-detail [get]
func FetchDealerById(c *fiber.Ctx) error {
	id := c.Query("id", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "id is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var dealerData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": objID}).Decode(&dealerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.DealerDetailResDto{
				Status:  false,
				Message: "Dealer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Failed to fetch dealer data: " + err.Error(),
		})
	}

	address := &dealer.Address{
		MainOfficeAddress: dealerData.Dealer.Address.MainOfficeAddress,
		City:              dealerData.Dealer.Address.City,
		State:             dealerData.Dealer.Address.State,
		Address:           dealerData.Dealer.Address.Address,
		ZipCode:           dealerData.Dealer.Address.ZipCode,
	}

	storeDetails, err := fetchStoresByIds(dealerData.Id, dealerData.Status.Registration.IsRegistered)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Failed to fetch store details: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.DealerDetailResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		DealerDetailRes: dealer.DealerDetailRes{
			Id:        dealerData.Id,
			FirstName: dealerData.Dealer.FirstName,
			LastName:  dealerData.Dealer.LastName,
			Email:     dealerData.Login.Email,
			MobileNumber: dealer.MobileNumber{
				DialCode: dealerData.Dealer.MobileNumber.DialCode,
				Number:   dealerData.Dealer.MobileNumber.Number,
			},
			IsRegistered: dealerData.Status.Registration.IsRegistered,
			PinNumber:    dealerData.Dealer.PinNumber,
			Address:      address,
			Stores:       storeDetails,
		},
	})
}

func fetchStoresByIds(dealerId primitive.ObjectID, dealerRegistrationStatus bool) ([]dealer.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	cursor, err := storeColl.Find(ctx, bson.M{"dealer.id": dealerId})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return nil, err
	}

	var masterAgentIDs []primitive.ObjectID
	masterAgentIDMap := make(map[primitive.ObjectID]bool)

	for _, store := range stores {
		if !store.MasterAgent.Id.IsZero() && !masterAgentIDMap[store.MasterAgent.Id] {
			masterAgentIDs = append(masterAgentIDs, store.MasterAgent.Id)
			masterAgentIDMap[store.MasterAgent.Id] = true
		}
	}

	masterAgents := make(map[primitive.ObjectID]bool)
	if len(masterAgentIDs) > 0 {
		var masterAgentEntities []entity.VeryUserEntity
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": masterAgentIDs}})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		if err := cursor.All(ctx, &masterAgentEntities); err != nil {
			return nil, err
		}

		for _, masterAgent := range masterAgentEntities {
			masterAgents[masterAgent.Id] = masterAgent.Status.Registration.IsRegistered
		}
	}

	var dealerStores []dealer.Stores
	for _, store := range stores {
		masterAgentStatus := false
		if status, exists := masterAgents[store.MasterAgent.Id]; exists {
			masterAgentStatus = status
		}

		dealerStores = append(dealerStores, dealer.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer: dealer.Dealer{
				Id:           store.Dealer.Id,
				FirstName:    store.Dealer.FirstName,
				LastName:     store.Dealer.LastName,
				IsRegistered: dealerRegistrationStatus,
			},
			MasterAgent: dealer.MasterAgent{
				Id:           store.MasterAgent.Id,
				FirstName:    store.MasterAgent.FirstName,
				LastName:     store.MasterAgent.LastName,
				IsRegistered: masterAgentStatus,
			},
		})
	}

	return dealerStores, nil
}
