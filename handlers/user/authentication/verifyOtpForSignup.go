package usersHandlers

import (
	"bee_inspection/database"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"
	"os"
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
// @Tags user
// @Accept application/json
// @Param user body  users.AddUserReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} users.LoginUserResDto
// @Router /user/verify-otp-for-signup [post]
func VerifyOtpForSignup(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    users.AddUserReqDto
		otpData entity.OtpEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.LoginUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	err = otpColl.FindOne(ctx, bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(users.LoginUserResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	filter := bson.M{
		"email":     primitive.Regex{Pattern: data.Email, Options: "i"},
		"isDeleted": false,
	}

	exists, err := database.GetCollection("user").CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(users.LoginUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	userId := primitive.NewObjectID()
	customer := entity.UserEntity{
		Id:        userId,
		UserName:  data.UserName,
		Email:     data.Email,
		IsDeleted: false,
		Subscription: entity.Subscription{
			IsSubscribed: false,
		},
		Password:  string(hashedPassword),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = database.GetCollection("user").InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"sub":   userId,
		"email": customer.Email,
		"role":  "user",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(users.LoginUserResDto{
		Status:  true,
		Message: "OTP verified successfully and user data inserted",
		Token:   _token,
		User: users.UserResDto{
			Id:       userId,
			UserName: data.UserName,
			Email:    data.Email,
			Image:    customer.Image,
		},
	})
}
