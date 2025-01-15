package masterAgent

import (
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add master agent represenatative
// @Description add master agent represenatative
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param admin body masterAgent.AddMasterAgentRepReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} masterAgent.AddMasterAgentRepResDto
// @Router /admin/masterAgents/add-masterAgent-representative [post]
func AddMasterAgentRepresentative(c *fiber.Ctx) error {
	var (
		agentColl = database.GetCollection("masterAgent")
		data      masterAgent.AddMasterAgentRepReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"_id": data.MasterAgentId,
		"masterAgentRep": bson.M{
			"$elemMatch": bson.M{
				"repName":   strings.ToLower(data.RepName),
				"repMobile": data.RepMobile,
			},
		},
	}

	exists, err := agentColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "master agent representative with this email already exists.",
		})
	}

	repFilter := bson.M{
		"_id": data.MasterAgentId,
	}

	newRep := entity.MasterAgentRep{
		Id:          primitive.NewObjectID().Hex(),
		RepMobile:   data.RepMobile,
		RepName:     data.RepName,
		RepPosition: data.RepPosition,
	}

	repUpdate := bson.M{
		"$push": bson.M{"masterAgentRep": newRep},
	}

	opts := options.Update().SetUpsert(true)
	updateResult, err := agentColl.UpdateOne(ctx, repFilter, repUpdate, opts)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Failed to insert agent representative data: " + err.Error(),
		})
	}

	if updateResult.ModifiedCount == 0 && updateResult.UpsertedCount == 0 {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Update operation did not modify any document.",
		})
	}

	return c.Status(200).JSON(masterAgent.AddMasterAgentRepResDto{
		Status:  true,
		Message: "Master Agent representative added successfully.",
	})

}
