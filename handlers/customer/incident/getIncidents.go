package incidentHandlers

import (
	"math"
	"strconv"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/customer/incident"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch incidents
// @Description Fetch incidents
// @Tags customer
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param incidentType query string false "get incidents"
// @Produce json
// @Success 200 {object} incident.GetIncidentsPaginationRes
// @Router /customer/incidents/get-incidents [get]
func FetchIncidentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	incidentType := c.Query("incidentType", "")

	incidentColl := database.GetCollection("incident")

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{}
	if incidentType == "myself" {
		filter["userId"] = customerData.Id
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

	for i := range response.IncidentsRes {
		if i < len(userIds) {
			user, exists := userDetails[userIds[i]]
			if exists {
				var storeId primitive.ObjectID
				var storeName string
				if user.Store != nil {
					storeId = user.Store.Id
					storeName = user.Store.StoreName
				}
				response.IncidentsRes[i].Store.Id = storeId
				response.IncidentsRes[i].Store.StoreName = storeName
				response.IncidentsRes[i].UserId = user.Id
				// response.IncidentsRes[i].RepName = user.StoreName
				response.IncidentsRes[i].ZipCode = user.ZipCode
				response.IncidentsRes[i].PositionShortName = user.PostionShortName
				response.IncidentsRes[i].SubmittedBy = user.FirstName + " " + user.LastName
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
