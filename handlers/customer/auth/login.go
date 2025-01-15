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
	"go.mongodb.org/mongo-driver/mongo"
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
		customerColl    = database.GetCollection("user")
		dealerColl      = database.GetCollection("dealer")
		masterAgentColl = database.GetCollection("masterAgent")
		data            customerAuth.LoginCustomerReqDto
		customer        entity.NewUserEntity
		dealer          entity.DealerEntity
		masterAgent     entity.MasterAgentEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	var selectedEntity interface{}

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err == nil {
		selectedEntity = &customer
	} else if err == mongo.ErrNoDocuments {
		err = dealerColl.FindOne(ctx, filter).Decode(&dealer)
		if err == nil {
			selectedEntity = &dealer
		} else if err == mongo.ErrNoDocuments {
			err = masterAgentColl.FindOne(ctx, filter).Decode(&masterAgent)
			if err == nil {
				selectedEntity = &masterAgent
			}
		}
	}

	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials or user not found",
		})
	}

	var passwordValid bool
	switch entity := selectedEntity.(type) {
	case *entity.NewUserEntity:
		passwordValid = bcrypt.CompareHashAndPassword([]byte(entity.Password), []byte(strings.TrimSpace(data.Password))) == nil
	case *entity.DealerEntity:
		passwordValid = bcrypt.CompareHashAndPassword([]byte(entity.Password), []byte(strings.TrimSpace(data.Password))) == nil
	case *entity.MasterAgentEntity:
		passwordValid = bcrypt.CompareHashAndPassword([]byte(entity.Password), []byte(strings.TrimSpace(data.Password))) == nil
	}

	if !passwordValid {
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
	}

	switch entity := selectedEntity.(type) {
	case *entity.NewUserEntity:
		claims["role"] = entity.Position
		claims["position"] = entity.Position
		claims["sub"] = entity.Id
	case *entity.DealerEntity:
		claims["role"] = "dealer"
		claims["position"] = "dealer"
		claims["sub"] = entity.Id
	case *entity.MasterAgentEntity:
		claims["role"] = "masterAgent"
		claims["position"] = "masterAgent"
		claims["sub"] = entity.Id
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid: " + err.Error(),
		})
	}

	var customerRes *customerAuth.CustomerResDto
	switch entity := selectedEntity.(type) {
	case *entity.NewUserEntity:
		customerRes = &customerAuth.CustomerResDto{
			Id:                entity.Id,
			FirstName:         entity.FirstName,
			LastName:          entity.LastName,
			Email:             entity.Email,
			Image:             entity.Image,
			Number:            entity.Number,
			Role:              entity.Role,
			Position:          entity.Position,
			PositionShortName: entity.PositionShortName,
		}
		if entity.Role != "admin" {
			customerRes.PinNumber = entity.PinNumber
			customerRes.StoreAddress = &customerAuth.StoreAddress{
				ZipCode:           entity.BusinessAddress.ZipCode,
				MainOfficeAddress: entity.BusinessAddress.MainOfficeAddress,
				State:             entity.BusinessAddress.State,
				City:              entity.BusinessAddress.City,
				Address:           entity.BusinessAddress.Address,
			}
			customerRes.Permissions.Calculator.Calculator = entity.Permissions.Calculator.Calculator
			customerRes.Permissions.IncidentExport = entity.Permissions.IncidentExport
			customerRes.Permissions.Calculator.Sheets = mapSheetsData(entity.Permissions.Calculator.Sheets)
			customerRes.SalesPermissions = entity.SalesPermissions
		}

	case *entity.DealerEntity:
		position := "dealer"
		customerRes = &customerAuth.CustomerResDto{
			Id:                entity.Id,
			FirstName:         entity.FirstName,
			LastName:          entity.LastName,
			Email:             entity.Email,
			Image:             entity.Image,
			Number:            entity.Number,
			Role:              position,
			Position:          &position,
			PositionShortName: entity.PositionShortName,
		}

		if position != "admin" {

			customerRes.PinNumber = entity.PinNumber
			customerRes.StoreAddress = &customerAuth.StoreAddress{
				ZipCode:           entity.Address.ZipCode,
				MainOfficeAddress: entity.Address.MainOfficeAddress,
				State:             entity.Address.State,
				City:              entity.Address.City,
				Address:           entity.Address.Address,
			}
			customerRes.Permissions.Calculator.Calculator = entity.Permissions.Calculator.Calculator
			customerRes.Permissions.IncidentExport = entity.Permissions.IncidentExport
			customerRes.Permissions.Calculator.Sheets = mapSheetsData(entity.Permissions.Calculator.Sheets)
			customerRes.SalesPermissions = entity.SalesPermissions
		}

	case *entity.MasterAgentEntity:
		position := "masterAgent"
		customerRes = &customerAuth.CustomerResDto{
			Id:                entity.Id,
			FirstName:         entity.FirstName,
			LastName:          entity.LastName,
			Email:             entity.Email,
			Image:             entity.Image,
			Number:            entity.Number,
			Role:              "masterAgent",
			Position:          &position,
			PositionShortName: entity.PositionShortName,
		}
	}

	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "Successfully logged in.",
		Customer: customerRes,
		Token:    _token,
	})
}
