package storeHandlers

import (
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary add store
// @Description add store
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body store.AddStoreReqDto true "add store"
// @Produce json
// @Success 200 {object} store.AddStoreResDto
// @Router /admin/stores/add-store [post]
func AddStore(c *fiber.Ctx) error {
	var (
		storeColl = database.GetCollection("store")
		data      store.AddStoreReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"tspId": data.TspId,
	}

	exists, err := storeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "store with this tspId already exists.",
		})
	}

	var dealerData entity.VeryUserEntity
	userColl := database.GetCollection("user")
	err = userColl.FindOne(ctx, bson.M{"_id": data.DealerId}).Decode(&dealerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
				Status:  false,
				Message: "dealer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Failed to fetch dealer data: " + err.Error(),
		})
	}

	var masterAgentData entity.MasterAgentEntity
	masterAgentColl := database.GetCollection("masterAgent")
	err = masterAgentColl.FindOne(ctx, bson.M{"_id": data.MasterAgentId}).Decode(&masterAgentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
				Status:  false,
				Message: "masterAgent not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Failed to fetch masterAgent data: " + err.Error(),
		})
	}

	storeData := entity.VeryNewStoreEntity{
		Id:                  primitive.NewObjectID(),
		StoreWhatsAppNumber: data.WhatsApp,
		Dealer: entity.VeryDealerStoreEntity{
			Id:        data.DealerId,
			FirstName: dealerData.Dealer.FirstName,
			LastName:  dealerData.Dealer.LastName,
		},
		MasterAgent: entity.VeryMasterAgentStoreEntity{
			Id:        data.MasterAgentId,
			FirstName: dealerData.MasterAgent.FirstName,
			LastName:  dealerData.MasterAgent.LastName,
		},
		IsDeleted:        false,
		DbaName:          data.DbaName,
		StorePhoneNumber: data.ContactNumber,
		StoreAddress: entity.Address{
			MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
			ZipCode:           data.BusinessAddress.ZipCode,
			State:             data.BusinessAddress.State,
			City:              data.BusinessAddress.City,
			Address:           data.BusinessAddress.Address,
		},
		BusinessName: data.BusinessName,
		StoreEmail:   strings.ToLower(data.Email),
		TspId:        data.TspId,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	_, err = storeColl.InsertOne(ctx, storeData)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Failed to insert store data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(store.AddStoreResDto{
		Status:  true,
		Message: "Store added successfully.",
	})

}
