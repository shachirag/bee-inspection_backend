package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch inspections
// @Description Fetch inspections
// @Tags user
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} home.GetInspectionPaginationRes
// @Router /user/home/get-inspections [get]
func FetchAdminInspectionWithPagination(c *fiber.Ctx) error {
	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"isDeleted": false,
		"userId":    middlewareData.Id,
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := database.GetCollection("inspection").Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(home.GetInspectionPaginationRes{
				Status:  false,
				Message: "No inspections found",
				Data:    []home.GetInspectionRes{},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
			Status:  false,
			Message: "Failed to fetch inspections: " + err.Error(),
			Data:    []home.GetInspectionRes{},
		})
	}
	defer cursor.Close(ctx)

	var inspections []entity.InspectionEntity
	for cursor.Next(ctx) {
		var inspection entity.InspectionEntity
		if err := cursor.Decode(&inspection); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
				Status:  false,
				Message: "Failed to decode inspection: " + err.Error(),
				Data:    []home.GetInspectionRes{},
			})
		}
		inspections = append(inspections, inspection)
	}

	var inspectionResponses []home.GetInspectionRes
	for i, inspection := range inspections {
		photos := []string{}
		if len(inspection.HiveKeeperDetails.Photos) > 0 {
			photos = append(photos, inspection.HiveKeeperDetails.Photos[0])
		}
		if len(inspection.GeneralHiveHealth.Photos) > 0 {
			photos = append(photos, inspection.GeneralHiveHealth.Photos[0])
		}
		if len(inspection.DiseaseAssessment.Photos) > 0 {
			photos = append(photos, inspection.DiseaseAssessment.Photos[0])
		}
		if len(inspection.Additional.Photos) > 0 {
			photos = append(photos, inspection.Additional.Photos[0])
		}
		if len(inspection.Harvest.Photos) > 0 {
			photos = append(photos, inspection.Harvest.Photos[0])
		}
		if len(inspection.HiveMaintenance.Photos) > 0 {
			photos = append(photos, inspection.HiveMaintenance.Photos[0])
		}

		inspectionResponses = append(inspectionResponses, home.GetInspectionRes{
			Id:                 inspection.ID,
			HiveIdentifier:     inspection.HiveKeeperDetails.HiveIdentifier,
			BeekeeperInspector: inspection.HiveKeeperDetails.BeekeeperInspector,
			DateTime:           inspection.HiveKeeperDetails.DateTime,
			Color:              determineSeverityColor(inspection),
			Report:             int64(i + 1),
			Images:             photos,
		})
	}

	return c.Status(fiber.StatusOK).JSON(home.GetInspectionPaginationRes{
		Status:  true,
		Message: "inspections fetched successfully",
		Data:    inspectionResponses,
	})
}

func determineSeverityColor(inspection entity.InspectionEntity) string {
	colors := []string{
		inspection.DiseaseAssessment.AmericanFoulBrood.Color,
		inspection.DiseaseAssessment.EuropeanFoulBrood.Color,
		inspection.DiseaseAssessment.ChalkBrood.Color,
		inspection.DiseaseAssessment.SacBrood.Color,
		inspection.DiseaseAssessment.SmallHiveBeetleLarvae.Color,
		inspection.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Color,
		inspection.DiseaseAssessment.WaxMoth.Color,
		inspection.DiseaseAssessment.SwarmCells.Color,
		inspection.DiseaseAssessment.Ants.Color,
		inspection.DiseaseAssessment.UnusualSmell.Color,
		inspection.DiseaseAssessment.Mould.Color,
	}

	if inspection.DiseaseAssessment.VarroaMiteDetected != nil {
		colors = append(colors, inspection.DiseaseAssessment.VarroaMiteDetected.Color)
	}

	colorCount := map[string]int{
		"Green":  0,
		"Yellow": 0,
		"Red":    0,
	}

	for _, color := range colors {
		colorCount[color]++
	}

	greenCount := colorCount["Green"]
	yellowCount := colorCount["Yellow"]
	redCount := colorCount["Red"]

	// If all are the same color, return that color
	if redCount > 0 && yellowCount == 0 && greenCount == 0 {
		return "Red"
	} else if yellowCount > 0 && redCount == 0 && greenCount == 0 {
		return "Yellow"
	} else if greenCount > 0 && redCount == 0 && yellowCount == 0 {
		return "Green"
	}

	// If all three colors are present, return Red
	if redCount > 0 && yellowCount > 0 && greenCount > 0 {
		return "Red"
	}

	// If mix of Green & Red, return Red
	if redCount > 0 && greenCount > 0 && yellowCount == 0 {
		return "Red"
	}

	// If mix of Green & Yellow, return Yellow
	if yellowCount > 0 && greenCount > 0 && redCount == 0 {
		return "Yellow"
	}

	// If Yellow or Red is present, return Red
	if yellowCount > 0 || redCount > 0 {
		return "Red"
	}

	return "Green"
}
