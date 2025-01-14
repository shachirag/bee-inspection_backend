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
		customerColl = database.GetCollection("user")
		data         customerAuth.LoginCustomerReqDto
		customer     entity.UserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"email":    smallEmail,
		"role":     customer.Role,
		"position": customer.Position,
		"sub":      customer.Id,
		"aud":      os.Getenv("MONGODB_APP_SERVICE_ID"),
		"exp":      time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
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
		// storeId := primitive.ObjectID{}
		// var storeName string
		// if customer.Store != nil {
		// 	storeId = customer.Store.Id
		// 	storeName = customer.Store.StoreName
		// }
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

	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "Successfully logged in.",
		Customer: customerRes,
		Token:    _token,
	})
}
