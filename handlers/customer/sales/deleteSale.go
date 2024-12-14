package sales

import (
	"errors"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
// @Router /customer/sales/delete-sale [post]
func DeleteSale(c *fiber.Ctx) error {

	var (
		saleColl = database.GetCollection("sale")
		saleId   = c.Query("saleId", "")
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

	salesIds := []primitive.ObjectID{}
	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := saleColl.UpdateMany(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete sale")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("sale not found")
		}

		cursor, err := saleColl.Find(sessCtx, filter)
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		var sales []entity.SalesEntity
		if err := cursor.All(ctx, &sales); err != nil {
			return nil, err
		}

		for _, sale := range sales {
			salesIds = append(salesIds, sale.Id)
		}

		customerFilter := bson.M{"saleIds": bson.M{"$in": salesIds}}
		customerUpdate := bson.M{
			"$pull": bson.M{
				"saleIds": bson.M{"$in": salesIds},
			},
		}

		_, err = database.GetCollection("customer").UpdateMany(sessCtx, customerFilter, customerUpdate)
		if err != nil {
			return nil, errors.New("failed to update customer collection")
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
