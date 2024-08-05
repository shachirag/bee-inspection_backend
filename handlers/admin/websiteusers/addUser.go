package websiteUsersHandlers

import (
	"math/rand"
	"strings"
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// @Summary add new user
// @Description add new user
// @Tags admin
// @Accept application/json
// @Param admin body websiteUsers.AddPermissionReqDto true "insert data into database"
// @Produce json
// @Success 200 {object} websiteUsers.AddPermissionResDto
// @Router /admin/websiteUsers/add-user  [post]
func AddUser(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("user")
		data         websiteUsers.AddPermissionReqDto
		customer     entity.CustomerEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	password := make([]byte, 8)

	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	filter := bson.M{
		"email": smallEmail,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	id := primitive.NewObjectID().Hex()
	customer = entity.CustomerEntity{
		Id:               id,
		FirstName:        data.FirstName,
		LastName:         data.LastName,
		Email:            smallEmail,
		Number:           data.Number,
		Role:             data.Role,
		Position:         data.Position,
		PostionShortName: data.PositionShortName,
		StoreName:        data.StoreName,
		ZipCode:          data.ZipCode,
		TspId:            data.TspId,
		Password:         string(hashedPassword),
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	err = utils.SendResendEmail(smallEmail, data.FirstName+" "+data.LastName, string(hashedPassword))
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(websiteUsers.AddPermissionResDto{
		Status:  true,
		Message: "User Inserted",
	})
}
