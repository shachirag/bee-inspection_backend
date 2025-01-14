package storeHandlers

import (
	"context"
	"math"
	"strconv"
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch incidents
// @Description Fetch incidents
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Produce json
// @Success 200 {object} store.GetStoresPaginationRes
// @Router /admin/stores/get-all-stores [get]
func FetchStoresWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")

	storeColl := database.GetCollection("store")
	dealerColl := database.GetCollection("dealer")
	masterAgentColl := database.GetCollection("masterAgent")

	filter := bson.M{
		"isDeleted": false,
	}
	if search != "" {
		filter["businessName"] = bson.M{"$regex": search, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := storeColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
			Status:  false,
			Message: "Failed to fetch store from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	stores := []entity.StoreEntity{}
	if err := cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
			Status:  false,
			Message: "Failed to decode store data: " + err.Error(),
		})
	}

	dealerIdSet := make(map[primitive.ObjectID]struct{})
	for _, store := range stores {
		dealerIdSet[store.Dealer.Id] = struct{}{}
	}

	dealerIdsList := []primitive.ObjectID{}
	for id := range dealerIdSet {
		dealerIdsList = append(dealerIdsList, id)
	}

	dealers := []entity.DealerEntity{}
	if len(dealerIdsList) > 0 {
		dealerFilter := bson.M{"_id": bson.M{"$in": dealerIdsList}}
		dealerCursor, err := dealerColl.Find(ctx, dealerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Failed to fetch dealer details: " + err.Error(),
			})
		}
		defer dealerCursor.Close(ctx)
		if err := dealerCursor.All(ctx, &dealers); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Failed to decode dealer details: " + err.Error(),
			})
		}
	}

	masterAgentIdSet := make(map[primitive.ObjectID]struct{})
	for _, store := range stores {
		masterAgentIdSet[store.MasterAgent.Id] = struct{}{}
	}

	masterAgentIdsList := []primitive.ObjectID{}
	for id := range masterAgentIdSet {
		masterAgentIdsList = append(masterAgentIdsList, id)
	}

	masterAgents := []entity.MasterAgentEntity{}
	if len(masterAgentIdsList) > 0 {
		masterAgentFilter := bson.M{"_id": bson.M{"$in": masterAgentIdsList}}
		masterAgentCursor, err := masterAgentColl.Find(ctx, masterAgentFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Failed to fetch masterAgent details: " + err.Error(),
			})
		}
		defer masterAgentCursor.Close(ctx)
		if err := masterAgentCursor.All(ctx, &masterAgents); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Failed to decode masterAgent details: " + err.Error(),
			})
		}
	}

	dealerMap := make(map[primitive.ObjectID]entity.DealerEntity)
	for _, dealer := range dealers {
		dealerMap[dealer.Id] = dealer
	}

	masterAgentMap := make(map[primitive.ObjectID]entity.MasterAgentEntity)
	for _, masterAgent := range masterAgents {
		masterAgentMap[masterAgent.Id] = masterAgent
	}

	response := store.StoresPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		StoresRes:   []store.GetStoresRes{},
	}

	for _, storeData := range stores {
		dealerDetails := dealerMap[storeData.Dealer.Id]
		masterAgentDetails := masterAgentMap[storeData.MasterAgent.Id]

		storeRes := store.GetStoresRes{
			Id:           storeData.Id,
			BusinessName: storeData.BusinessName,
			TspId:        storeData.TspId,
			Email:        storeData.Email,
			Dealer: store.Dealer{
				Id:           storeData.Dealer.Id,
				FirstName:    dealerDetails.FirstName,
				LastName:     dealerDetails.LastName,
				IsRegistered: dealerDetails.IsRegistered,
			},
			MasterAgent: store.MasterAgent{
				Id:           storeData.MasterAgent.Id,
				FirstName:    masterAgentDetails.FirstName,
				LastName:     masterAgentDetails.LastName,
				IsRegistered: masterAgentDetails.IsRegistered,
			},
		}

		response.StoresRes = append(response.StoresRes, storeRes)
	}

	// Count total documents
	totalCount, err := storeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
			Status:  false,
			Message: "Failed to count stores: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := store.GetStoresPaginationRes{
		Status:  true,
		Message: "Stores fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
