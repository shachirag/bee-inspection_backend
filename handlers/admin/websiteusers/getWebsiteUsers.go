package websiteUsersHandlers

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch website users
// @Description Fetch website users
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "name"
// @Produce json
// @Success 200 {object} websiteUsers.GetWebsiteUsersPaginationRes
// @Router /admin/websiteUsers/get-website-users [get]
func FetchWebsiteUsersWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	search := c.Query("search", "")

	userColl := database.GetCollection("user")

	filter := bson.M{
		"role":      "sales_member",
		"status":    "accepted",
		"isDeleted": false,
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

	cursor, err := userColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(websiteUsers.GetWebsiteUsersPaginationRes{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.GetWebsiteUsersPaginationRes{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := websiteUsers.WebsiteUsersPaginationResponse{
		Total:           0,
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      0,
		WebsiteUsersRes: []websiteUsers.GetWebsiteUsersRes{},
	}

	for cursor.Next(ctx) {
		var userData entity.UserEntity
		err := cursor.Decode(&userData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.GetWebsiteUsersPaginationRes{
				Status:  false,
				Message: "Failed to decode user data: " + err.Error(),
			})
		}

		var storeId primitive.ObjectID
		var storeName string
		if userData.Store != nil {
			storeId = userData.Store.Id
			storeName = userData.Store.StoreName
		}

		websiteUsersRes := websiteUsers.GetWebsiteUsersRes{
			Id:                userData.Id,
			FirstName:         userData.FirstName,
			LastName:          userData.LastName,
			Email:             userData.Email,
			Image:             userData.Image,
			Number:            userData.Number,
			// Role:              userData.Role,
			Position:          userData.Position,
			PositionShortName: userData.PostionShortName,
			Store: &websiteUsers.Store{
				Id:        storeId,
				StoreName: storeName,
			},
			ZipCode: userData.ZipCode,
			TspId:   userData.TspId,
			// Permissions: websiteUsers.Permissions{
			// 	// IncidentExport: userData.Permissions.IncidentExport,
			// 	Calculator: websiteUsers.Calculator{
			// 		Calculator: userData.Permissions.Calculator.Calculator,
			// 		Sheets:     mapSheetsData(userData.Permissions.Calculator.Sheets),
			// 	},
			// },
			SalesPermissions: userData.SalesPermissions,
		}

		response.WebsiteUsersRes = append(response.WebsiteUsersRes, websiteUsersRes)

	}

	totalCount, err := userColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.GetWebsiteUsersPaginationRes{
			Status:  false,
			Message: "Failed to count users: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := websiteUsers.GetWebsiteUsersPaginationRes{
		Status:  true,
		Message: "Users fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func mapSheetsData(entitySheets *[]entity.SheetsData) *[]websiteUsers.SheetsData {
	if entitySheets == nil {
		return nil
	}
	var websiteSheets []websiteUsers.SheetsData
	for _, sheet := range *entitySheets {
		websiteSheets = append(websiteSheets, websiteUsers.SheetsData{
			SheetNumber: sheet.SheetNumber,
			SheetId:     sheet.SheetId,
		})
	}
	return &websiteSheets
}
