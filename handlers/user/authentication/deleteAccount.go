package usersHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/entity"

	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary DeleteAccount
// @Description DeleteAccount
// @Tags user
// @Accept multipart/form-data
//
// @Param Authorization header	string true	"Authentication header"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/profile/delete-account [delete]
func DeleteAccount(c *fiber.Ctx) error {

	var (
		userColl = database.GetCollection("user")
	)

	middlewareData := middleware.GetMiddlewareData(c)
	filter := bson.M{"_id": middlewareData.Id}

	var userEntity entity.UserEntity
	err := userColl.FindOne(ctx, filter).Decode(&userEntity)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "failed to get user" + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
			"updatedAt": time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {
		updateRes, err := userColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, err
		}

		if updateRes.MatchedCount == 0 {
			return nil, err
		}

		defaultValueFilter := bson.M{
			"userId": middlewareData.Id,
		}

		defaultValueUpdate := bson.M{
			"$set": bson.M{
				"isDeleted": true,
			},
		}

		_, err = database.GetCollection("defaultValue").UpdateMany(sessCtx, defaultValueFilter, defaultValueUpdate)
		if err != nil {
			return nil, err
		}

		inspectionFilter := bson.M{
			"userId": middlewareData.Id,
		}

		inspectionUpdate := bson.M{
			"$set": bson.M{
				"isDeleted": true,
			},
		}

		_, err = database.GetCollection("inspection").UpdateMany(sessCtx, inspectionFilter, inspectionUpdate)
		if err != nil {
			return nil, err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	response := users.UserPasswordResDto{
		Status:  true,
		Message: "account deleted successfully",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
