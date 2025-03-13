package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"
	"math"
	"strconv"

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
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Produce json
// @Success 200 {object} home.GetInspectionPaginationRes
// @Router /user/home/get-inspections [get]
func FetchAdminInspectionWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"isDeleted": false,
		"userId":    middlewareData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := database.GetCollection("inspection").Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(home.GetInspectionPaginationRes{
				Status:  false,
				Message: "No inspections found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
			Status:  false,
			Message: "Failed to fetch inspections: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := home.InspectionPaginationResponse{
		Total:         0,
		PerPage:       limit,
		CurrentPage:   page,
		TotalPages:    0,
		InspectionRes: []home.GetInspectionRes{},
	}

	var inspections []entity.InspectionEntity
	for cursor.Next(ctx) {
		var inspectionData entity.InspectionEntity
		if err := cursor.Decode(&inspectionData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
				Status:  false,
				Message: "Failed to decode inspection data: " + err.Error(),
			})
		}
		inspections = append(inspections, inspectionData)
	}

	for i, inspectionData := range inspections {
		photos := []string{}

		if len(inspectionData.HiveKeeperDetails.Photos) > 0 {
			photos = append(photos, inspectionData.HiveKeeperDetails.Photos[0])
		}
		if len(inspectionData.GeneralHiveHealth.Photos) > 0 {
			photos = append(photos, inspectionData.GeneralHiveHealth.Photos[0])
		}
		if len(inspectionData.DiseaseAssessment.Photos) > 0 {
			photos = append(photos, inspectionData.DiseaseAssessment.Photos[0])
		}
		if len(inspectionData.Additional.Photos) > 0 {
			photos = append(photos, inspectionData.Additional.Photos[0])
		}
		if len(inspectionData.Harvest.Photos) > 0 {
			photos = append(photos, inspectionData.Harvest.Photos[0])
		}
		if len(inspectionData.HiveMaintenance.Photos) > 0 {
			photos = append(photos, inspectionData.HiveMaintenance.Photos[0])
		}

		severityColor := determineSeverityColor(inspectionData)

		inspectionRes := home.GetInspectionRes{
			Id:                 inspectionData.ID,
			HiveIdentifier:     inspectionData.HiveKeeperDetails.HiveIdentifier,
			BeekeeperInspector: inspectionData.HiveKeeperDetails.BeekeeperInspector,
			DateTime:           inspectionData.HiveKeeperDetails.DateTime,
			Color:              severityColor,
			Report:             int64(i + 1),
			Images:             photos,
		}

		response.InspectionRes = append(response.InspectionRes, inspectionRes)
	}

	totalCount, err := database.GetCollection("inspection").CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
			Status:  false,
			Message: "Failed to count inspections: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := home.GetInspectionPaginationRes{
		Status:  true,
		Message: "inspections fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func determineSeverityColor(inspection entity.InspectionEntity) string {
	severityOrder := map[string]int{
		"green":  1,
		"orange": 2,
		"red":    3,
	}

	colorCount := map[string]int{
		"green":  0,
		"orange": 0,
		"red":    0,
	}

	colors := []string{
		inspection.DiseaseAssessment.AmericanFoulBrood.Color,
		inspection.DiseaseAssessment.EuropeanFoulBrood.Color,
		inspection.DiseaseAssessment.VarroaMiteDetectionTestConducted.Color,
		inspection.DiseaseAssessment.VarroaMiteDetected.Color,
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

	for _, color := range colors {
		if color == "yellow" {
			color = "orange"
		}
		if _, exists := severityOrder[color]; exists {
			colorCount[color]++
		}
	}

	redCount := colorCount["red"]
	orangeCount := colorCount["orange"]
	greenCount := colorCount["green"]

	if redCount > orangeCount && redCount > greenCount {
		return "red"
	} else if orangeCount > redCount && orangeCount > greenCount {
		return "orange"
	} else if greenCount > redCount && greenCount > orangeCount {
		return "green"
	} else if redCount == greenCount && redCount > 0 {
		return "red"
	} else if greenCount == orangeCount && greenCount > 0 {
		return "orange"
	} else if redCount == orangeCount && redCount == greenCount && redCount > 0 {
		return "red"
	}

	return "green"
}
