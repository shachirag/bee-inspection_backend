package sales

import (
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get customers
// @Description get customers
// @Tags customer
// @Accept application/json
// @Produce json
// @Success 200 {object} sales.CustomerResDto
// @Router /customer/sales/get-store-customers [get]
func FetchCustomersBySale(c *fiber.Ctx) error {
	customerColl := database.GetCollection("customer")

	middlewareData := middleware.GetMiddlewareData(c)

	customerFilter := bson.M{"userId": middlewareData.Id}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	cursor, err := customerColl.Find(ctx, customerFilter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CustomerResDto{
			Status:  false,
			Message: "Failed to fetch career data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var customers []entity.CustomerEntity
	if err := cursor.All(ctx, &customers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CustomerResDto{
			Status:  false,
			Message: "Error retrieving customer data: " + err.Error(),
		})
	}

	var allCustomers []sales.CustomerRes
	for _, customer := range customers {
		allCustomers = append(allCustomers, sales.CustomerRes{
			Id:   customer.Id,
			Name: customer.Name,
		})
	}

	if len(allCustomers) == 0 {
		return c.Status(fiber.StatusOK).JSON(sales.CustomerResDto{
			Status:  true,
			Message: "No customer found",
			Data:    []sales.CustomerRes{},
		})
	}

	response := sales.CustomerResDto{
		Status:  true,
		Message: "customers fetched successfully",
		Data:    allCustomers,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
