package auth

import (
	"os"
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Login customer
// @Description Login customer
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.LoginCustomerReqDto true "login customer"
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customerAdmin/login [post]
func LoginCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("user")
		data         customerAuth.LoginCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)
	var selectedEntity entity.VeryUserEntity
	filter := bson.M{
		"login.email":      smallEmail,
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}
	err = customerColl.FindOne(ctx, filter).Decode(&selectedEntity)
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials or user not found",
		})
	}

	if selectedEntity.Status.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Admin blocked this user",
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(selectedEntity.Login.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"email": smallEmail,
		"aud":   os.Getenv("MONGODB_APP_SERVICE_ID"),
		"exp":   time.Now().Add(month * 6).Unix(),
		"role":  selectedEntity.Role,
		"sub":   selectedEntity.Id,
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid: " + err.Error(),
		})
	}

	var customerRes customerAuth.CustomerResDto
	switch selectedEntity.Role {
	case "admin":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.Admin.FirstName,
			LastName:      selectedEntity.Admin.LastName,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.Admin.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.Admin.MobileNumber.DialCode,
				Number:   selectedEntity.Admin.MobileNumber.Number,
			},
		}
	case "dealer":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.Dealer.FirstName,
			LastName:      selectedEntity.Dealer.LastName,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.Dealer.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.Dealer.MobileNumber.DialCode,
				Number:   selectedEntity.Dealer.MobileNumber.Number,
			},
			PinNumber: selectedEntity.Dealer.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.Dealer.Address.MainOfficeAddress,
				Address:           selectedEntity.Dealer.Address.Address,
				ZipCode:           selectedEntity.Dealer.Address.ZipCode,
				State:             selectedEntity.Dealer.Address.State,
				City:              selectedEntity.Dealer.Address.City,
			},
		}
	case "masterAgent":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.MasterAgent.FirstName,
			LastName:      selectedEntity.MasterAgent.LastName,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.MasterAgent.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.MasterAgent.MobileNumber.DialCode,
				Number:   selectedEntity.MasterAgent.MobileNumber.Number,
			},
			PinNumber: selectedEntity.MasterAgent.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.MasterAgent.Address.MainOfficeAddress,
				Address:           selectedEntity.MasterAgent.Address.Address,
				ZipCode:           selectedEntity.MasterAgent.Address.ZipCode,
				State:             selectedEntity.MasterAgent.Address.State,
				City:              selectedEntity.MasterAgent.Address.City,
			},
		}
	case "districtManager":
		customerRes = customerAuth.CustomerResDto{}
	case "storeManager":
		customerRes = customerAuth.CustomerResDto{}
	case "storeAssistantManager":
		customerRes = customerAuth.CustomerResDto{}
	case "storeAssociate":
		customerRes = customerAuth.CustomerResDto{}
	case "operation":
		customerRes = customerAuth.CustomerResDto{}
	default:
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invaild Role",
		})
	}

	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "Successfully logged in.",
		Customer: customerRes,
		Token:    _token,
	})
}

// func mapPermissions(entityPermissions *[]entity.Permissions) *[]customerAuth.Permissions {
// 	if entityPermissions == nil {
// 		return nil
// 	}

// 	var customerPermissions []customerAuth.Permissions
// 	for _, perm := range *entityPermissions {
// 		customerPermissions = append(customerPermissions, customerAuth.Permissions{
// 			IncidentReport: perm.IncidentReport,
// 			Sales:          perm.Sales,
// 			Calculator: customerAuth.CalculatorPermissions{
// 				Calculator: perm.Calculator.Calculator,
// 				Sheets:     mapSheetsData(perm.Calculator.Sheets),
// 			},
// 			Other: customerAuth.Other{
// 				Store:                 perm.Other.Store,
// 				MasterAgent:           perm.Other.MasterAgent,
// 				Dealer:                perm.Other.Dealer,
// 				District:              perm.Other.District,
// 				DistrictManager:       perm.Other.DistrictManager,
// 				StoreManager:          perm.Other.StoreManager,
// 				StoreAssociateManager: perm.Other.StoreAssociateManager,
// 				StoreAssociate:        perm.Other.StoreAssociate,
// 				Operations:            perm.Other.Operations,
// 			},
// 		})
// 	}
// 	return &customerPermissions
// }
