package usersHandlers

import (
	"bee_inspection/database"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"
	"context"
	"os"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Login Customer
// @Description Login Customer
// @Tags user
// @Accept application/json
// @Param user body users.LoginUserReqDto true "login user"
// @Produce json
// @Success 200 {object} users.LoginUserResDto
// @Router /user/login [post]
func LoginUser(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		data     users.LoginUserReqDto
		user     entity.UserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.LoginUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"email":     primitive.Regex{Pattern: data.Email, Options: "i"},
		"isDeleted": false,
	}

	err = userColl.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(users.LoginUserResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"sub":   user.Id,
		"email": user.Email,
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
		Message: "Successfully logged in.",
		User: users.UserResDto{
			Id:       user.Id,
			UserName: user.UserName,
			Email:    user.Email,
			Image:    user.Image,
			Subscription: users.Subscription{
				IsSubscribed:             user.Subscription.IsSubscribed,
				Price:                    user.Subscription.Price,
				PriceInPurchasedCurrency: user.Subscription.PriceInPurchasedCurrency,
				ExpiryAt:                 user.Subscription.ExpiryAt,
				PurchasedAt:              user.Subscription.PurchasedAt,
				Status:                   user.Subscription.Status,
				Currency:                 user.Subscription.Currency,
			},
		},
		Token: _token,
	})
}
