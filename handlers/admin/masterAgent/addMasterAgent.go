package masterAgent

import (
	"context"
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func AddMasterAgent(c *fiber.Ctx) error {
	var (
		agentColl = database.GetCollection("masterAgent")
		data      masterAgent.AddMasterAgentDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(masterAgent.MasterAgentResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"$and": []bson.M{
			{"email": strings.ToLower(data.Email)},
			{"tspId": data.TspId},
		},
	}

	exists, err := agentColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(masterAgent.MasterAgentResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(masterAgent.MasterAgentResDto{
			Status:  false,
			Message: "Agent with this email and TspId already exists.",
		})
	}

	var masterAgentReps []entity.MasterAgentRep
	for _, rep := range data.MasterAgentRep {
		masterAgentReps = append(masterAgentReps, entity.MasterAgentRep{
			RepName:     rep.RepName,
			RepMobile:   rep.RepMobile,
			RepPosition: rep.RepPosition,
		})
	}

	agentData := entity.MasterAgentEntity{
		Id:             primitive.NewObjectID().Hex(),
		FirstName:      data.Name,
		IsDeleted:      false,
		OfficeAddress:  data.OfficeAddress,
		LandLine:       data.LandLine,
		WhatsApp:       data.WhatsApp,
		Email:          strings.ToLower(data.Email),
		TspId:          data.TspId,
		MasterAgentRep: masterAgentReps,
	}

	_, err = agentColl.InsertOne(ctx, agentData)
	if err != nil {
		return c.Status(500).JSON(masterAgent.MasterAgentResDto{
			Status:  false,
			Message: "Failed to insert agent data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(masterAgent.MasterAgentResDto{
		Status:  true,
		Message: "Master Agent added successfully.",
	})

}
