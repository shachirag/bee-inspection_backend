package sales

import (
	"context"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary get careers
// @Description get careers
// @Tags customer
// @Accept application/json
// @Param search query string false "search by name"
// @Produce json
// @Success 200 {object} sales.CareersResDto
// @Router /customer/sales/get-carriers [get]
func FetchCareers(c *fiber.Ctx) error {
	salesEntryColl := database.GetCollection("salesEntry")

	search := c.Query("search", "")

	careerFilter := bson.M{"type": "Carrier", "isDeleted": false}

	if search != "" {
		careerFilter["carrier.planDropDown"] = bson.M{"$regex": search, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"serialNumber": 1})
	cursor, err := salesEntryColl.Find(ctx, careerFilter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CareersResDto{
			Status:  false,
			Message: "Failed to fetch career data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var careers []entity.SalesEntryEntity
	if err := cursor.All(ctx, &careers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CareersResDto{
			Status:  false,
			Message: "Error retrieving career data: " + err.Error(),
		})
	}

	var allCareers []sales.CareersRes
	for _, career := range careers {
		if career.Career != nil {
			allCareers = append(allCareers, sales.CareersRes{
				Id:   career.Id,
				Name: career.Career.PlanDropDown,
			})
		}
	}

	if len(allCareers) == 0 {
		return c.Status(fiber.StatusOK).JSON(sales.CareersResDto{
			Status:  true,
			Message: "No career found",
			Data:    []sales.CareersRes{},
		})
	}

	response := sales.CareersResDto{
		Status:  true,
		Message: "careers fetched successfully",
		Data:    allCareers,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
