package storeHandlers

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch store detail
// @Description Fetch store detail
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param storeId query string true "inboxId"
// @Produce json
// @Success 200 {object} store.StoreDetailResDto
// @Router /admin/stores/get-store-detail [get]
func FetchStoreById(c *fiber.Ctx) error {
	storeId := c.Query("storeId", "")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "storeId is mandatory",
		})
	}

	storeObjId, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Invalid storeId format",
		})
	}

	var storeData entity.StoreEntity
	storeColl := database.GetCollection("store")
	err = storeColl.FindOne(ctx, bson.M{"_id": storeObjId}).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
				Status:  false,
				Message: "store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Failed to fetch store data: " + err.Error(),
		})
	}

	var masterAgentData entity.MasterAgentEntity
	masterAgentColl := database.GetCollection("masterAgent")
	err = masterAgentColl.FindOne(ctx, bson.M{"_id": storeData.MasterAgent.Id}).Decode(&masterAgentData)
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

	var dealerData entity.DealerEntity
	dealerColl := database.GetCollection("dealer")
	err = dealerColl.FindOne(ctx, bson.M{"_id": storeData.Dealer.Id}).Decode(&dealerData)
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

	return c.Status(fiber.StatusOK).JSON(store.StoreDetailResDto{
		Status:  true,
		Message: "Store data retrieved successfully",
		StoreDetailRes: store.StoreDetailRes{
			Id:               storeData.Id,
			BusinessName:     storeData.BusinessName,
			Dba:              storeData.DbaName,
			StorePhoneNumber: storeData.StorePhoneNumber,
			Whatsapp:         storeData.WhatsApp,
			TspId:            storeData.TspId,
			Email:            storeData.Email,
			Address: store.Address{
				MainOfficeAddress: storeData.BusinessAddress.MainOfficeAddress,
				City:              storeData.BusinessAddress.City,
				State:             storeData.BusinessAddress.State,
				Address:           storeData.BusinessAddress.Address,
				ZipCode:           storeData.BusinessAddress.ZipCode,
			},
			Dealer: store.Dealer{
				Id:           storeData.Dealer.Id,
				FirstName:    dealerData.FirstName,
				LastName:     dealerData.LastName,
				IsRegistered: dealerData.IsRegistered,
			},
			MasterAgent: store.MasterAgent{
				Id:           storeData.MasterAgent.Id,
				FirstName:    masterAgentData.FirstName,
				LastName:     masterAgentData.LastName,
				IsRegistered: masterAgentData.IsRegistered,
			},
		},
	})
}
