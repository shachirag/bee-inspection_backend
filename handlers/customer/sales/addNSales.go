package sales

import (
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
		salesColl = database.GetCollection("sale")
		saleData  entity.SalesEntity
		data      sales.AddSalesReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.CustomerEntity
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

	id := primitive.NewObjectID()
	saleData = entity.SalesEntity{
		Id:   id,
		Line: data.Line,
		User: entity.User{
			Id:        middlewareData.Id,
			StoreName: userData.StoreName,
			TspId:     userData.TspId,
		},
		Plan: entity.Plan{
			Id:   data.Plan.Id,
			Name: data.Plan.Name,
		},
		Number: data.Number,
		ModelSku: entity.ModelSku{
			Id:         data.ModelSku.Id,
			CommonName: data.ModelSku.Name,
		},
		Imei: data.Imei,
		Sim:  data.Sim,
		Career: entity.Career{
			Id:   data.Career.Id,
			Name: data.Career.Name,
		},
		Port: entity.Port{
			Id:   data.Port.Id,
			Name: data.Port.Name,
		},
		IdVerify:  data.IdVerify,
		Autopay:   data.Autopay,
		Today:     data.Today,
		Monthly:   data.Monthly,
		Pins:      data.Pins,
		Notes:     data.Notes,
		Type:      data.Type,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = salesColl.InsertOne(ctx, saleData)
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
