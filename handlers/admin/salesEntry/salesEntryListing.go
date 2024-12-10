package salesEntry

import (
	"context"
	"math"
	"strconv"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch sales entries
// @Description Fetch sales entries
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param salesEntryType query string false "salesEntryType"
// @Produce json
// @Success 200 {object} salesentry.GetSalesEntiresPaginationRes
// @Router /admin/salesEntry/listing [get]
func FetcSalesEntriesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	salesEntryType := c.Query("salesEntryType", "")

	salesEntryColl := database.GetCollection("salesEntry")

	filter := bson.M{
		"type":      salesEntryType,
		"isDeleted": false,
	}

	var sort bson.D
	if salesEntryType == "Model/SKU" {
		sort = bson.D{{Key: "updatedAt", Value: -1}}
	} else {
		sort = bson.D{{Key: "serialNumber", Value: 1}}
	}

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(sort)

	cursor, err := salesEntryColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.GetSalesEntiresPaginationRes{
				Status:  false,
				Message: "salesEntry not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntiresPaginationRes{
			Status:  false,
			Message: "Failed to fetch salesEntry from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := salesentry.SalesEntiresPaginationResponse{
		Total:           0,
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      0,
		SalesEntiresRes: []salesentry.GetSalesEntiresRes{},
	}

	for cursor.Next(ctx) {
		var salesEntryData entity.SalesEntryEntity
		err := cursor.Decode(&salesEntryData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntiresPaginationRes{
				Status:  false,
				Message: "Failed to decode salesEntry data: " + err.Error(),
			})
		}

		salesEntryRes := salesentry.GetSalesEntiresRes{
			Id:   salesEntryData.Id,
			Type: salesEntryData.Type,
		}

		switch salesEntryData.Type {
		case "Plan":
			if salesEntryData.Plan != nil {
				salesEntryRes.Plan = &salesentry.PlanResDto{
					Name:      salesEntryData.Plan.Name,
					Code:      salesEntryData.Plan.Code,
					Value:     salesEntryData.Plan.Value,
					Type:      salesEntryData.Plan.Type,
					StartDate: salesEntryData.Plan.StartDate,
					EndDate:   salesEntryData.Plan.EndDate,
				}
			}
		case "Model/SKU":
			if salesEntryData.ModelSku != nil {
				salesEntryRes.ModelSku = &salesentry.ModelSkuResDto{
					CommonName: salesEntryData.ModelSku.CommonName,
					Name:       salesEntryData.ModelSku.Name,
					Sku:        salesEntryData.ModelSku.Sku,
					Upc:        salesEntryData.ModelSku.Upc,
					ProductId:  salesEntryData.ModelSku.ProductId,
					Kitt:       salesEntryData.ModelSku.Kitt,
					Type:       salesEntryData.ModelSku.Type,
					StartDate:  salesEntryData.ModelSku.StartDate,
					EndDate:    salesEntryData.ModelSku.EndDate,
				}
			}
		case "Carrier":
			if salesEntryData.Career != nil {
				salesEntryRes.Career = &salesentry.CareerResDto{
					PlanDropDown: salesEntryData.Career.PlanDropDown,
				}
			}
		case "Port":
			if salesEntryData.Port != nil {
				salesEntryRes.Port = &salesentry.PortResDto{
					Name:      salesEntryData.Port.Name,
					Type:      salesEntryData.Port.Type,
					StartDate: salesEntryData.Port.StartDate,
					EndDate:   salesEntryData.Port.EndDate,
				}
			}
		}

		response.SalesEntiresRes = append(response.SalesEntiresRes, salesEntryRes)

	}

	totalCount, err := salesEntryColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntiresPaginationRes{
			Status:  false,
			Message: "Failed to count salesEntries: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := salesentry.GetSalesEntiresPaginationRes{
		Status:  true,
		Message: "Sales Entries fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
