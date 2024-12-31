package sales

import (
	"strconv"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get modelSkus
// @Description get modelSkus
// @Tags customer
// @Accept application/json
// @Param search query string false "search by name"
// @Produce json
// @Success 200 {object} sales.PlansResDto
// @Router /customer/sales/get-plans [get]
func FetchPlans(c *fiber.Ctx) error {
	salesEntryColl := database.GetCollection("salesEntry")

	search := c.Query("search", "")

	currentTime := time.Now().UTC()
	currentDate := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.UTC)

	planFilter := bson.M{
		"type":           "Plan",
		"isDeleted":      false,
		"plan.startDate": bson.M{"$lte": currentDate},
		"plan.endDate":   bson.M{"$gte": currentDate},
	}

	if search != "" {
		searchFloat, err := strconv.ParseFloat(search, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(sales.PlansResDto{
				Status:  false,
				Message: "Invalid search value: " + err.Error(),
			})
		}
		planFilter["plan.value"] = searchFloat
	}

	sortOptions := options.Find().SetSort(bson.M{"serialNumber": 1})
	cursor, err := salesEntryColl.Find(ctx, planFilter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.PlansResDto{
			Status:  false,
			Message: "Failed to fetch plan data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var plans []entity.SalesEntryEntity
	if err := cursor.All(ctx, &plans); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.PlansResDto{
			Status:  false,
			Message: "Error retrieving plan data: " + err.Error(),
		})
	}

	var allPlans []sales.PlansRes
	for _, plan := range plans {
		if plan.Plan != nil {
			allPlans = append(allPlans, sales.PlansRes{
				Id:    plan.Id,
				Name:  plan.Plan.Name,
				Value: plan.Plan.Value,
			})
		}
	}

	if len(allPlans) == 0 {
		return c.Status(fiber.StatusOK).JSON(sales.PlansResDto{
			Status:  true,
			Message: "No plan found",
			Data:    []sales.PlansRes{},
		})
	}

	response := sales.PlansResDto{
		Status:  true,
		Message: "plans fetched successfully",
		Data:    allPlans,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
