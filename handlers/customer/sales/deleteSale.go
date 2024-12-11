package sales

import (
	"errors"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Delete sale
// @Description Delete sale
// @Tags customer
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param saleId query string true "saleId"
// @Produce json
// @Success 200 {object} sales.DeleteSaleResDto
// @Router /customer/sales/delete-sale [delete]
func DeleteSale(c *fiber.Ctx) error {

	var (
		saleColl = database.GetCollection("sale")

		saleId = c.Query("saleId", "")
	)

	filter := bson.M{"saleId": saleId}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := saleColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete sale")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("sale not found")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(sales.DeleteSaleResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
