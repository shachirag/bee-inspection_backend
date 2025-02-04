package district

import (
	"context"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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

	districtId := primitive.NewObjectID()
	districtData := entity.DistrictEntity{
		Id:               primitive.NewObjectID(),
		Name:             data.Name,
		DealerId:         data.DealerId,
		Stores:           data.StoreIds,
		DistrictManagers: data.DistrictManagerIds,
		CreatedBy: entity.CreatedBy{
			Id:   middlewareData.Id,
			Type: middlewareData.Role,
		},
		IsDeleted: false,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		_, err = districtColl.InsertOne(sessCtx, districtData)
		if err != nil {
			return nil, err
		}

		dealerFilter := bson.M{
			"_id": data.DealerId,
		}

		dealerUpdate := bson.M{
			"$push": bson.M{
				"store.districtStores": bson.M{
					"districtId": districtId,
					"storeIds":   data.StoreIds,
				},
			},
		}

		_, err = database.GetCollection("dealer").UpdateOne(sessCtx, dealerFilter, dealerUpdate)
		if err != nil {
			return nil, err
		}

		dealerPullFilter := bson.M{
			"_id": data.DealerId,
		}

		dealerPullUpdate := bson.M{
			"$pull": bson.M{
				"store.storeIds": bson.M{"$in": data.StoreIds},
			},
		}

		_, err = database.GetCollection("dealer").UpdateOne(sessCtx, dealerPullFilter, dealerPullUpdate)
		if err != nil {
			return nil, err
		}

		var districtBulkOps []mongo.WriteModel
		for _, storeId := range data.StoreIds {
			storeFilter := bson.M{
				"_id": storeId,
			}

			storeUpdate := bson.M{
				"$set": bson.M{
					"districtId": districtId,
				},
			}

			districtBulkOps = append(districtBulkOps, mongo.NewUpdateOneModel().SetFilter(storeFilter).SetUpdate(storeUpdate))
		}

		if len(districtBulkOps) > 0 {
			_, err = database.GetCollection("store").BulkWrite(sessCtx, districtBulkOps)
			if err != nil {
				return nil, err
			}
		}

		var districtManagerBulkOps []mongo.WriteModel
		for _, managerId := range data.DistrictManagerIds {
			managerFilter := bson.M{
				"_id": managerId,
			}

			managerUpdate := bson.M{
				"$push": bson.M{
					"store.districtStores": bson.M{
						"districtId": districtId,
						"storeIds":   data.StoreIds,
					},
				},
			}

			districtManagerBulkOps = append(districtManagerBulkOps, mongo.NewUpdateOneModel().SetFilter(managerFilter).SetUpdate(managerUpdate))
		}

		if len(districtManagerBulkOps) > 0 {
			_, err = database.GetCollection("user").BulkWrite(sessCtx, districtManagerBulkOps)
			if err != nil {
				return nil, err
			}
		}

		var districtManagerPullBulkOps []mongo.WriteModel
		for _, managerId := range data.DistrictManagerIds {
			managerFilter := bson.M{
				"_id": managerId,
			}

			managerUpdate := bson.M{
				"$pull": bson.M{
					"store.storeIds": bson.M{"$in": data.StoreIds},
				},
			}

			districtManagerPullBulkOps = append(districtManagerPullBulkOps, mongo.NewUpdateOneModel().SetFilter(managerFilter).SetUpdate(managerUpdate))
		}

		if len(districtManagerPullBulkOps) > 0 {
			_, err = database.GetCollection("user").BulkWrite(sessCtx, districtManagerPullBulkOps)
			if err != nil {
				return nil, err
			}
		}

		return nil, nil
	}
	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(200).JSON(district.AddDistrictResDto{
		Status:  true,
		Message: "District added successfully.",
	})
}
