package district

import (
	"context"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary add district
// @Description add district
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body district.AddDistrictReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} district.AddDistrictResDto
// @Router /customerAdmin/add-district [post]
func AddDistrict(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("district")
		data         district.AddDistrictReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"name": primitive.Regex{Pattern: data.Name, Options: "i"},
	}

	exists, err := districtColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: "district with this name already exists.",
		})
	}

	districtData := entity.DistrictEntity{
		Id:                 primitive.NewObjectID(),
		Name:               data.Name,
		DealerId:           data.DealerId,
		StoreIds:           data.StoreIds,
		DistrictManagerIds: data.DistrictManagerIds,
		CreatedBy: entity.CreatedBy{
			Id:   middlewareData.Id,
			Type: middlewareData.Position,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = districtColl.InsertOne(ctx, districtData)
	if err != nil {
		return c.Status(500).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: "Failed to insert district data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(district.AddDistrictResDto{
		Status:  true,
		Message: "District added successfully.",
	})

}
