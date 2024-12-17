package sales

import (
	"fmt"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Edit SalesChirag godoc
// @Summary Edit or add sales data for Chirag
// @Description Edit or add sales data including updating existing sales and adding new ones. Also handles customer creation if needed.
// @Tags Sales
// @Accept json
// @Produce json
// @Param saleId query string true "Sale ID" // The ID of the sale to update
// @Param body body sales.EditSalesChiragReqDto true "Sales Data" // Request body with sales information to edit or add
// @Success 200 {object} sales.AddSalesResDto "Sales updated or added successfully"
// @Failure 400 {object} sales.AddSalesResDto "Invalid request or missing parameters"
// @Failure 404 {object} sales.AddSalesResDto "User or Customer not found"
// @Failure 500 {object} sales.AddSalesResDto "Internal Server Error"
// @Router /sales/edit [put]
func EditSalesChirag(c *fiber.Ctx) error {
	var (
		salesColl = database.GetCollection("sale")
		data      sales.EditSalesChiragReqDto
	)

	middlewareData := middleware.GetMiddlewareData(c)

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

	var userData entity.UserEntity
	userColl := database.GetCollection("user")
	err = userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	var storeId primitive.ObjectID
	var storeName string
	if userData.Store != nil {
		storeId = userData.Store.Id
		storeName = userData.Store.StoreName
	}

	displayedDate, err := time.Parse("02-01-2006", data.DisplayDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Invalid display date format: " + err.Error(),
		})
	}

	var customerId primitive.ObjectID
	if data.OldCustomerId != nil {
		customerId = *data.OldCustomerId
	} else if data.NewCustomer != nil {
		id := primitive.NewObjectID()
		var existingCustomer entity.CustomerEntity
		err := database.GetCollection("customer").FindOne(ctx, bson.M{
			"email":   data.NewCustomer.Email,
			"storeId": storeId,
		}).Decode(&existingCustomer)

		if err == nil {
			return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Customer with this email already exists in this store.",
			})
		}
		if err != mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to check customer existence: " + err.Error(),
			})
		}
		newCustomer := entity.CustomerEntity{
			Id:        id,
			Name:      data.NewCustomer.Name,
			Email:     data.NewCustomer.Email,
			Address:   data.NewCustomer.Address,
			CreatedAt: time.Now().UTC(),
			UserId:    middlewareData.Id,
			StoreId:   storeId,
			UpdatedAt: time.Now().UTC(),
		}

		_, err = database.GetCollection("customer").InsertOne(ctx, newCustomer)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to create new customer: " + err.Error(),
			})
		}
		customerId = id
		// fmt.Println(customerId)
	}

	var newSales []interface{}
	var updateOperations []mongo.WriteModel

	for _, sale := range data.Sales {
		if sale.Id == nil {
			newSales = append(newSales, entity.SalesEntity{
				Id:            primitive.NewObjectID(),
				Line:          sale.Line,
				SaleId:        saleId,
				DisplayedDate: displayedDate,
				VpOrderNumber: sale.VpOrderNumber,
				User: entity.User{
					Id:        middlewareData.Id,
					FirstName: userData.FirstName,
					LastName:  userData.LastName,
					Store: &entity.Store{
						Id:        storeId,
						StoreName: storeName,
					},
					TspId: userData.TspId,
				},
				CustomerId: customerId,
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
				Imei:      sale.Imei,
				Sim:       sale.Sim,
				Career:    entity.Career{Id: sale.Career.Id, Name: sale.Career.Name},
				Port:      entity.Port{Id: sale.Port.Id, Name: sale.Port.Name},
				IdVerify:  sale.IdVerify,
				Autopay:   sale.Autopay,
				Today:     sale.Today,
				Monthly:   sale.Monthly,
				Pins:      sale.Pins,
				Notes:     sale.Notes,
				Type:      sale.Type,
				IsDeleted: false,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			})
		} else {
			objectId := *sale.Id
			updateOperations = append(updateOperations, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"_id": objectId}).
				SetUpdate(bson.M{
					"$set": bson.M{
						"line":                sale.Line,
						"saleId":              saleId,
						"displayedDate":       displayedDate,
						"vpOrderNumber":       sale.VpOrderNumber,
						"customerId":          customerId,
						"plan":                sale.Plan,
						"number":              sale.Number,
						"modelSku.id":         sale.ModelSku.Id,
						"modelSku.commonName": sale.ModelSku.Name,
						"imei":                sale.Imei,
						"sim":                 sale.Sim,
						"carrier":             sale.Career,
						"port":                sale.Port,
						"idVerify":            sale.IdVerify,
						"autopay":             sale.Autopay,
						"today":               sale.Today,
						"monthly":             sale.Monthly,
						"pins":                sale.Pins,
						"notes":               sale.Notes,
						"type":                sale.Type,
						"updatedAt":           time.Now().UTC(),
					},
				}),
			)
		}
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		if len(data.RemoveSale) > 0 {
			var bulkOperations []mongo.WriteModel

			for _, saleID := range data.RemoveSale {
				filter := bson.M{"_id": saleID}
				update := bson.M{"$set": bson.M{"isDeleted": true}}

				bulkOperations = append(bulkOperations, mongo.NewUpdateOneModel().
					SetFilter(filter).
					SetUpdate(update))
			}

			_, err := salesColl.BulkWrite(sessCtx, bulkOperations)
			if err != nil {
				return nil, fmt.Errorf("failed to mark sales as deleted: %w", err)
			}
		}

		if len(updateOperations) > 0 {
			_, err = salesColl.BulkWrite(sessCtx, updateOperations)
			if err != nil {
				return nil, err
			}
		}

		if len(newSales) > 0 {
			_, err = salesColl.InsertMany(sessCtx, newSales)
			if err != nil {
				return nil, err
			}
		}

		var customer entity.CustomerEntity
		err = database.GetCollection("customer").FindOne(sessCtx, bson.M{"_id": customerId}).Decode(&customer)
		if err != nil {
			return nil, err
		}

		uniqueSaleIds := make(map[primitive.ObjectID]struct{})

		for _, existingId := range customer.SaleIds {
			uniqueSaleIds[existingId] = struct{}{}
		}

		for _, sale := range data.Sales {
			if sale.Id != nil {
				uniqueSaleIds[*sale.Id] = struct{}{}
			} else {
				if len(newSales) > 0 {
					newSaleIndex := len(uniqueSaleIds) - len(customer.SaleIds)
					if newSaleIndex >= 0 && newSaleIndex < len(newSales) {
						newSale := newSales[newSaleIndex].(entity.SalesEntity)
						uniqueSaleIds[newSale.Id] = struct{}{}
					}
				}
			}
		}

		saleIds := make([]primitive.ObjectID, 0, len(uniqueSaleIds))
		for id := range uniqueSaleIds {
			saleIds = append(saleIds, id)
		}

		customerColl := database.GetCollection("customer")
		_, err = customerColl.UpdateOne(sessCtx, bson.M{"_id": customerId}, bson.M{"$set": bson.M{"saleIds": saleIds}})
		if err != nil {
			return nil, err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(sales.AddSalesResDto{
		Status:  true,
		Message: "Sales updated or added successfully",
	})
}
