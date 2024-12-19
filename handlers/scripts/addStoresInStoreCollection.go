package scripts

// import (
// 	"fmt"
// 	"time"

// 	"tbvAssistant/database"
// 	customerAuth "tbvAssistant/dto/customer/auth"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func AddStoresInStoreCollection(c *fiber.Ctx) error {
// 	storeNames := []string{}

// 	storeColl := database.GetCollection("store")

// 	storeMap := make(map[string]bool)
// 	var uniqueStores []string
// 	for _, store := range storeNames {
// 		if !storeMap[store] {
// 			storeMap[store] = true
// 			uniqueStores = append(uniqueStores, store)
// 		}
// 	}

// 	var storesToInsert []interface{}
// 	for _, storeName := range uniqueStores {
// 		store := entity.StoreEntity{
// 			Id:        primitive.NewObjectID(),
// 			StoreName: storeName,
// 			CreatedAt: time.Now().UTC(),
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 		storesToInsert = append(storesToInsert, store)
// 	}

// 	if len(storesToInsert) > 0 {
// 		_, err := storeColl.InsertMany(ctx, storesToInsert)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 				Status:  false,
// 				Message: "Failed to add stores: " + err.Error(),
// 			})
// 		}
// 	}

// 	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 		Status:  true,
// 		Message: fmt.Sprintf("Successfully added %d unique stores.", len(uniqueStores)),
// 	})
// }
