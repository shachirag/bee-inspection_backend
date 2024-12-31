package sales

import (
	"strings"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get customers
// @Description get customers
// @Tags customer
// @Accept application/json
// @Produce json
// @Param search query string false "search by name"
// @Success 200 {object} sales.CustomerResDto
// @Router /customer/sales/get-store-customers [get]
func FetchCustomersByStore(c *fiber.Ctx) error {
	customerColl := database.GetCollection("customer")

	search := c.Query("search", "")

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.UserEntity

	userColl := database.GetCollection("user")

	err := userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.CustomerResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CustomerResDto{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	var storeId primitive.ObjectID
	if userData.Store != nil {
		storeId = userData.Store.Id
	}

	customerFilter := bson.M{"storeId": storeId}

	if search != "" {
		words := strings.Fields(search)

		var nameConditions []bson.M
		for _, word := range words {
			nameConditions = append(nameConditions, bson.M{
				"$or": []bson.M{
					{"firstName": bson.M{"$regex": word, "$options": "i"}},
					{"lastName": bson.M{"$regex": word, "$options": "i"}},
				},
			})
		}

		customerFilter["$and"] = nameConditions
	}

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
			Name: customer.FirstName + " " + customer.LastName,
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
