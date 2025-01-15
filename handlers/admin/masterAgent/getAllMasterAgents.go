package masterAgent

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	masterAgent "tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch masterAgents
// @Description Fetch masterAgents
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Param isRegistered query bool true "isRegistered"
// @Produce json
// @Success 200 {object} masterAgent.GetMasterAgentsPaginationRes
// @Router /admin/masterAgents/get-all-masterAgent [get]
func FetchMasterAgentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	isRegistered := c.Query("isRegistered", "")
	if isRegistered == "" {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "isRegistered parameter is mandatory",
		})
	}

	masterAgentColl := database.GetCollection("masterAgent")

	isRegisteredBool, err := strconv.ParseBool(isRegistered)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Invalid isRegistered value. Expected 'true' or 'false'.",
		})
	}

	filter := bson.M{
		"isRegistered": isRegisteredBool,
		"isDeleted":    false,
	}

	if search != "" {
		words := strings.Fields(search)

		var nameConditions []bson.M
		for _, word := range words {
			nameConditions = append(nameConditions, bson.M{
				"$or": []bson.M{
					{"firstName": bson.M{"$regex": word, "$options": "i"}},
					{"lastName": bson.M{"$regex": word, "$options": "i"}},
				},
			})
		}

		filter["$and"] = nameConditions
	}
	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := masterAgentColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(masterAgent.GetMasterAgentsPaginationRes{
				Status:  false,
				Message: "masterAgent not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch masterAgent from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	masterAgents := []entity.MasterAgentEntity{}
	if err := cursor.All(ctx, &masterAgents); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Failed to decode masterAgents data: " + err.Error(),
		})
	}

	response := masterAgent.MasterAgentsPaginationResponse{
		Total:           0,
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      0,
		MasterAgentsRes: []masterAgent.GetMasterAgentsRes{},
	}

	for _, masterAgentData := range masterAgents {

		var noOfStores int64
		if masterAgentData.Store != nil {
			noOfStores = int64(len(masterAgentData.Store.StoreIds))
		}

		dealerRes := masterAgent.GetMasterAgentsRes{
			Id:           masterAgentData.Id,
			FirstName:    masterAgentData.FirstName,
			LastName:     masterAgentData.LastName,
			Email:        masterAgentData.Email,
			Number:       masterAgentData.Number,
			NoOfStores:   noOfStores,
			IsRegistered: masterAgentData.IsRegistered,
		}

		response.MasterAgentsRes = append(response.MasterAgentsRes, dealerRes)
	}

	totalCount, err := masterAgentColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Failed to count masterAgents: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := masterAgent.GetMasterAgentsPaginationRes{
		Status:  true,
		Message: "MasterAgents fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
