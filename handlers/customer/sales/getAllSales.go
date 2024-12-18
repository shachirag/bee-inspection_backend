package sales

import (
	"fmt"
	"tbvAssistant/database"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Struct for handling custom responses
type GetSalesCustomResponse struct {
	Stores []StoreResponse `json:"response,omitempty"`
}

type StoreResponse struct {
	Id    primitive.ObjectID `json:"id"`
	Name  string             `json:"name"`
	Value float64            `json:"value"`
	Date  time.Time          `json:"date"`
}

// @Summary Fetch sales
// @Description Fetch sales
// @Tags customer
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param type query string false "type (e.g., storeName, plan, carrier, etc.)"
//
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Router /customer/sales/all-sales-listing [get]
func GetAllSalesWithCustomResponse(c *fiber.Ctx) error {
	typeParam := c.Query("type", "")

	salesColl := database.GetCollection("sale")
	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"user.id":   middlewareData.Id,
		"isDeleted": false,
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := salesColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "No sales data found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch sales from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	storesMap := make(map[primitive.ObjectID]string)
	plansMap := make(map[primitive.ObjectID]struct {
		Name  string
		Value float64
	})
	dateMap := make(map[time.Time]struct{})
	carriersMap := make(map[primitive.ObjectID]string)
	portsMap := make(map[primitive.ObjectID]string)
	modelSkusMap := make(map[primitive.ObjectID]string)
	salesTypesMap := make(map[string]struct{})
	lineNumbersMap := make(map[string]struct{})
	vpOrdersMap := make(map[string]struct{})
	tspIdMap := make(map[string]struct{})
	repNameMap := make(map[string]string)
	numberMap := make(map[string]struct{})
	imeiMap := make(map[string]struct{})
	simMap := make(map[string]struct{})
	autoPayMap := make(map[bool]struct{})
	idVeriffMap := make(map[bool]struct{})
	firstPaymentMap := make(map[float64]struct{})

	for cursor.Next(ctx) {
		var salesData entity.SalesEntity
		err := cursor.Decode(&salesData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to decode sales data: " + err.Error(),
			})
		}

		// Populate stores map
		if salesData.User.Store != nil {
			storesMap[salesData.User.Store.Id] = salesData.User.Store.StoreName
		}

		plansMap[salesData.Plan.Id] = struct {
			Name  string
			Value float64
		}{
			Name:  salesData.Plan.Name,
			Value: salesData.Plan.Value,
		}
		carriersMap[salesData.Career.Id] = salesData.Career.Name
		portsMap[salesData.Port.Id] = salesData.Port.Name
		modelSkusMap[salesData.ModelSku.Id] = salesData.ModelSku.CommonName
		salesTypesMap[salesData.Type] = struct{}{}
		lineNumbersMap[salesData.Line] = struct{}{}
		vpOrdersMap[salesData.VpOrderNumber] = struct{}{}
		tspIdMap[*salesData.User.TspId] = struct{}{}
		dateMap[salesData.DisplayedDate] = struct{}{}
		numberMap[salesData.Number] = struct{}{}
		imeiMap[salesData.Imei] = struct{}{}
		simMap[salesData.Sim] = struct{}{}
		autoPayMap[salesData.Autopay] = struct{}{}
		idVeriffMap[salesData.IdVerify] = struct{}{}
		firstPaymentMap[salesData.Monthly] = struct{}{}
		repNameMap[salesData.User.Id] = salesData.User.FirstName + " " + salesData.User.LastName
	}

	customResponse := GetSalesCustomResponse{}

	switch typeParam {
	case "storeName":
		for id, name := range storesMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Id:   id,
				Name: name,
			})
		}
	case "plan":
		for id, data := range plansMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Id:    id,
				Name:  data.Name,
				Value: data.Value,
			})
		}
	case "carrier":
		for id, name := range carriersMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Id:   id,
				Name: name,
			})
		}
	case "port":
		for id, name := range portsMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Id:   id,
				Name: name,
			})
		}
	case "modelSku":
		for id, name := range modelSkusMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Id:   id,
				Name: name,
			})
		}
	case "type":
		for salesType := range salesTypesMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: salesType,
			})
		}
	case "line":
		for line := range lineNumbersMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: line,
			})
		}
	case "vpOrderNumber":
		for vpOrderNumber := range vpOrdersMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: vpOrderNumber,
			})
		}
	case "tspId":
		for tspId := range tspIdMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: tspId,
			})
		}
	case "repName":
		for id, repName := range repNameMap {
			objId, err := primitive.ObjectIDFromHex(id)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":  false,
					"message": err.Error(),
				})
			}
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Id:   objId,
				Name: repName,
			})
		}
	case "dateTime":
		uniqueDates := map[string]bool{}
		for dateTime := range dateMap {
			dateKey := dateTime.Format("2006-01-02")
			if !uniqueDates[dateKey] {
				customResponse.Stores = append(customResponse.Stores, StoreResponse{
					Date: dateTime,
				})
				uniqueDates[dateKey] = true
			}
		}
	case "number":
		for number := range numberMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: number,
			})
		}
	case "imei":
		for imei := range imeiMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: imei,
			})
		}
	case "sim":
		for sim := range simMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: sim,
			})
		}
	case "autoPay":
		for autoPay := range autoPayMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: fmt.Sprintf("%v", autoPay),
			})
		}
	case "idVeriff":
		for idVeriff := range idVeriffMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: fmt.Sprintf("%v", idVeriff),
			})
		}
	case "firstPayment":
		for firstPayment := range firstPaymentMap {
			customResponse.Stores = append(customResponse.Stores, StoreResponse{
				Name: fmt.Sprintf("%v", firstPayment),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Sales data fetched successfully",
		"data":    customResponse,
	})
}
