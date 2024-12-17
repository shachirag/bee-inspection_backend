package sales

import (
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/aidarkhanov/nanoid"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary add sales
// @Description add sales
// @Tags customer
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body sales.AddSalesReqDto true "add ales entry"
// @Produce json
// @Success 200 {object} sales.AddSalesResDto
// @Router /customer/sales/add-sales [post]
func AddSales(c *fiber.Ctx) error {

	var (
		salesColl   = database.GetCollection("sale")
		data        sales.AddSalesReqDto
		newSalesIds []primitive.ObjectID
		// customerId  primitive.ObjectID
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	customerId := primitive.NewObjectID()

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
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "invalid date format: " + err.Error(),
		})
	}

	saleId, err := nanoid.Generate(nanoid.DefaultAlphabet, 8)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "failed to generate saleId: " + err.Error(),
		})
	}
	var salesDocs []interface{}
	for _, sale := range data.Sales {
		newSaleId := primitive.NewObjectID()
		newSalesIds = append(newSalesIds, newSaleId)
		assignedCustomerId := customerId
		if data.OldCustomerId != nil {
			assignedCustomerId = *data.OldCustomerId
		}

		salesDocs = append(salesDocs, entity.SalesEntity{
			Id:            newSaleId,
			Line:          sale.Line,
			SaleId:        saleId,
			DisplayedDate: displayedDate,
			VpOrderNumber: sale.VpOrderNumber,
			CustomerId:    assignedCustomerId,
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
			Notes:     sale.Notes,
			Type:      sale.Type,
			IsDeleted: false,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		})
	}

	userStoreId := primitive.ObjectID{}
	if userData.Store != nil {
		userStoreId = userData.Store.Id
	}

	if data.Type == "oldCustomer" {
		if data.OldCustomerId != nil {
			_, err = database.GetCollection("customer").UpdateOne(ctx,
				bson.M{"_id": *data.OldCustomerId},
				bson.M{"$addToSet": bson.M{"saleIds": bson.M{"$each": newSalesIds}}},
			)
			if err != nil {
				return c.Status(500).JSON(sales.AddSalesResDto{
					Status:  false,
					Message: "Failed to update customer salesIds: " + err.Error(),
				})
			}
		}
	} else if data.Type == "newCustomer" {
		if data.NewCustomer != nil {
			var existingCustomer entity.CustomerEntity
			err := database.GetCollection("customer").FindOne(ctx, bson.M{
				"email":   data.NewCustomer.Email,
				"storeId": userStoreId,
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
				Id:        customerId,
				Name:      data.NewCustomer.Name,
				Email:     data.NewCustomer.Email,
				Address:   data.NewCustomer.Address,
				SaleIds:   newSalesIds,
				UserId:    middlewareData.Id,
				StoreId:   userStoreId,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			}
			_, err = database.GetCollection("customer").InsertOne(ctx, newCustomer)
			if err != nil {
				return c.Status(500).JSON(sales.AddSalesResDto{
					Status:  false,
					Message: "Failed to create new customer: " + err.Error(),
				})
			}
		}
	}

	_, err = salesColl.InsertMany(ctx, salesDocs)
	if err != nil {
		return c.Status(500).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to insert sales data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(sales.AddSalesResDto{
		Status:  true,
		Message: "Added successfully",
	})
}
