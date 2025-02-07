package storeHandlers

import (
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"
	"tbvAssistant/entity/subEntity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary edit store
// @Description edit store
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param admin body store.EditStoreReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} store.EditStoreResDto
// @Router /admin/stores/edit-store [put]
func EditStore(c *fiber.Ctx) error {
	var (
		storeColl = database.GetCollection("store")
		data      store.EditStoreReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(store.EditStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"_id": data.StoreId,
	}

	var storeData entity.VeryNewStoreEntity
	err = database.GetCollection("store").FindOne(ctx, filter).Decode(&storeData)
	if err != nil {
		return c.Status(500).JSON(store.EditStoreResDto{
			Status:  false,
			Message: "Failed to get store data: " + err.Error(),
		})
	}

	var masterAgentData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": data.MasterAgentId}).Decode(&masterAgentData)
	if err != nil {
		return c.Status(500).JSON(store.EditStoreResDto{
			Status:  false,
			Message: "Failed to get masterAgent data: " + err.Error(),
		})
	}

	var dealerData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": data.MasterAgentId}).Decode(&dealerData)
	if err != nil {
		return c.Status(500).JSON(store.EditStoreResDto{
			Status:  false,
			Message: "Failed to get dealer data: " + err.Error(),
		})
	}

	subEntity := subEntity.VeryNewStoreSubEntity{
		TwsNumber:           data.TwsNumber,
		TspId:               data.TspId,
		StorePhoneNumber:    data.StorePhoneNumber,
		StoreEmail:          data.StoreEmail,
		BusinessName:        data.BusinessName,
		DbaName:             data.DbaName,
		StoreWhatsAppNumber: data.StoreWhatsAppNumber,
		Dealer: subEntity.VeryDealerStoreSubEntity{
			Id:        dealerData.Id,
			FirstName: dealerData.Dealer.FirstName,
			LastName:  dealerData.Dealer.LastName,
		},
		MasterAgent: subEntity.VeryMasterAgentStoreSubEntity{
			Id:        masterAgentData.Id,
			FirstName: masterAgentData.MasterAgent.FirstName,
			LastName:  masterAgentData.MasterAgent.LastName,
		},
		StoreAddress: subEntity.Address{
			MainOfficeAddress: data.StoreAddress.MainOfficeAddress,
			ZipCode:           data.StoreAddress.ZipCode,
			State:             data.StoreAddress.State,
			City:              data.StoreAddress.City,
			Address:           data.StoreAddress.Address,
		},
		UpdatedAt: time.Now().UTC(),
	}

	storeUpdate := bson.M{
		"$set": subEntity,
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.EditStoreResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		_, err = storeColl.UpdateOne(sessCtx, filter, storeUpdate)
		if err != nil {
			return nil, err
		}

		return nil, nil
	}
	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.EditStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(200).JSON(store.EditStoreResDto{
		Status:  true,
		Message: "Store updated successfully.",
	})

}
