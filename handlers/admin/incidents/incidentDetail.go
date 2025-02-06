package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch incident detail
// @Description Fetch incident detail
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param incidentId query string true "incidentId"
// @Produce json
// @Success 200 {object} incident.GetIncidentsDetails
// @Router /admin/incidents/get-incident-detail [get]
func FetchIncidentById(c *fiber.Ctx) error {

	incidentId := c.Query("incidentId", "")
	if incidentId == "" {
		return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "incidentId is mandatory",
		})
	}

	incidentObjId, err := primitive.ObjectIDFromHex(incidentId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "failed to covert object Id",
		})
	}

	var incidentData entity.IncidentEntity

	incidentColl := database.GetCollection("incident")

	err = incidentColl.FindOne(ctx, bson.M{"_id": incidentObjId}).Decode(&incidentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsDetails{
				Status:  false,
				Message: "incident not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "Failed to fetch incident from MongoDB: " + err.Error(),
		})
	}

	var storeData entity.VeryNewStoreEntity
	storeColl := database.GetCollection("store")
	err = storeColl.FindOne(ctx, bson.M{"_id": incidentData.StoreId}).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsDetails{
				Status:  false,
				Message: "store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "Failed to fetch store from MongoDB: " + err.Error(),
		})
	}

	var user entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": incidentData.UserId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	var zipCode *string
	firstName := ""
	lastName := ""
	email := ""
	image := ""
	number := ""
	switch user.Role {
	case "dealer":
		zipCode = user.Dealer.PinNumber
		firstName = user.Dealer.FirstName
		lastName = user.Dealer.LastName
		email = user.Login.Email
		image = user.Dealer.Image
		number = user.Dealer.MobileNumber.Number
	case "storeManager":
		zipCode = user.StoreManager.PinNumber
		firstName = user.StoreManager.FirstName
		lastName = user.StoreManager.LastName
		email = user.Login.Email
		image = user.StoreManager.Image
		number = user.StoreManager.MobileNumber.Number
	case "districtManager":
		firstName = user.DistrictManager.FirstName
		lastName = user.DistrictManager.LastName
		email = user.Login.Email
		image = user.DistrictManager.Image
		number = user.DistrictManager.MobileNumber.Number
		zipCode = user.DistrictManager.PinNumber
	case "storeAssistantManager":
		firstName = user.StoreAssistantManager.FirstName
		lastName = user.StoreAssistantManager.LastName
		email = user.Login.Email
		image = user.StoreAssistantManager.Image
		number = user.StoreAssistantManager.MobileNumber.Number
		zipCode = user.StoreAssistantManager.PinNumber
	case "storeAssociate":
		firstName = user.StoreAssociate.FirstName
		lastName = user.StoreAssociate.LastName
		email = user.Login.Email
		number = user.StoreAssociate.MobileNumber.Number
		image = user.StoreAssociate.Image
		zipCode = user.StoreAssociate.PinNumber
	case "operation":
		firstName = user.Operation.FirstName
		lastName = user.Operation.LastName
		email = user.Login.Email
		number = user.Operation.MobileNumber.Number
		image = user.Operation.Image
		zipCode = user.Operation.PinNumber
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.GetIncidentsDetails{
		Status:  true,
		Message: "Incident data retrieved successfully",
		Data: incident.IncidentsDetailResponse{
			UserInfo: incident.UserInfo{
				Id:                user.Id,
				FirstName:         firstName,
				LastName:          lastName,
				Email:             email,
				Image:             image,
				Number:            number,
				Position:          user.Role,
				PositionShortName: user.RoleShortName,
				ZipCode:           zipCode,
			},
			IncidentInfo: incident.IncidentInfo{
				Id:   incidentData.Id,
				Inc:  incidentData.IncidentId,
				Date: incidentData.CreatedAt.Format("02-01-2006T15:04:05.347+00:00"),
				Type: incidentData.Type,
				Store: &incident.Store{
					Id:        storeData.Id,
					StoreName: storeData.BusinessName,
				},
				ShortDesc:        incidentData.ShortDescription,
				LongDesc:         incidentData.LongDescription,
				Sim:              incidentData.Sim,
				Esn:              incidentData.Esn,
				UploadMedia:      incidentData.UploadMedia,
				PasteScreenshots: incidentData.PasteScreenshots,
				Brand:            incidentData.Brand,
				Phone:            incidentData.Number,
				ZipCode:          zipCode,
				SubmittedBy:      firstName + " " + lastName,
			},
		},
	})
}
