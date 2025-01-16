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

	roleId := c.Query("role", "")
	if roleId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "role is mandatory",
		})
	}

	var userId string
	var firstName string
	var lastName string
	var email string
	var number string
	var pinNumber *string
	var isRegistered bool
	var address *dealer.Address
	var storeDetails []dealer.Stores
	var masterAgentRep []dealer.MasterAgentRep

	var err error
	switch roleId {
	case "dealer":
		var dealerData entity.DealerEntity
		err = database.GetCollection("dealer").FindOne(ctx, bson.M{"_id": id}).Decode(&dealerData)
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
		pinNumber = dealerData.PinNumber
		userId = dealerData.Id
		firstName = dealerData.FirstName
		lastName = dealerData.LastName
		email = dealerData.Email
		number = dealerData.Number
		isRegistered = dealerData.IsRegistered
		masterAgentRep = nil
		address = &dealer.Address{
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
			storeIds := dealerData.Store.StoreIds

			combinedStoreIds := append(districtStoreIds, storeIds...)
			if len(combinedStoreIds) > 0 {
				storeDetails, err = fetchStoresByIds(combinedStoreIds)
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
						Status:  false,
						Message: "Failed to fetch store details: " + err.Error(),
					})
				}
			}
		}
	case "masterAgent":
		var masterAgentData entity.MasterAgentEntity
		err = database.GetCollection("masterAgent").FindOne(ctx, bson.M{"_id": id}).Decode(&masterAgentData)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(dealer.DealerDetailResDto{
					Status:  false,
					Message: "masterAgentData not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
				Status:  false,
				Message: "Failed to fetch masterAgentData data: " + err.Error(),
			})
		}
		pinNumber = nil
		address = nil
		userId = masterAgentData.Id
		firstName = masterAgentData.FirstName
		lastName = masterAgentData.LastName
		email = masterAgentData.Email
		number = masterAgentData.Number
		isRegistered = masterAgentData.IsRegistered

		if masterAgentData.MasterAgentRep != nil && len(*masterAgentData.MasterAgentRep) > 0 {
			for _, rep := range *masterAgentData.MasterAgentRep {
				masterAgentRep = append(masterAgentRep, dealer.MasterAgentRep{
					Id:          rep.Id,
					RepName:     rep.RepName,
					RepMobile:   rep.RepMobile,
					RepPosition: rep.RepPosition,
				})
			}
		}

		if masterAgentData.Store != nil {
			storeDetails, err = fetchStoresByIds(masterAgentData.Store.StoreIds)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
					Status:  false,
					Message: "Failed to fetch store details: " + err.Error(),
				})
			}
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.DealerDetailResDto{
		Status:  true,
		Message: "data retrieved successfully",
		DealerDetailRes: dealer.DealerDetailRes{
			Id:             userId,
			FirstName:      firstName,
			LastName:       lastName,
			Email:          email,
			Number:         number,
			IsRegistered:   isRegistered,
			PinNumber:      pinNumber,
			Address:        address,
			MasterAgentRep: &masterAgentRep,
			Stores:         storeDetails,
		},
	})
}

func fetchStoresByIds(storeIds []primitive.ObjectID) ([]dealer.Stores, error) {
	storeColl := database.GetCollection("store")
	dealerColl := database.GetCollection("dealer")
	masterAgentColl := database.GetCollection("masterAgent")

	cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []dealer.Stores
	var dealerIdSet = make(map[string]struct{})
	var masterAgentIdSet = make(map[string]struct{})

	for cursor.Next(ctx) {
		var storeEntity entity.StoreEntity
		if err := cursor.Decode(&storeEntity); err != nil {
			return nil, err
		}

		dealerIdSet[storeEntity.Dealer.Id] = struct{}{}

		masterAgentIdSet[storeEntity.MasterAgent.Id] = struct{}{}

		stores = append(stores, dealer.Stores{
			Id:           storeEntity.Id,
			BusinessName: storeEntity.BusinessName,
			TspId:        storeEntity.TspId,
			Email:        storeEntity.Email,
			Dealer: dealer.Dealer{
				Id: storeEntity.Dealer.Id,
			},
			MasterAgent: dealer.MasterAgent{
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
