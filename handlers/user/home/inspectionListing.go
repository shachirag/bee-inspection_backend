package homeHandlers

// import (
// 	"bee_inspection/database"
// 	"bee_inspection/dto/user/home"
// 	"bee_inspection/entity"
// 	"math"
// 	"strconv"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// // @Summary Fetch inspections
// // @Description Fetch inspections
// // @Tags user
// // @Accept application/json
// //
// //	@Param Authorization header	string true	"Authentication header"
// //
// // @Param page query int false "Page no. to fetch the products for 1"
// // @Param perPage query int false "Limit of products to fetch is 15"
// // @Produce json
// // @Success 200 {object} home.GetInspectionPaginationRes
// // @Router /user/home/get-inspections [get]
// func FetchAdminInspectionWithPagination(c *fiber.Ctx) error {
// 	page, _ := strconv.Atoi(c.Query("page", "1"))
// 	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	
// 	filter := bson.M{}

// 	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
// 	skip := (page - 1) * limit
// 	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

// 	cursor, err := database.GetCollection("inspection").Find(ctx, filter, findOptions, sortOptions)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(home.GetInspectionPaginationRes{
// 				Status:  false,
// 				Message: "No inspections found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
// 			Status:  false,
// 			Message: "Failed to fetch inspection: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	response := home.InspectionPaginationResponse{
// 		Total:        0,
// 		PerPage:      limit,
// 		CurrentPage:  page,
// 		TotalPages:   0,
// 		InspectionRes: []home.GetInspectionRes{},
// 	}

// 	for cursor.Next(ctx) {
// 		var inspectionData entity.InspectionEntity
// 		if err := cursor.Decode(&inspectionData); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
// 				Status:  false,
// 				Message: "Failed to decode inspection data: " + err.Error(),
// 			})
// 		}

// 		incidents = append(incidents, inspectionData)
// 	}

// 	// Fetch User Details
// 	userDetails := make(map[primitive.ObjectID]entity.VeryUserEntity)
// 	if len(userIds) > 0 {
// 		userDetails, err = dataAccess.FetchUserDetails(userIds)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
// 				Status:  false,
// 				Message: "Failed to fetch user details: " + err.Error(),
// 			})
// 		}
// 	}

// 	// Fetch Store Details
// 	storeDetails := make(map[primitive.ObjectID]entity.VeryNewStoreEntity)
// 	if len(storeIds) > 0 {
// 		storeColl := database.GetCollection("store")
// 		storeCursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
// 				Status:  false,
// 				Message: "Failed to fetch store details: " + err.Error(),
// 			})
// 		}
// 		defer storeCursor.Close(ctx)

// 		for storeCursor.Next(ctx) {
// 			var store entity.VeryNewStoreEntity
// 			if err := storeCursor.Decode(&store); err == nil {
// 				storeDetails[store.Id] = store
// 			}
// 		}
// 	}

// 	for _, incidentData := range incidents {
// 		incidentRes := incident.GetIncidentsRes{
// 			Id:               incidentData.Id,
// 			Inc:              incidentData.IncidentId,
// 			Date:             incidentData.CreatedAt.Format("02-01-2006T15:04:05.347+00:00"),
// 			Type:             incidentData.Type,
// 			ShortDesc:        incidentData.ShortDescription,
// 			LongDesc:         incidentData.LongDescription,
// 			Sim:              incidentData.Sim,
// 			Esn:              incidentData.Esn,
// 			UploadMedia:      incidentData.UploadMedia,
// 			PasteScreenshots: incidentData.PasteScreenshots,
// 			Brand:            incidentData.Brand,
// 			Phone:            incidentData.Number,
// 		}

// 		if user, exists := userDetails[incidentData.UserId]; exists {
// 			var zipCode *string
// 			submittedBy := ""
// 			firstName := ""
// 			lastName := ""
// 			email := ""
// 			image := ""
// 			role := ""

// 			switch user.Role {
// 			case "dealer":
// 				zipCode = user.Dealer.PinNumber
// 				firstName = user.Dealer.FirstName
// 				lastName = user.Dealer.LastName
// 				email = user.Login.Email
// 				image = user.Dealer.Image
// 				role = user.Role
// 				submittedBy = user.Dealer.FirstName + " " + user.Dealer.LastName
// 			case "storeManager":
// 				zipCode = user.StoreManager.PinNumber
// 				firstName = user.StoreManager.FirstName
// 				lastName = user.StoreManager.LastName
// 				email = user.Login.Email
// 				image = user.StoreManager.Image
// 				role = user.Role
// 				submittedBy = user.StoreManager.FirstName + " " + user.StoreManager.LastName
// 			case "districtManager":
// 				firstName = user.DistrictManager.FirstName
// 				lastName = user.DistrictManager.LastName
// 				email = user.Login.Email
// 				image = user.DistrictManager.Image
// 				role = user.Role
// 				zipCode = user.DistrictManager.PinNumber
// 				submittedBy = user.DistrictManager.FirstName + " " + user.DistrictManager.LastName
// 			case "storeAssistantManager":
// 				firstName = user.StoreAssistantManager.FirstName
// 				lastName = user.StoreAssistantManager.LastName
// 				email = user.Login.Email
// 				image = user.StoreAssistantManager.Image
// 				role = user.Role
// 				zipCode = user.StoreAssistantManager.PinNumber
// 				submittedBy = user.StoreAssistantManager.FirstName + " " + user.StoreAssistantManager.LastName
// 			case "storeAssociate":
// 				firstName = user.StoreAssociate.FirstName
// 				lastName = user.StoreAssociate.LastName
// 				email = user.Login.Email
// 				image = user.StoreAssociate.Image
// 				role = user.Role
// 				zipCode = user.StoreAssociate.PinNumber
// 				submittedBy = user.StoreAssociate.FirstName + " " + user.StoreAssociate.LastName
// 			case "operation":
// 				firstName = user.Operation.FirstName
// 				lastName = user.Operation.LastName
// 				email = user.Login.Email
// 				image = user.Operation.Image
// 				role = user.Role
// 				zipCode = user.Operation.PinNumber
// 				submittedBy = user.Operation.FirstName + " " + user.Operation.LastName
// 			default:
// 				return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
// 					Status:  false,
// 					Message: "Invalid Role",
// 				})
// 			}

// 			incidentRes.ZipCode = zipCode
// 			incidentRes.SubmittedBy = submittedBy
// 			incidentRes.User = incident.UserDetails{
// 				Id:        user.Id,
// 				FirstName: firstName,
// 				LastName:  lastName,
// 				Email:     email,
// 				ZipCode:   zipCode,
// 				Image:     image,
// 				Position:  &role,
// 			}
// 		}

// 		if store, exists := storeDetails[incidentData.StoreId]; exists {
// 			incidentRes.StoreId = store.Id
// 			incidentRes.StoreName = &store.BusinessName
// 		}

// 		response.IncidentsRes = append(response.IncidentsRes, incidentRes)
// 	}

// 	totalCount, err := incidentColl.CountDocuments(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
// 			Status:  false,
// 			Message: "Failed to count incidents: " + err.Error(),
// 		})
// 	}

// 	response.Total = int(totalCount)
// 	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

// 	finalResponse := home.GetInspectionPaginationRes{
// 		Status:  true,
// 		Message: "Incidents fetched successfully",
// 		Data:    response,
// 	}
// 	return c.Status(fiber.StatusOK).JSON(finalResponse)
// }
