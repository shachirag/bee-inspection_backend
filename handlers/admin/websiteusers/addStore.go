package websiteUsersHandlers

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary add store
// @Description add store
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.AddStoreReqDto true "add store"
// @Produce json
// @Success 200 {object} customerAuth.AddStoreResDto
// @Router /admin/websiteUsers/add-store [post]
func AddStore(c *fiber.Ctx) error {

	var (
		storeColl = database.GetCollection("store")
		data      customerAuth.AddStoreReqDto
		store     entity.StoreEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"storeName": bson.M{
			"$regex":   data.TspId,
			"$options": "i",
		},
	}

	count, err := storeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.AddStoreResDto{
			Status:  false,
			Message: "Failed to query existing store: " + err.Error(),
		})
	}

	if count > 0 {
		return c.Status(fiber.StatusConflict).JSON(customerAuth.AddStoreResDto{
			Status:  false,
			Message: "This Store already exists",
		})
	}

	id := primitive.NewObjectID()
	store = entity.StoreEntity{
		Id:           id,
		TspId:        data.TspId,
		BusinessName: data.BusinessName,
		DbaName:      data.DbaName,
		MasterAgent:  data.MasterAgent,
		Address: entity.Address{
			Address: data.Address.Address,
			City:    data.Address.City,
			State:   data.Address.State,
			ZipCode: data.Address.ZipCode,
		},
		LandLine:  data.LandLine,
		WhatsApp:  data.WhatsApp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = storeColl.InsertOne(ctx, store)
	if err != nil {
		return c.Status(500).JSON(customerAuth.AddStoreResDto{
			Status:  false,
			Message: "Failed to insert store data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.AddStoreResDto{
		Status:  true,
		Message: "Store added successfully",
	})
}
