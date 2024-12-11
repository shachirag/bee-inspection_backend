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

	var user entity.UserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": incidentData.UserId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	var storeId primitive.ObjectID
	var storeName string
	if user.Store != nil {
		storeId = user.Store.Id
		storeName = user.Store.StoreName
	}

	return c.Status(fiber.StatusOK).JSON(incident.GetIncidentsDetails{
		Status:  true,
		Message: "Incident data retrieved successfully",
		Data: incident.IncidentsDetailResponse{
			UserInfo: incident.UserInfo{
				Id:                user.Id,
				FirstName:         user.FirstName,
				LastName:          user.LastName,
				Email:             user.Email,
				Image:             user.Image,
				Number:            user.Number,
				Role:              user.Role,
				Position:          user.Position,
				PositionShortName: user.PostionShortName,
				ZipCode:           user.ZipCode,
				Store: &incident.Store{
					Id:        storeId,
					StoreName: storeName,
				},
				TspId: user.TspId,
			},
			IncidentInfo: incident.IncidentInfo{
				Id:   incidentData.Id,
				Inc:  incidentData.IncidentId,
				Date: incidentData.CreatedAt.Format("02-01-2006T15:04:05.347+00:00"),
				Type: incidentData.Type,
				Store: &incident.Store{
					Id:        storeId,
					StoreName: storeName,
				},
				ShortDesc:        incidentData.ShortDescription,
				LongDesc:         incidentData.LongDescription,
				Sim:              incidentData.Sim,
				Esn:              incidentData.Esn,
				UploadMedia:      incidentData.UploadMedia,
				PasteScreenshots: incidentData.PasteScreenshots,
				Brand:            incidentData.Brand,
				Phone:            incidentData.Number,
				ZipCode:          user.ZipCode,
				SubmittedBy:      user.FirstName + " " + user.LastName,
			},
		},
	})
}
