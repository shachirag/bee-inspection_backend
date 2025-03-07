package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Get inspection by ID
// @Description Fetch inspection Details By ID
// @Tags home
// @Description Get inspection by ID
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
// @Param inspectionId query string true "inspectionId"
// @Produce json
// @Success 200 {object} home.InspectionDetailResDto
// @Router /user/home/get-inspection-detail [get]
func InspectionDetail(c *fiber.Ctx) error {

	inspectionId := c.Query("inspectionId", "")
	if inspectionId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(home.InspectionDetailResDto{
			Status:  false,
			Message: "inspectionId is mandatory",
		})
	}

	inspectionObjId, err := primitive.ObjectIDFromHex(inspectionId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(home.InspectionDetailResDto{
			Status:  false,
			Message: "Invalid inspectionId format",
		})
	}
	inspectionColl := database.GetCollection("inspection")

	var inspectionData entity.InspectionEntity
	err = inspectionColl.FindOne(ctx, bson.M{"_id": inspectionObjId}).Decode(&inspectionData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(home.InspectionDetailResDto{
				Status:  false,
				Message: "No inspection found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(home.InspectionDetailResDto{
			Status:  false,
			Message: "Internal server Error",
		})
	}

	severityColor := determineSeverityColor(inspectionData)

	userRes := home.InspectionDetailResDto{
		Status:  true,
		Message: "Successfully fetched inspection data",
		Data: home.GetInspectionDetailResDto{
			Id:             inspectionData.ID,
			HiveIdentifier: inspectionData.HiveKeeperDetails.HiveIdentifier,
			DateTime:       inspectionData.HiveKeeperDetails.DateTime,
			PdfFileUrl:     inspectionData.PdfFile,
			Inspector:      inspectionData.HiveKeeperDetails.BeekeeperInspector,
			Color:          severityColor,
		},
	}

	return c.Status(fiber.StatusOK).JSON(userRes)
}
