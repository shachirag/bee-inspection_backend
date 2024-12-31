package sales

import (
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get modelSkus
// @Description get modelSkus
// @Tags customer
// @Accept application/json
// @Param search query string false "search by name and sku number"
// @Produce json
// @Success 200 {object} sales.ModelSkusResDto
// @Router /customer/sales/get-modelSkus [get]
func FetchModelSkus(c *fiber.Ctx) error {
	salesEntryColl := database.GetCollection("salesEntry")
	search := c.Query("search", "")

	currentTime := time.Now().UTC()
	currentDate := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.UTC)

	modelSkuFilter := bson.M{
		"type":                "Model/SKU",
		"isDeleted":           false,
		"modelSku.startDate":  bson.M{"$lte": currentDate},
		"modelSku.endDate":    bson.M{"$gte": currentDate},
		"modelSku.commonName": bson.M{"$regex": search, "$options": "i"},
	}

	// if search != "" {
	// 	modelSkuFilter["$or"] = []bson.M{
	// 		{"modelSku.name": bson.M{"$regex": search, "$options": "i"}},
	// 		{"modelSku.commonName": bson.M{"$regex": search, "$options": "i"}},
	// 		{"modelSku.sku": bson.M{"$regex": search, "$options": "i"}},
	// 	}
	// }

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	cursor, err := salesEntryColl.Find(ctx, modelSkuFilter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.ModelSkusResDto{
			Status:  false,
			Message: "Failed to fetch modelSku data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var modelSkus []entity.SalesEntryEntity
	if err := cursor.All(ctx, &modelSkus); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.ModelSkusResDto{
			Status:  false,
			Message: "Error retrieving modelSku data: " + err.Error(),
		})
	}

	var allPomodelSkus []sales.ModelSkusRes
	for _, modelSku := range modelSkus {
		if modelSku.ModelSku != nil {
			allPomodelSkus = append(allPomodelSkus, sales.ModelSkusRes{
				Id:   modelSku.Id,
				Name: modelSku.ModelSku.CommonName,
			})
		}
	}

	if len(allPomodelSkus) == 0 {
		return c.Status(fiber.StatusOK).JSON(sales.ModelSkusResDto{
			Status:  true,
			Message: "No modelSkus found",
			Data:    []sales.ModelSkusRes{},
		})
	}

	response := sales.ModelSkusResDto{
		Status:  true,
		Message: "modelSkus fetched successfully",
		Data:    allPomodelSkus,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
