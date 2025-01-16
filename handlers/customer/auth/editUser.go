package auth

import (
	"errors"
	"fmt"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	middleware "tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update customer
// @Description Update customer
// @Tags customer authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer formData customerAuth.UpdateCustomerReqDto true "Update data of customer"
// @Param newCustomerImage formData file false "customer profile image"
// @Produce json
// @Success 200 {object} customerAuth.UpdateCustomerResDto
// @Router /customerAdmin/profile/update-customer [put]
func UpdateCustomer(c *fiber.Ctx) error {
	var (
		customerColl    = database.GetCollection("user")
		dealerColl      = database.GetCollection("dealer")
		masterAgentColl = database.GetCollection("masterAgent")
		customer        entity.NewUserEntity
		dealer          entity.DealerEntity
		masterAgent     entity.MasterAgentEntity
		data            customerAuth.UpdateCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	var selectedColl *mongo.Collection
	var selectedEntity interface{}
	if middlewareData.Position == "dealer" {
		selectedColl = dealerColl
		selectedEntity = &dealer
	} else if middlewareData.Position == "masterAgent" {
		selectedColl = masterAgentColl
		selectedEntity = &masterAgent
	} else {
		selectedColl = customerColl
		selectedEntity = &customer
	}

	filter := bson.M{"_id": middlewareData.Id}
	result := selectedColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(selectedEntity)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("newCustomerImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldImageUrl
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("customer/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": data.FirstName,
			"lastName":  data.LastName,
			"number":    data.Number,
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	if selectedEntity.(*entity.NewUserEntity).Position != nil {
		if *selectedEntity.(*entity.NewUserEntity).Position != "admin" {
			update["$set"].(bson.M)["pinNumber"] = data.PinNumber
		}
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := selectedColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update customer")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("customer not found")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UpdateCustomerResDto{
		Status:  true,
		Message: "Customer data updated successfully",
	})
}
