package auth

// import (
// 	"tbvAssistant/database"
// 	customerAuth "tbvAssistant/dto/customer/auth"
// 	middleware "tbvAssistant/dto/middleware"

// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary Fetch customer By ID
// // @Description Fetch customer By ID
// // @Tags customer authorization
// // @Accept application/json
// //
// // @Param Authorization header	string true	"Authentication header"
// //
// // @Produce json
// // @Success 200 {object} customerAuth.LoginCustomerResDto
// // @Router /customerAdmin/profile/get-customer-data [get]
// func FetchCustomerById(c *fiber.Ctx) error {

// 	var customer interface{}
// 	data := middleware.GetMiddlewareData(c)

// 	var customerColl *mongo.Collection
// 	switch data.Position {
// 	case "dealer":
// 		customerColl = database.GetCollection("dealer")
// 		customer = &entity.DealerEntity{}
// 	case "masterAgent":
// 		customerColl = database.GetCollection("masterAgent")
// 		customer = &entity.MasterAgentEntity{}
// 	default:
// 		customerColl = database.GetCollection("user")
// 		customer = &entity.NewUserEntity{}
// 	}

// 	err := customerColl.FindOne(ctx, bson.M{"_id": data.Id}).Decode(customer)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(customerAuth.LoginCustomerResDto{
// 				Status:  false,
// 				Message: "customer not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
// 			Status:  false,
// 			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
// 		})
// 	}

// 	var customerRes customerAuth.CustomerResDto

// 	switch v := customer.(type) {
// 	case *entity.DealerEntity:
// 		customerRes = mapDealerToResponse(v)
// 	case *entity.MasterAgentEntity:
// 		customerRes = mapMasterAgentToResponse(v)
// 	case *entity.NewUserEntity:
// 		customerRes = mapUserToResponse(v)
// 	}

// 	return c.Status(fiber.StatusOK).JSON(customerAuth.LoginCustomerResDto{
// 		Status:   true,
// 		Message:  "customer data retrieved successfully",
// 		Customer: &customerRes,
// 	})
// }

// func mapDealerToResponse(dealer *entity.DealerEntity) customerAuth.CustomerResDto {

// 	position := "dealer"
// 	customerRes := customerAuth.CustomerResDto{
// 		Id:                dealer.Id,
// 		FirstName:         dealer.FirstName,
// 		LastName:          dealer.LastName,
// 		Email:             dealer.Email,
// 		Image:             dealer.Image,
// 		Number:            dealer.Number,
// 		Position:          &position,
// 		PositionShortName: dealer.PositionShortName,
// 	}

// 	if position != "admin" {
// 		customerRes.PinNumber = dealer.PinNumber
// 		customerRes.StoreAddress = &customerAuth.StoreAddress{
// 			ZipCode:           dealer.Address.ZipCode,
// 			MainOfficeAddress: dealer.Address.MainOfficeAddress,
// 			State:             dealer.Address.State,
// 			City:              dealer.Address.City,
// 			Address:           dealer.Address.Address,
// 		}
// 		customerRes.Permissions = mapPermissions(dealer.Permissions)
// 	}

// 	return customerRes
// }

// func mapMasterAgentToResponse(masterAgent *entity.MasterAgentEntity) customerAuth.CustomerResDto {

// 	position := "masterAgent"
// 	customerRes := customerAuth.CustomerResDto{
// 		Id:                masterAgent.Id,
// 		FirstName:         masterAgent.FirstName,
// 		LastName:          masterAgent.LastName,
// 		Email:             masterAgent.Email,
// 		Image:             masterAgent.Image,
// 		Number:            masterAgent.Number,
// 		Position:          &position,
// 		PositionShortName: masterAgent.PositionShortName,
// 	}
// 	customerRes.Permissions = mapPermissions(masterAgent.Permissions)

// 	return customerRes

// }

// func mapUserToResponse(user *entity.NewUserEntity) customerAuth.CustomerResDto {
// 	customerRes := customerAuth.CustomerResDto{
// 		Id:                user.Id,
// 		FirstName:         user.FirstName,
// 		LastName:          user.LastName,
// 		Email:             user.Email,
// 		Image:             user.Image,
// 		Number:            user.Number,
// 		Position:          user.Position,
// 		PositionShortName: user.PositionShortName,
// 	}

// 	if user.Position != nil && *user.Position != "admin" {
// 		customerRes.PinNumber = user.PinNumber
// 		customerRes.StoreAddress = &customerAuth.StoreAddress{
// 			ZipCode:           user.BusinessAddress.ZipCode,
// 			MainOfficeAddress: user.BusinessAddress.MainOfficeAddress,
// 			State:             user.BusinessAddress.State,
// 			City:              user.BusinessAddress.City,
// 			Address:           user.BusinessAddress.Address,
// 		}
// 		customerRes.Permissions = mapPermissions(user.Permissions)
// 	}

// 	return customerRes
// }

// func mapSheetsData(entitySheets *[]entity.SheetsData) *[]customerAuth.SheetsData {
// 	if entitySheets == nil {
// 		return nil
// 	}
// 	var websiteSheets []customerAuth.SheetsData
// 	for _, sheet := range *entitySheets {
// 		websiteSheets = append(websiteSheets, customerAuth.SheetsData{
// 			SheetNumber: sheet.SheetNumber,
// 			SheetId:     sheet.SheetId,
// 		})
// 	}
// 	return &websiteSheets
// }
