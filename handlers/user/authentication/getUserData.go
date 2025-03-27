package usersHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Get User by ID
// @Description Fetch User Details By ID
// @Tags user
// @Description Get User by ID
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} users.LoginUserResDto
// @Router /user/profile/get-user-data [get]
func GetUserByID(c *fiber.Ctx) error {

	middlewareData := middleware.GetMiddlewareData(c)
	userColl := database.GetCollection("user")

	var user entity.UserEntity
	err := userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(users.LoginUserResDto{
				Status:  false,
				Message: "No user found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(users.LoginUserResDto{
			Status:  false,
			Message: "Internal server Error",
		})
	}


	userRes := users.LoginUserResDto{
		Status:  true,
		Message: "Successfully fetched user data",
		User: users.UserResDto{
			Id:       user.Id,
			Email:    user.Email,
			UserName: user.UserName,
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
	}

	return c.Status(fiber.StatusOK).JSON(userRes)
}
