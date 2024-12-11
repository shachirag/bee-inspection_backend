package incidentsHandlers

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"tbvAssistant/utils/dataAccess"
	"time"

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
// @Param type query string false "type"
// @Param search query string false "search"
// @Param role query string false "role"
// @Param brand query string false "brand"
// @Param zipCode query string false "zipCode"
// @Param fromDate query string false "Filter vacation experts by fromDate (in DD-MM-YYYY format)"
// @Param toDate query string false "Filter vacation experts by toDate (in DD-MM-YYYY format)"
// @Produce json
// @Success 200 {object} incident.GetIncidentsPaginationRes
// @Router /admin/incidents/get-incidents [get]
func FetchAdminIncidentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	role := c.Query("role", "")
	brand := c.Query("brand", "")
	incidentType := c.Query("type", "")
	zipCode := c.Query("zipCode", "")
	fromDateStr := c.Query("fromDate", "")
	toDateStr := c.Query("toDate", "")

	var fromDate, toDate time.Time
	var err error
	if fromDateStr != "" {
		fromDate, err = utils.ParseDate(fromDateStr)
		if err != nil {
			return c.Status(400).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "fromDate must be of type DD-MM-YYYY",
			})
		}
	}

	if toDateStr != "" {
		toDate, err = utils.ParseDate(toDateStr)
		if err != nil {
			return c.Status(400).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "toDate must be of type DD-MM-YYYY",
			})
		}
	}

	incidentColl := database.GetCollection("incident")
	userColl := database.GetCollection("user")

	filter := bson.M{}
	if search != "" {
		filter["shortDescription"] = bson.M{"$regex": search, "$options": "i"}
	}

	if brand != "" {
		filter["brand"] = brand
	}

	if incidentType != "" {
		filter["type"] = incidentType
	}

	if !fromDate.IsZero() && !toDate.IsZero() {
		toDate = toDate.Add(24*time.Hour - time.Nanosecond)
		filter["createdAt"] = bson.M{
			"$gte": fromDate,
			"$lte": toDate,
		}
	} else {
		if !fromDate.IsZero() {
			filter["createdAt"] = bson.M{
				"$gte": fromDate,
			}
		}

		if !toDate.IsZero() {
			toDate = toDate.Add(24*time.Hour - time.Nanosecond)
			filter["createdAt"] = bson.M{
				"$lte": toDate,
			}
		}
	}

	userFilter := bson.M{}
	if role != "" {
		userFilter["position"] = role
	}

	if zipCode != "" {
		userFilter["zipCode"] = bson.M{"$regex": zipCode, "$options": "i"}
	}

	var customerIds []string
	if len(userFilter) > 0 {
		cursor, err := userColl.Find(ctx, userFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch users from MongoDB: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var user entity.UserEntity
			if err := cursor.Decode(&user); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
					Status:  false,
					Message: "Failed to decode user data: " + err.Error(),
				})
			}
			customerIds = append(customerIds, user.Id)
		}

		if err := cursor.Err(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Error occurred during user cursor iteration: " + err.Error(),
			})
		}
	}

	if len(userFilter) > 0 && len(customerIds) == 0 {
		return c.Status(fiber.StatusOK).JSON(incident.GetIncidentsPaginationRes{
			Status:  true,
			Message: "No incidents found",
			Data: incident.IncidentsPaginationResponse{
				Total:        0,
				PerPage:      limit,
				CurrentPage:  page,
				TotalPages:   0,
				IncidentsRes: []incident.GetIncidentsRes{},
			},
		})
	}

	if len(customerIds) > 0 {
		filter["userId"] = bson.M{"$in": customerIds}
	}

	sortOptions := options.Find().SetSort(bson.M{"createdAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := incidentColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "incident not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch incident from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := incident.IncidentsPaginationResponse{
		Total:        0,
		PerPage:      limit,
		CurrentPage:  page,
		TotalPages:   0,
		IncidentsRes: []incident.GetIncidentsRes{},
	}

	userIds := []string{}
	for cursor.Next(ctx) {
		var incidentData entity.IncidentEntity
		err := cursor.Decode(&incidentData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to decode incident data: " + err.Error(),
			})
		}

		userIds = append(userIds, incidentData.UserId)

		incidentRes := incident.GetIncidentsRes{
			Id:               incidentData.Id,
			Inc:              incidentData.IncidentId,
			Date:             incidentData.CreatedAt.Format("02-01-2006T15:04:05.347+00:00"),
			Type:             incidentData.Type,
			ShortDesc:        incidentData.ShortDescription,
			LongDesc:         incidentData.LongDescription,
			Sim:              incidentData.Sim,
			Esn:              incidentData.Esn,
			UploadMedia:      incidentData.UploadMedia,
			PasteScreenshots: incidentData.PasteScreenshots,
			Brand:            incidentData.Brand,
			Phone:            incidentData.Number,
		}

		response.IncidentsRes = append(response.IncidentsRes, incidentRes)

	}

	var userDetails map[string]entity.UserEntity
	if len(userIds) > 0 {
		userDetails, err = dataAccess.FetchUserDetails(userIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch user details: " + err.Error(),
			})
		}
	}

	fmt.Println("241")
	for i, _ := range response.IncidentsRes {
		if i < len(userIds) {
			user, exists := userDetails[userIds[i]]
			if exists {
				var storeId primitive.ObjectID
				var storeName string
				if user.Store != nil {
					storeId = user.Store.Id
					storeName = user.Store.StoreName
				}

				response.IncidentsRes[i].StoreId = &user.Store.Id
				response.IncidentsRes[i].StoreName = &user.Store.StoreName
				response.IncidentsRes[i].Position = user.Position
				// response.IncidentsRes[i].RepName = ""
				response.IncidentsRes[i].ZipCode = user.ZipCode
				response.IncidentsRes[i].SubmittedBy = user.FirstName + " " + user.LastName
				response.IncidentsRes[i].User.Id = user.Id
				response.IncidentsRes[i].User.FirstName = user.FirstName
				response.IncidentsRes[i].User.LastName = user.LastName
				response.IncidentsRes[i].User.Email = user.Email
				response.IncidentsRes[i].User.Image = user.Image
				response.IncidentsRes[i].User.Number = user.Number
				response.IncidentsRes[i].User.Role = user.Role
				response.IncidentsRes[i].User.Position = user.Position
				response.IncidentsRes[i].User.StoreId = &storeId
				response.IncidentsRes[i].User.StoreName = &storeName
				response.IncidentsRes[i].User.ZipCode = user.ZipCode
				response.IncidentsRes[i].User.TspId = user.TspId
			}
		}
	}

	totalCount, err := incidentColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to count incidents: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := incident.GetIncidentsPaginationRes{
		Status:  true,
		Message: "Incidents fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
