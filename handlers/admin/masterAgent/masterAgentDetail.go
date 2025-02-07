package masterAgent

import (
	"tbvAssistant/database"
	masterAgent "tbvAssistant/dto/admin/masterAgent"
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
// @Produce json
// @Success 200 {object} masterAgent.MasterAgentDetailResDto
// @Router /admin/masterAgents/get-masterAgent-detail [get]
func FetchMasterAgentById(c *fiber.Ctx) error {
	id := c.Query("id", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "id is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var masterAgentData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": objID}).Decode(&masterAgentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(masterAgent.MasterAgentDetailResDto{
				Status:  false,
				Message: "masterAgent not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Failed to fetch masterAgent data: " + err.Error(),
		})
	}

	address := &masterAgent.Address{
		MainOfficeAddress: masterAgentData.MasterAgent.Address.MainOfficeAddress,
		City:              masterAgentData.MasterAgent.Address.City,
		State:             masterAgentData.MasterAgent.Address.State,
		Address:           masterAgentData.MasterAgent.Address.Address,
		ZipCode:           masterAgentData.MasterAgent.Address.ZipCode,
	}

	storeDetails, err := fetchStoresByIds(masterAgentData.Id, masterAgentData.Status.Registration.IsRegistered)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Failed to fetch store details: " + err.Error(),
		})
	}

	var masterAgentReps []masterAgent.MasterAgentRep
	if masterAgentData.MasterAgentRep != nil {
		for _, masterAgentRep := range *masterAgentData.MasterAgentRep {
			masterAgentReps = append(masterAgentReps, masterAgent.MasterAgentRep{
				Id:          masterAgentRep.Id,
				RepName:     masterAgentRep.RepName,
				RepMobile:   masterAgentRep.RepMobile,
				RepPosition: masterAgentRep.RepPosition,
			})

		}
	}

	return c.Status(fiber.StatusOK).JSON(masterAgent.MasterAgentDetailResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		MasterAgentDetailRes: masterAgent.MasterAgentDetailRes{
			Id:        masterAgentData.Id,
			FirstName: masterAgentData.MasterAgent.FirstName,
			LastName:  masterAgentData.MasterAgent.LastName,
			Email:     masterAgentData.Login.Email,
			MobileNumber: masterAgent.MobileNumber{
				DialCode: masterAgentData.MasterAgent.MobileNumber.DialCode,
				Number:   masterAgentData.MasterAgent.MobileNumber.Number,
			},
			LandLine:       masterAgentData.MasterAgent.Landline,
			MasterAgentRep: &masterAgentReps,
			IsRegistered:   masterAgentData.Status.Registration.IsRegistered,
			PinNumber:      masterAgentData.MasterAgent.PinNumber,
			Address:        address,
			Stores:         storeDetails,
		},
	})
}

func fetchStoresByIds(masterAgentId primitive.ObjectID, dealerRegistrationStatus bool) ([]masterAgent.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	cursor, err := storeColl.Find(ctx, bson.M{"masterAgent.id": masterAgentId})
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

	var masterAgentStores []masterAgent.Stores
	for _, store := range stores {
		masterAgentStatus := false
		if status, exists := masterAgents[store.MasterAgent.Id]; exists {
			masterAgentStatus = status
		}

		masterAgentStores = append(masterAgentStores, masterAgent.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer: masterAgent.Dealer{
				Id:           store.Dealer.Id,
				FirstName:    store.Dealer.FirstName,
				LastName:     store.Dealer.LastName,
				IsRegistered: dealerRegistrationStatus,
			},
			MasterAgent: masterAgent.MasterAgent{
				Id:           store.MasterAgent.Id,
				FirstName:    store.MasterAgent.FirstName,
				LastName:     store.MasterAgent.LastName,
				IsRegistered: masterAgentStatus,
			},
		})
	}

	return masterAgentStores, nil
}
