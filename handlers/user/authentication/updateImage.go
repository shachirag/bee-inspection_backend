package usersHandlers

// import (
// 	"bee_inspection/database"
// 	"bee_inspection/dto/middleware"
// 	users "bee_inspection/dto/user/auth"
// 	"bee_inspection/utils"
// 	"fmt"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary Update Image
// // @Description Update Image
// // @Tags user
// // @Accept multipart/form-data
// //
// //	@Param Authorization header	string true	"Authentication header"
// //
// // @Param user body users.UpdateUserImageReqDto true "Update data of admin"
// // @Param image formData file false "admin profile image"
// // @Produce json
// // @Success 200 {object} users.UserPasswordResDto
// // @Router /user/profile/update-user-image [put]
// func UpdateImage(c *fiber.Ctx) error {
// 	var (
// 		userColl = database.GetCollection("user")
// 		data     users.UpdateUserImageReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(users.UserPasswordResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	middlewareData := middleware.GetMiddlewareData(c)

// 	filter := bson.M{"_id": middlewareData.Id}
// 	result := userColl.FindOne(ctx, filter)
// 	if result.Err() != nil {
// 		if result.Err() == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(users.UserPasswordResDto{
// 				Status:  false,
// 				Message: "user not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
// 			Status:  false,
// 			Message: "Internal server error " + err.Error(),
// 		})
// 	}

// 	formFile, err := c.FormFile("image")
// 	var imageURL string
// 	if err != nil {
// 		imageURL = data.OldImage
// 	} else {
// 		file, err := formFile.Open()
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
// 				Status:  false,
// 				Message: "Failed to open image file: " + err.Error(),
// 			})
// 		}
// 		defer file.Close()

// 		id := primitive.NewObjectID()
// 		fileName := fmt.Sprintf("user/%v-profilepic.jpg", id.Hex())

// 		imageURL, err = utils.UploadToS3(fileName, file)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
// 				Status:  false,
// 				Message: "Failed to upload image to S3: " + err.Error(),
// 			})
// 		}
// 	}

// 	update := bson.M{
// 		"$set": bson.M{
// 			"image":     imageURL,
// 			"updatedAt": time.Now().UTC(),
// 		},
// 	}

// 	updateRes, err := userColl.UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(users.UserPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to update user data in MongoDB: " + err.Error(),
// 		})
// 	}

// 	if updateRes.MatchedCount == 0 {
// 		return c.Status(fiber.StatusNotFound).JSON(users.UserPasswordResDto{
// 			Status:  false,
// 			Message: "user not found",
// 		})
// 	}

// 	response := users.UserPasswordResDto{
// 		Status:  true,
// 		Message: "Successfully updated image",
// 	}

// 	return c.Status(fiber.StatusOK).JSON(response)
// }
