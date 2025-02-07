package district

import (
	"errors"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary edit district
// @Description edit district
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body district.EditDistrictReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} district.EditDistrictResDto
// @Router /admin/districts/edit-district [put]
func EditDistrict(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("district")
		data         district.EditDistrictReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": data.Districtid}
	var districtData entity.DistrictEntity
	err = database.GetCollection("district").FindOne(ctx, filter).Decode(&districtData)
	if err != nil {
		return c.Status(500).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Failed to get district data: " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"name":      data.Name,
			"updatedAt": time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := districtColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update district")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("district not found")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.EditDistrictResDto{
		Status:  true,
		Message: "District updated successfully",
	})
}
