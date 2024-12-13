package sales

import (
	"context"
	"fmt"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func EditSales(c *fiber.Ctx) error {
	var (
		salesColl = database.GetCollection("sale")
		data      sales.EditSalesReqDto
	)

	saleId := c.Query("saleId")
	if saleId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Missing saleId in query parameters",
		})
	}

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Invalid request body: " + err.Error(),
		})
	}

	displayedDate, err := time.Parse("02-01-2006", data.DisplayDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Invalid display date format: " + err.Error(),
		})
	}

	objectIds := []primitive.ObjectID{}
	for _, idStr := range data.RemoveSale {
		id, err := primitive.ObjectIDFromHex(idStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Invalid ObjectID in RemoveSale field: " + err.Error(),
			})
		}
		objectIds = append(objectIds, id)
	}

	if len(data.RemoveSale) > 0 {
		fmt.Println("line 48 updating")

		filter := bson.M{"_id": bson.M{"$in": objectIds}, "saleId": saleId}
		update := bson.M{
			"$set": bson.M{
				"isDeleted": true,
				"updatedAt": time.Now().UTC(),
			},
		}
		fmt.Println("line 57 updated successfully")

		_, err := salesColl.UpdateMany(c.Context(), filter, update)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to update sales for removal: " + err.Error(),
			})
		}
	}

	filter := bson.M{"saleId": saleId, "_id": bson.M{"$nin": objectIds}}
	cursor, err := salesColl.Find(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to find sales data: " + err.Error(),
		})
	}

	var existingSales []entity.SalesEntity
	if err := cursor.All(c.Context(), &existingSales); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to parse existing sales data: " + err.Error(),
		})
	}

	saleData := []entity.SalesEntity{}

	fmt.Println(data.Sales, "====")

	for _, sale := range data.Sales {
		var objectId primitive.ObjectID
		if sale.Id == nil {
			objectId = primitive.NewObjectID()
		} else {
			objectId = *sale.Id
		}
		fmt.Println(objectId)

		saleData = append(saleData, entity.SalesEntity{
			Id:            objectId,
			Line:          sale.Line,
			SaleId:        saleId,
			DisplayedDate: displayedDate,
			VpOrderNumber: sale.VpOrderNumber,
			CustomerId:    existingSales[0].CustomerId,
			User:          existingSales[0].User,
			Plan: entity.Plan{
				Id:    sale.Plan.Id,
				Name:  sale.Plan.Name,
				Value: sale.Plan.Value,
			},
			Number: sale.Number,
			ModelSku: entity.ModelSku{
				Id:         sale.ModelSku.Id,
				CommonName: sale.ModelSku.Name,
			},
			Imei: sale.Imei,
			Sim:  sale.Sim,
			Career: entity.Career{
				Id:   sale.Career.Id,
				Name: sale.Career.Name,
			},
			Port: entity.Port{
				Id:   sale.Port.Id,
				Name: sale.Port.Name,
			},
			IdVerify:  sale.IdVerify,
			Autopay:   sale.Autopay,
			Today:     sale.Today,
			Monthly:   sale.Monthly,
			Pins:      sale.Pins,
			Type:      sale.Type,
			Notes:     sale.Notes,
			IsDeleted: false,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		})

	}

	fmt.Println(saleData)

	models := []mongo.WriteModel{}
	for _, sale := range saleData {
		filter := bson.M{"_id": sale.Id}
		update := bson.M{
			"$set": sale,
		}
		models = append(models, mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(update).SetUpsert(true))
	}

	if len(models) > 0 {
		_, err = salesColl.BulkWrite(context.Background(), models)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to update or insert sales: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(sales.AddSalesResDto{
		Status:  true,
		Message: "Sales updated or added successfully",
	})
}
