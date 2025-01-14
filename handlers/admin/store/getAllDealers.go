package storeHandlers

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch dealers
// @Description Fetch dealers
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} store.GetDealersRes
// @Router /admin/salesEntry/get-unused-dealers [get]
func FetchDealers(c *fiber.Ctx) error {
	dealerColl := database.GetCollection("dealer")

	cursor, err := dealerColl.Find(ctx, bson.M{
		"isDeleted": false,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var dealers []entity.DealerEntity
	if err = cursor.All(ctx, &dealers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to decode dealers: " + err.Error(),
		})
	}

	var dealersData []store.DealersRes
	for _, dealer := range dealers {
		dealersData = append(dealersData, store.DealersRes{
			Id:   dealer.Id,
			Name: dealer.FirstName + " " + dealer.LastName,
		})
	}

	return c.Status(fiber.StatusOK).JSON(store.GetDealersRes{
		Status:     true,
		Message:    "dealers fetched successfully",
		DealersRes: dealersData,
	})
}
