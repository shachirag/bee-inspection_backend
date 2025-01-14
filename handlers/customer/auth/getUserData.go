package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	middleware "tbvAssistant/dto/middleware"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch customer By ID
// @Description Fetch customer By ID
// @Tags customer authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customerAdmin/profile/get-customer-data [get]
func FetchCustomerById(c *fiber.Ctx) error {

	var customer entity.UserEntity

	data := middleware.GetMiddlewareData(c)

	customerColl := database.GetCollection("user")

	err := customerColl.FindOne(ctx, bson.M{"_id": data.Id}).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	customerRes := &customerAuth.CustomerResDto{
		Id:        customer.Id,
		FirstName: customer.FirstName,
		LastName:  customer.LastName,
		Email:     customer.Email,
		Image:     customer.Image,
		Number:    customer.Number,
		Role:      customer.Role,
	}

	if customer.Role != "admin" {
		customerRes.Position = customer.Position
		customerRes.PositionShortName = customer.PostionShortName
		// customerRes.StoreId = &customer.Store.Id
		// customerRes.StoreName = &customer.Store.StoreName
		// customerRes.ZipCode = customer.ZipCode
		// customerRes.TspId = customer.TspId
		customerRes.Permissions.Calculator.Calculator = customer.Permissions.Calculator.Calculator
		customerRes.Permissions.IncidentExport = customer.Permissions.IncidentExport
		customerRes.Permissions.Calculator.Sheets = mapSheetsData(customer.Permissions.Calculator.Sheets)
		customerRes.SalesPermissions = customer.SalesPermissions
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "customer data retrieved successfully",
		Customer: customerRes,
	})
}

func mapSheetsData(entitySheets *[]entity.SheetsData) *[]customerAuth.SheetsData {
	if entitySheets == nil {
		return nil
	}
	var websiteSheets []customerAuth.SheetsData
	for _, sheet := range *entitySheets {
		websiteSheets = append(websiteSheets, customerAuth.SheetsData{
			SheetNumber: sheet.SheetNumber,
			SheetId:     sheet.SheetId,
		})
	}
	return &websiteSheets
}
