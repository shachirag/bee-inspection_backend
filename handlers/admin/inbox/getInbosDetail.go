package inbox

import (
	"tbvAssistant/database"
	inbox "tbvAssistant/dto/admin/inbox"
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
// @Param inboxId query string true "inboxId"
// @Param role query string true "role"
// @Produce json
// @Success 200 {object} inbox.InboxDetailResDto
// @Router /customerAdmin/inboxs/get-inbox-detail [get]
func FetchInboxById(c *fiber.Ctx) error {
	inboxId := c.Query("inboxId", "")
	if inboxId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "inboxId is mandatory",
		})
	}

	inboxObjId, err := primitive.ObjectIDFromHex(inboxId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "failed to convert objectId",
		})
	}

	roleId := c.Query("role", "")
	if roleId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "role is mandatory",
		})
	}

	var inboxData entity.InboxEntity
	inboxColl := database.GetCollection("inbox")
	err = inboxColl.FindOne(ctx, bson.M{"_id": inboxObjId}).Decode(&inboxData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Inbox not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch inbox data: " + err.Error(),
		})
	}

	var pinNumber *string
	var address *inbox.Address
	var storeDetails []inbox.Stores

	switch roleId {
	case "dealer":
		var dealerData entity.DealerEntity
		err = database.GetCollection("dealer").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&dealerData)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Dealer not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Failed to fetch dealer data: " + err.Error(),
			})
		}
		pinNumber = dealerData.PinNumber
		address = &inbox.Address{
			MainOfficeAddress: dealerData.Address.MainOfficeAddress,
			City:              dealerData.Address.City,
			State:             dealerData.Address.State,
			Address:           dealerData.Address.Address,
			ZipCode:           dealerData.Address.ZipCode,
		}
		if dealerData.Store != nil {
			districtStoreIds := []primitive.ObjectID{}
			if dealerData.Store.DistrictStores != nil {
				for _, districtStore := range *dealerData.Store.DistrictStores {
					districtStoreIds = append(districtStoreIds, districtStore.StoreIds...)
				}
			}

			storeIds := []primitive.ObjectID{}
			if dealerData.Store != nil {
				storeIds = dealerData.Store.StoreIds
			}

			combinedStoreIds := append(districtStoreIds, storeIds...)
			if len(combinedStoreIds) > 0 {
				storeDetails, err = fetchStoresByIds(combinedStoreIds)
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
						Status:  false,
						Message: "Failed to fetch store details: " + err.Error(),
					})
				}
			}
		}
	case "masterAgent":
		var masterAgentData entity.MasterAgentEntity
		err = database.GetCollection("masterAgent").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&masterAgentData)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "masterAgentData not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Failed to fetch masterAgentData data: " + err.Error(),
			})
		}
		pinNumber = nil
		address = nil
		if masterAgentData.Store != nil {
			storeDetails, err = fetchStoresByIds(masterAgentData.Store.StoreIds)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Failed to fetch store details: " + err.Error(),
				})
			}
		}
	default:
		var userData entity.NewUserEntity
		err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&userData)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "User not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Failed to fetch user data: " + err.Error(),
			})
		}
		pinNumber = userData.PinNumber
		address = &inbox.Address{
			MainOfficeAddress: userData.BusinessAddress.MainOfficeAddress,
			City:              userData.BusinessAddress.City,
			State:             userData.BusinessAddress.State,
			Address:           userData.BusinessAddress.Address,
			ZipCode:           userData.BusinessAddress.ZipCode,
		}
		if userData.StoreInformation != nil {
			districtStoreIds := []primitive.ObjectID{}
			if userData.StoreInformation.DistrictStores != nil {
				for _, districtStore := range *userData.StoreInformation.DistrictStores {
					districtStoreIds = append(districtStoreIds, districtStore.StoreIds...)
				}
			}

			storeIds := []primitive.ObjectID{}
			if userData.StoreInformation != nil {
				storeIds = userData.StoreInformation.StoreIds
			}

			combinedStoreIds := append(districtStoreIds, storeIds...)
			if len(combinedStoreIds) > 0 {
				storeDetails, err = fetchStoresByIds(combinedStoreIds)
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
						Status:  false,
						Message: "Failed to fetch store details: " + err.Error(),
					})
				}
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(inbox.InboxDetailResDto{
		Status:  true,
		Message: "Inbox data retrieved successfully",
		InboxDetailRes: inbox.InboxDetailRes{
			Id:        inboxData.Id,
			FirstName: inboxData.FirstName,
			LastName:  inboxData.LastName,
			Email:     inboxData.Email,
			Number:    inboxData.Number,
			PinNumber: pinNumber,
			Address:   address,
			Stores:    storeDetails,
		},
	})
}

func fetchStoresByIds(storeIds []primitive.ObjectID) ([]inbox.Stores, error) {
	storeColl := database.GetCollection("store")
	dealerColl := database.GetCollection("dealer")
	masterAgentColl := database.GetCollection("masterAgent")

	cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []inbox.Stores
	var dealerIdSet = make(map[string]struct{})
	var masterAgentIdSet = make(map[string]struct{})

	for cursor.Next(ctx) {
		var storeEntity entity.StoreEntity
		if err := cursor.Decode(&storeEntity); err != nil {
			return nil, err
		}

		dealerIdSet[storeEntity.Dealer.Id] = struct{}{}

		masterAgentIdSet[storeEntity.MasterAgent.Id] = struct{}{}

		stores = append(stores, inbox.Stores{
			Id:           storeEntity.Id,
			BusinessName: storeEntity.BusinessName,
			TspId:        storeEntity.TspId,
			Email:        storeEntity.Email,
			Dealer: inbox.Dealer{
				Id: storeEntity.Dealer.Id,
			},
			MasterAgent: inbox.MasterAgent{
				Id: storeEntity.MasterAgent.Id,
			},
		})
	}

	dealerIds := make([]string, 0, len(dealerIdSet))
	for id := range dealerIdSet {
		dealerIds = append(dealerIds, id)
	}
	var dealers []entity.DealerEntity
	if len(dealerIds) > 0 {
		dealerCursor, err := dealerColl.Find(ctx, bson.M{"_id": bson.M{"$in": dealerIds}})
		if err != nil {
			return nil, err
		}
		defer dealerCursor.Close(ctx)
		if err := dealerCursor.All(ctx, &dealers); err != nil {
			return nil, err
		}
	}

	masterAgentIds := make([]string, 0, len(masterAgentIdSet))
	for id := range masterAgentIdSet {
		masterAgentIds = append(masterAgentIds, id)
	}
	var masterAgents []entity.MasterAgentEntity
	if len(masterAgentIds) > 0 {
		masterAgentCursor, err := masterAgentColl.Find(ctx, bson.M{"_id": bson.M{"$in": masterAgentIds}})
		if err != nil {
			return nil, err
		}
		defer masterAgentCursor.Close(ctx)
		if err := masterAgentCursor.All(ctx, &masterAgents); err != nil {
			return nil, err
		}
	}

	dealerMap := make(map[string]entity.DealerEntity)
	for _, dealer := range dealers {
		dealerMap[dealer.Id] = dealer
	}

	masterAgentMap := make(map[string]entity.MasterAgentEntity)
	for _, masterAgent := range masterAgents {
		masterAgentMap[masterAgent.Id] = masterAgent
	}

	for i, store := range stores {
		if dealer, ok := dealerMap[store.Dealer.Id]; ok {
			stores[i].Dealer.FirstName = dealer.FirstName
			stores[i].Dealer.LastName = dealer.LastName
			stores[i].Dealer.IsRegistered = dealer.IsRegistered
		}
		if masterAgent, ok := masterAgentMap[store.MasterAgent.Id]; ok {
			stores[i].MasterAgent.FirstName = masterAgent.FirstName
			stores[i].MasterAgent.LastName = masterAgent.LastName
			stores[i].MasterAgent.IsRegistered = masterAgent.IsRegistered
		}
	}

	return stores, nil
}
