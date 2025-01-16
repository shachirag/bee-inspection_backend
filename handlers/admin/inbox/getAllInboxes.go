package inbox

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	inbox "tbvAssistant/dto/admin/inbox"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary get all inboxes
// @Description get all inboxes
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Produce json
// @Success 200 {object} inbox.GetInboxPaginationRes
// @Router /customerAdmin/inboxes/get-all-inboxes [get]
func FetchAllInboxesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")

	middlewareData := middleware.GetMiddlewareData(c)

	inboxColl := database.GetCollection("inbox")

	filter := bson.M{
		"status":        "pending",
		"displayedOnly": middlewareData.Position,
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

	cursor, err := inboxColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(inbox.GetInboxPaginationRes{
				Status:  false,
				Message: "inbox not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to fetch inbox from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	inboxs := []entity.InboxEntity{}
	if err := cursor.All(ctx, &inboxs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to decode inboxs data: " + err.Error(),
		})
	}

	response := inbox.InboxPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		InboxRes:    []inbox.GetInboxRes{},
	}

	for _, inboxData := range inboxs {
		inboxRes := inbox.GetInboxRes{
			Id:            inboxData.Id,
			FirstName:     inboxData.FirstName,
			LastName:      inboxData.LastName,
			Email:         inboxData.Email,
			Number:        inboxData.Number,
			Role:          inboxData.Role,
			DisplayedOnly: inboxData.DisplayedOnly,
		}

		response.InboxRes = append(response.InboxRes, inboxRes)
	}

	totalCount, err := inboxColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to count inboxs: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := inbox.GetInboxPaginationRes{
		Status:  true,
		Message: "Inboxs fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
