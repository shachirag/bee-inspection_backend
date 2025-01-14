package storeHandlers

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch masterAgent
// @Description Fetch masterAgent
// @Tags admin
// @Accept application/json
// @Produce json
// @Success 200 {object} store.GetMasterAgentsRes
// @Router /admin/salesEntry/get-unused-masterAgents [get]
func FetchMasterAgents(c *fiber.Ctx) error {
	masterAgentColl := database.GetCollection("masterAgent")

	cursor, err := masterAgentColl.Find(ctx, bson.M{
		"isDeleted": false,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetMasterAgentsRes{
			Status:  false,
			Message: "Failed to fetch masterAgents: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var masterAgents []entity.MasterAgentEntity
	if err = cursor.All(ctx, &masterAgents); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetMasterAgentsRes{
			Status:  false,
			Message: "Failed to decode masterAgents: " + err.Error(),
		})
	}

	var masterAgentsData []store.MasterAgentsRes
	for _, masterAgent := range masterAgents {
		masterAgentsData = append(masterAgentsData, store.MasterAgentsRes{
			Id:   masterAgent.Id,
			Name: masterAgent.FirstName + " " + masterAgent.LastName,
		})
	}

	return c.Status(fiber.StatusOK).JSON(store.GetMasterAgentsRes{
		Status:          true,
		Message:         "masterAgents fetched successfully",
		MasterAgentsRes: masterAgentsData,
	})
}
