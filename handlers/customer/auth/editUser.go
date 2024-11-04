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
		customerColl = database.GetCollection("user")
		customer     entity.CustomerEntity
		data         customerAuth.UpdateCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{"_id": middlewareData.Id}
	result := customerColl.FindOne(ctx, filter)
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

	err = result.Decode(&customer)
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

	if customer.Role != "admin" {
		update["$set"].(bson.M)["position"] = data.Position
		update["$set"].(bson.M)["positionShortName"] = data.PositionShortName
		update["$set"].(bson.M)["storeName"] = data.StoreName
		update["$set"].(bson.M)["zipCode"] = data.ZipCode
		update["$set"].(bson.M)["tspId"] = data.TspId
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

		updateRes, err := customerColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update customer")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("customer not found")
		}

		if data.StoreName != nil || data.TspId != nil {
			salesFilter := bson.M{
				"user.id": middlewareData.Id,
			}

			salesUpdate := bson.M{
				"$set": bson.M{},
			}

			if data.StoreName != nil {
				salesUpdate["$set"].(bson.M)["user.storeName"] = data.StoreName
			}
			if data.TspId != nil {
				salesUpdate["$set"].(bson.M)["user.tspId"] = data.TspId
			}

			_, err = database.GetCollection("sale").UpdateOne(sessCtx, salesFilter, salesUpdate)
			if err != nil {
				return nil, errors.New("failed to update sale")
			}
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

	customerRes := &customerAuth.CustomerResDto{
		Id:        customer.Id,
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     customer.Email,
		Image:     imageURL,
		Number:    data.Number,
		Role:      customer.Role,
	}

	if customer.Role != "admin" {
		customerRes.Position = data.Position
		customerRes.PositionShortName = data.PositionShortName
		customerRes.StoreName = data.StoreName
		customerRes.ZipCode = data.ZipCode
		customerRes.TspId = data.TspId
		customerRes.Permissions.Calculator.Calculator = customer.Permissions.Calculator.Calculator
		customerRes.Permissions.IncidentExport = customer.Permissions.IncidentExport
		customerRes.Permissions.Calculator.Sheets = mapSheetsData(customer.Permissions.Calculator.Sheets)
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UpdateCustomerResDto{
		Status:   true,
		Message:  "Customer data updated successfully",
		Customer: customerRes,
	})
}
