package sales

import (
	"math"
	"strconv"
	"strings"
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
// @Description Fetch sales with filters, sorting, and pagination
// @Tags customer
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param page query int false "Page number to fetch, default is 1"
// @Param perPage query int false "Number of records per page, default is 15"
// @Param sortBy query string false "Field to sort by (e.g., 'createdAt', 'storeName', etc.), default is 'createdAt'"
// @Param sortOrder query string false "Sort order ('ascending' or 'descending'), default is 'ascending'"
// @Param storeName query string false "Filter by store name (case insensitive), can include multiple values separated by commas"
// @Param number query string false "Filter by number, can include multiple values separated by commas"
// @Param vpOrderNumber query string false "Filter by VP order number, can include multiple values separated by commas"
// @Param repName query string false "Filter by representative name, can include multiple values separated by commas"
// @Param modelSku query string false "Filter by model SKU common name, can include multiple values separated by commas"
// @Param imei query string false "Filter by IMEI, can include multiple values separated by commas"
// @Param planValue query string false "Filter by plan value, can include multiple values separated by commas"
// @Param firstPayment query string false "Filter by first payment amount, can include multiple values separated by commas"
// @Param portName query string false "Filter by port name, can include multiple values separated by commas"
// @Param carrierName query string false "Filter by carrier name, can include multiple values separated by commas"
// @Param sim query string false "Filter by SIM, can include multiple values separated by commas"
// @Param idVerified query string false "Filter by ID verification status, can include multiple values separated by commas"
// @Param type query string false "Filter by type, can include multiple values separated by commas"
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Failure 404 {object} sales.GetSalesPaginationRes "Sales not found"
// @Failure 500 {object} sales.GetSalesPaginationRes "Internal server error"
// @Router /customer/sales/listing [get]
func FetcSalesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	storeName := c.Query("storeName", "")
	sortBy := c.Query("sortBy", "createdAt")
	sortOrder := c.Query("sortOrder", "ascending")

	var sortDirection int
	if sortOrder == "ascending" {
		sortDirection = 1
	} else if sortOrder == "descending" {
		sortDirection = -1
	} else {
		sortDirection = 1
	}

	salesColl := database.GetCollection("sale")

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"user.id":   middlewareData.Id,
		"isDeleted": false,
	}

	if storeName != "" {
		filter["user.storeName"] = primitive.Regex{Pattern: storeName, Options: "i"}
	}

	filterableFields := map[string]string{
		"number":        "number",
		"vpOrderNumber": "vpOrderNumber",
		"repName":       "user.firstName",
		"modelSku":      "modelSku.commonName",
		"imei":          "imei",
		"planValue":     "plan.value",
		"firstPayment":  "monthly",
		"portName":      "port.name",
		"carrierName":   "career.name",
		"sim":           "sim",
		"idVerified":    "idVerify",
		"type":          "type",
	}

	for key, mongoKey := range filterableFields {
		if queryValue := c.Query(key, ""); queryValue != "" {
			values := strings.Split(queryValue, ",")
			filter[mongoKey] = bson.M{"$in": values}
		}
	}

	sortOptions := bson.M{}

	switch sortBy {
	case "storeName":
		sortOptions["user.storeName"] = sortDirection
	case "createdAt":
		sortOptions["createdAt"] = sortDirection
	case "updatedAt":
		sortOptions["updatedAt"] = sortDirection
	case "number":
		sortOptions["number"] = sortDirection
	case "vpOrderNumber":
		sortOptions["vpOrderNumber"] = sortDirection
	case "status":
		sortOptions["status"] = sortDirection
	case "repName":
		sortOptions["user.firstName"] = sortDirection
	case "saleId":
		sortOptions["saleId"] = sortDirection
	case "line":
		sortOptions["line"] = sortDirection
	case "modelSku":
		sortOptions["modelSku.commonName"] = sortDirection
	case "imei":
		sortOptions["imei"] = sortDirection
	case "planValue":
		sortOptions["plan.value"] = sortDirection
	case "firstPayment":
		sortOptions["monthly"] = sortDirection
	case "portName":
		sortOptions["port.name"] = sortDirection
	case "carrierName":
		sortOptions["career.name"] = sortDirection
	case "sim":
		sortOptions["sim"] = sortDirection
	case "idVerified":
		sortOptions["idVerify"] = sortDirection
	case "type":
		sortOptions["type"] = sortDirection
	default:
		sortOptions["createdAt"] = sortDirection
	}

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := salesColl.Find(ctx, filter, findOptions, options.Find().SetSort(sortOptions))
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
			SaleId:       salesData.SaleId,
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
