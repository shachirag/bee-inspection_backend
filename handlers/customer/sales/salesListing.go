package sales

import (
	"math"
	"strconv"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch sales
// @Description Fetch sales
// @Tags customer
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param storeName query string false "storeName"
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Router /customer/sales/listing [get]
func FetcSalesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	storeName := c.Query("storeName", "")

	salesColl := database.GetCollection("sale")

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"user.id":   middlewareData.Id,
		"isDeleted": false,
	}

	if storeName != "" {
		filter["user.storeName"] = primitive.Regex{Pattern: storeName, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := salesColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "sales not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "Failed to fetch sales from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := sales.SalesPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		SalesRes:    []sales.GetSalesRes{},
	}

	for cursor.Next(ctx) {
		var salesData entity.SalesEntity
		err := cursor.Decode(&salesData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "Failed to decode sales data: " + err.Error(),
			})
		}

		var storeId primitive.ObjectID
		var storeName string
		if salesData.User.Store != nil {
			storeId = salesData.User.Store.Id
			storeName = salesData.User.Store.StoreName
		}

		salesRes := sales.GetSalesRes{
			Id:            salesData.Id,
			Type:          salesData.Type,
			SaleId:        salesData.SaleId,
			VpOrderNumber: salesData.VpOrderNumber,
			TspId:         salesData.User.TspId,
			Store: &sales.Store{
				Id:        storeId,
				StoreName: storeName,
			},
			RepName:      salesData.User.FirstName + " " + salesData.User.LastName,
			RepId:        "",
			DateTime:     salesData.CreatedAt,
			Number:       salesData.Number,
			ModelSku:     salesData.ModelSku.CommonName,
			Imei:         salesData.Imei,
			IdVerified:   salesData.IdVerify,
			Sim:          salesData.Sim,
			AutoPay:      salesData.Autopay,
			Carrier:      salesData.Career.Name,
			Port:         salesData.Port.Name,
			Line:         salesData.Line,
			Plan:         salesData.Plan.Name,
			PlanValue:    salesData.Plan.Value,
			FirstPayment: salesData.Monthly,
		}

		response.SalesRes = append(response.SalesRes, salesRes)

	}

	totalCount, err := salesColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "Failed to count sales: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := sales.GetSalesPaginationRes{
		Status:  true,
		Message: "Sales fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
