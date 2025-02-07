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
// @Param storeId query string false "storeId"
// @Produce json
// @Success 200 {object} incident.GetIncidentsPaginationRes
// @Router /customer/incidents/get-incidents [get]
func FetchIncidentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	storeId := c.Query("storeId", "")
	incidentType := c.Query("incidentType", "")

	var storeObjId primitive.ObjectID
	if storeId != "" {
		var err error
		storeObjId, err = primitive.ObjectIDFromHex(storeId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to convert storeId to ObjectId",
			})
		}
	}

	middlewareData := middleware.GetMiddlewareData(c)

	incidentColl := database.GetCollection("incident")

	filter := bson.M{}

	if incidentType == "myself" {
		filter["userId"] = middlewareData.Id
	}

	if storeId != "" {
		filter["storeId"] = storeObjId
	}

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"createdAt": -1})

	cursor, err := incidentColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "No incidents found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch incidents: " + err.Error(),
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

	userIds := []primitive.ObjectID{}
	storeIds := []primitive.ObjectID{}
	incidents := []entity.IncidentEntity{}

	for cursor.Next(ctx) {
		var incidentData entity.IncidentEntity
		if err := cursor.Decode(&incidentData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to decode incident data: " + err.Error(),
			})
		}

		userIds = append(userIds, incidentData.UserId)
		if incidentData.StoreId != primitive.NilObjectID {
			storeIds = append(storeIds, incidentData.StoreId)
		}

		incidents = append(incidents, incidentData)
	}

	// Fetch User Details
	userDetails := make(map[primitive.ObjectID]entity.VeryUserEntity)
	if len(userIds) > 0 {
		userDetails, err = dataAccess.FetchUserDetails(userIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch user details: " + err.Error(),
			})
		}
	}

	// Fetch Store Details
	storeDetails := make(map[primitive.ObjectID]entity.VeryNewStoreEntity)
	if len(storeIds) > 0 {
		storeColl := database.GetCollection("store")
		storeCursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		for storeCursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := storeCursor.Decode(&store); err == nil {
				storeDetails[store.Id] = store
			}
		}
	}

	// Map Data to Response
	for _, incidentData := range incidents {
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

		// Add User Details
		if user, exists := userDetails[incidentData.UserId]; exists {
			var zipCode *string
			submittedBy := ""

			switch user.Role {
			case "dealer":
				zipCode = user.Dealer.PinNumber
				submittedBy = user.Dealer.FirstName + " " + user.Dealer.LastName
			case "storeManager":
				zipCode = user.StoreManager.PinNumber
				submittedBy = user.StoreManager.FirstName + " " + user.StoreManager.LastName
			case "districtManager":
				zipCode = user.DistrictManager.PinNumber
				submittedBy = user.DistrictManager.FirstName + " " + user.DistrictManager.LastName
			case "storeAssistantManager":
				zipCode = user.StoreAssistantManager.PinNumber
				submittedBy = user.StoreAssistantManager.FirstName + " " + user.StoreAssistantManager.LastName
			case "storeAssociate":
				zipCode = user.StoreAssociate.PinNumber
				submittedBy = user.StoreAssociate.FirstName + " " + user.StoreAssociate.LastName
			case "operation":
				zipCode = user.Operation.PinNumber
				submittedBy = user.Operation.FirstName + " " + user.Operation.LastName
			}

			incidentRes.ZipCode = zipCode
			incidentRes.PositionShortName = user.RoleShortName
			incidentRes.SubmittedBy = submittedBy
		}

		// Add Store Details
		if store, exists := storeDetails[incidentData.StoreId]; exists {
			incidentRes.Store = incident.Store{
				Id:        store.Id,
				StoreName: store.BusinessName,
			}
		}

		response.IncidentsRes = append(response.IncidentsRes, incidentRes)
	}

	// Get Total Count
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
		Message: "Incidents fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
