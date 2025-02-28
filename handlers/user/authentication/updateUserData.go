package usersHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	users "bee_inspection/dto/user/auth"
	"bee_inspection/utils"
	"fmt"

	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update Customer
// @Description Update Customer
// @Tags user
// @Accept multipart/form-data
//
// @Param Authorization header	string true	"Authentication header"
// @Param image formData file false "admin profile image"
// @Param customer body users.EditUserReqDto true "Update data of customer"
// @Produce json
// @Success 200 {object} users.UserPasswordResDto
// @Router /user/profile/update-user-data [put]
func UpdateUserData(c *fiber.Ctx) error {

	var (
		userColl = database.GetCollection("user")
		data     users.EditUserReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)
	filter := bson.M{"_id": middlewareData.Id}

	formFile, err := c.FormFile("image")
	var imageURL string
	if err != nil {
		imageURL = data.OldImage
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("user/%v-profilepic.jpg", id.Hex())

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"userName":  data.UserName,
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := userColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "failed to update user",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
			Status:  false,
			Message: "no user found",
		})
	}

	response := users.UserPasswordResDto{
		Status:  true,
		Message: "Successfully updated user data",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
