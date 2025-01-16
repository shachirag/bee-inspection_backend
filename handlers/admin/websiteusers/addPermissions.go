package websiteUsersHandlers

import (
	"encoding/json"
	"fmt"
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"
	"tbvAssistant/entity"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary add permissions
// @Description add permissions
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string false "user id"
// @Param newCustomerImage formData file false "customer profile image"
// @Param customer formData websiteUsers.AddPermissionReqDto true "add permissions"
// @Produce json
// @Success 200 {object} websiteUsers.AddPermissionResDto
// @Router /admin/websiteUsers/add-permissions [post]
func AddPermission(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("user")
		data         websiteUsers.AddPermissionReqDto
	)

	userId := c.Query("userId", "")
	if userId == "" {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "userId is mandatory",
		})
	}

	var user entity.NewUserEntity
	err := database.GetCollection("user").FindOne(ctx, bson.M{"_id": userId}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddPermissionResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	formFile, err := c.FormFile("newCustomerImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldImageUrl
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("customer/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	var sheets = []websiteUsers.SheetsReqDto{}
	err = json.Unmarshal([]byte(data.Sheets), &sheets)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Error reading sheets: " + err.Error(),
		})
	}

	sheetEntities := ConvertSheetsForPermissions(&sheets)

	filter := bson.M{"_id": userId}

	update := bson.M{
		"$set": bson.M{
			"permissions.incidentExport":        data.IncidentExport,
			"permissions.calculator.calculator": data.Calculator,
			"firstName":                         data.FirstName,
			"lastName":                          data.LastName,
			"number":                            data.Number,
			"image":                             imageURL,
		},
	}

	if len(sheets) > 0 {
		update["$set"].(bson.M)["permissions.calculator.sheets"] = sheetEntities
	} else {
		update["$unset"] = bson.M{"permissions.calculator.sheets": ""}
	}

	var store entity.StoreEntity
	if data.StoreId != nil {
		storeColl := database.GetCollection("store")
		err = storeColl.FindOne(ctx, bson.M{"_id": data.StoreId}).Decode(&store)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddUserResDto{
					Status:  false,
					Message: "store not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddUserResDto{
				Status:  false,
				Message: "Failed to fetch store from MongoDB: " + err.Error(),
			})
		}
	}

	if *user.Position != "admin" && user.Position != nil {
		update["$set"].(bson.M)["position"] = data.Position
		update["$set"].(bson.M)["positionShortName"] = data.PositionShortName
		update["$set"].(bson.M)["store.id"] = store.Id
		update["$set"].(bson.M)["store.storeName"] = store.StoreName
		update["$set"].(bson.M)["zipCode"] = data.ZipCode
		update["$set"].(bson.M)["tspId"] = data.TspId
		update["$set"].(bson.M)["salesPermissions"] = data.SalesPermissions
	}

	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Failed to update permissions data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "customer not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(websiteUsers.AddPermissionResDto{
		Status:  true,
		Message: "Permissions added successfully",
	})
}
