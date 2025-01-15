package auth

import (
	"os"
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Verify OTP for signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SignupVerifyOtpResDto
// @Router /customer/verify-otp-for-signup [post]
func VerifyOtpForSignup(c *fiber.Ctx) error {

	var (
		otpColl      = database.GetCollection("otp")
		customerColl = database.GetCollection("user")
		data         customerAuth.SignupVerifyOtpReqDto
		otpData      entity.OtpEntity
		customer     entity.NewUserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	smallEmail := strings.ToLower(data.Email)

	otpFilter := bson.M{"email": smallEmail}

	err = otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	filter := bson.M{
		"email":     strings.ToLower(data.Email),
		"isDeleted": false,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	var store entity.StoreEntity
	storeColl := database.GetCollection("store")
	err = storeColl.FindOne(ctx, bson.M{"tspId": data.MainTspId, "isDeleted": false}).Decode(&store)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "No store found with",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to fetch store from MongoDB: " + err.Error(),
		})
	}

	salesPermissions := []string{"View", "Add/Edit"}
	id := primitive.NewObjectID().Hex()
	customer = entity.NewUserEntity{
		Id:                id,
		FirstName:         data.FirstName,
		LastName:          data.LastName,
		Email:             smallEmail,
		Number:            data.Number,
		Role:              data.Role,
		Position:          data.Postion,
		PositionShortName: data.PositionShortName,
		BusinessAddress:   convertAddAddress((*customerAuth.StoreAddress)(data.BusinessAddress)),
		NotesToAdmin:      data.NotesToAdmin,
		PinNumber:         data.PinNumber,
		Password:          string(hashedPassword),
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
		SalesPermissions:  salesPermissions,
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"email":    smallEmail,
		"role":     data.Role,
		"position": data.Postion,
		"sub":      id,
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

	return c.Status(200).JSON(customerAuth.SignupVerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully and user data inserted",
		Token:   _token,
		Customer: customerAuth.CustomerResDto{
			Id:                customer.Id,
			FirstName:         data.FirstName,
			LastName:          data.LastName,
			Email:             data.Email,
			Image:             customer.Image,
			Number:            data.Number,
			Role:              data.Role,
			Position:          data.Postion,
			StoreAddress:      convertAddAddressRes((*customerAuth.StoreAddress)(data.BusinessAddress)),
			PositionShortName: data.PositionShortName,
			// NotesToAdmin:      data.NotesToAdmin,
		},
	})
}

func convertAddAddressRes(input *customerAuth.StoreAddress) *customerAuth.StoreAddress {
	if input == nil {
		return nil
	}

	keyEventsEntity := customerAuth.StoreAddress{
		MainOfficeAddress: input.Address,
		Address:           input.Address,
		ZipCode:           input.ZipCode,
		City:              input.City,
		State:             input.State,
	}

	return &keyEventsEntity
}

func convertAddAddress(input *customerAuth.StoreAddress) *entity.Address {
	if input == nil {
		return nil
	}

	keyEventsEntity := entity.Address{
		MainOfficeAddress: input.Address,
		Address:           input.Address,
		ZipCode:           input.ZipCode,
		City:              input.City,
		State:             input.State,
	}

	return &keyEventsEntity
}
