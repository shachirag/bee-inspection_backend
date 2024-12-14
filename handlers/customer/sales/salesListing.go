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
	number := c.Query("number", "")
	vpOrderNumber := c.Query("vpOrderNumber", "")
	repName := c.Query("repName", "")
	modelSku := c.Query("modelSku", "")
	imei := c.Query("imei", "")
	planValue := c.Query("planValue", "")
	firstPayment := c.Query("firstPayment", "")
	portName := c.Query("portName", "")
	carrierName := c.Query("carrierName", "")
	sim := c.Query("sim", "")
	idVerified := c.Query("idVerified", "")
	typ := c.Query("type", "")

	var sortDirection int
	if sortOrder == "ascending" {
		sortDirection = 1
	} else if sortOrder == "descending" {
		sortDirection = -1
	} else {
		sortDirection = 1
	}

	// MongoDB sales collection
	salesColl := database.GetCollection("sale")

	// Get middleware data (user info)
	middlewareData := middleware.GetMiddlewareData(c)

	// Base filter for user ID and deleted status
	filter := bson.M{
		"user.id":   middlewareData.Id,
		"isDeleted": false,
	}

	// Creating an $or condition for the filters
	var orConditions []bson.M

	if storeName != "" {
		orConditions = append(orConditions, bson.M{"user.storeName": bson.M{"$regex": storeName, "$options": "i"}})
	}
	if number != "" {
		orConditions = append(orConditions, bson.M{"number": bson.M{"$in": strings.Split(number, ",")}})
	}
	if vpOrderNumber != "" {
		orConditions = append(orConditions, bson.M{"vpOrderNumber": bson.M{"$in": strings.Split(vpOrderNumber, ",")}})
	}
	if repName != "" {
		orConditions = append(orConditions, bson.M{"user.firstName": bson.M{"$regex": repName, "$options": "i"}}, bson.M{"user.lastName": bson.M{"$regex": repName, "$options": "i"}})
	}
	if modelSku != "" {
		orConditions = append(orConditions, bson.M{"modelSku.commonName": bson.M{"$in": strings.Split(modelSku, ",")}})
	}
	if imei != "" {
		orConditions = append(orConditions, bson.M{"imei": bson.M{"$in": strings.Split(imei, ",")}})
	}
	if planValue != "" {
		orConditions = append(orConditions, bson.M{"plan.value": bson.M{"$in": strings.Split(planValue, ",")}})
	}
	if firstPayment != "" {
		orConditions = append(orConditions, bson.M{"monthly": bson.M{"$in": strings.Split(firstPayment, ",")}})
	}
	if portName != "" {
		orConditions = append(orConditions, bson.M{"port.name": bson.M{"$in": strings.Split(portName, ",")}})
	}
	if carrierName != "" {
		orConditions = append(orConditions, bson.M{"career.name": bson.M{"$in": strings.Split(carrierName, ",")}})
	}
	if sim != "" {
		orConditions = append(orConditions, bson.M{"sim": bson.M{"$in": strings.Split(sim, ",")}})
	}
	if idVerified != "" {
		orConditions = append(orConditions, bson.M{"idVerify": bson.M{"$in": strings.Split(idVerified, ",")}})
	}
	if typ != "" {
		orConditions = append(orConditions, bson.M{"type": bson.M{"$in": strings.Split(typ, ",")}})
	}

	// Apply $or if any filters exist
	if len(orConditions) > 0 {
		filter["$or"] = orConditions
	}

	// Define sorting
	sortOptions := bson.D{{Key: sortBy, Value: sortDirection}}

	// Set options for MongoDB query
	options := options.Find().
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit)).
		SetSort(sortOptions)

	// Fetch data from the collection
	cursor, err := salesColl.Find(c.Context(), filter, options)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "Sales not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "Failed to fetch sales from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(c.Context())

	// Prepare response structure
	response := sales.SalesPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		SalesRes:    []sales.GetSalesRes{},
	}

	// Loop through the cursor and format the result
	for cursor.Next(c.Context()) {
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

	// Get the total count of matching documents
	totalCount, err := salesColl.CountDocuments(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "Failed to count sales: " + err.Error(),
		})
	}

	// Calculate total pages
	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	// Final response
	finalResponse := sales.GetSalesPaginationRes{
		Status:  true,
		Message: "Sales fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
