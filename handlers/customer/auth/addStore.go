package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary add store
// @Description add store
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.AddStoreReqDto true "add store"
// @Produce json
// @Success 200 {object} customerAuth.AddStoreResDto
// @Router /add-store [post]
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

	id := primitive.NewObjectID()
	store = entity.StoreEntity{
		Id:        id,
		StoreName: data.StoreName,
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
