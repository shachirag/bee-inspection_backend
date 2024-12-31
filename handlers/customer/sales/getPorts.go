package sales

import (
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get ports
// @Description get ports
// @Tags customer
// @Accept application/json
// @Param search query string false "search by name"
// @Produce json
// @Success 200 {object} sales.PortsResDto
// @Router /customer/sales/get-ports [get]
func FetchPorts(c *fiber.Ctx) error {
	salesEntryColl := database.GetCollection("salesEntry")
	search := c.Query("search", "")

	currentTime := time.Now().UTC()
	currentDate := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.UTC)

	portsFilter := bson.M{
		"type":           "Port",
		"isDeleted":      false,
		"port.startDate": bson.M{"$lte": currentDate},
		"port.endDate":   bson.M{"$gte": currentDate},
	}

	if search != "" {
		portsFilter["port.name"] = bson.M{"$regex": search, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"serialNumber": 1})
	cursor, err := salesEntryColl.Find(ctx, portsFilter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.PortsResDto{
			Status:  false,
			Message: "Failed to fetch ports data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var ports []entity.SalesEntryEntity
	if err := cursor.All(ctx, &ports); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.PortsResDto{
			Status:  false,
			Message: "Error retrieving ports data: " + err.Error(),
		})
	}

	var allPorts []sales.PortsRes
	for _, port := range ports {
		if port.Port != nil {
			allPorts = append(allPorts, sales.PortsRes{
				Id:   port.Id,
				Name: port.Port.Name,
			})
		}
	}

	if len(allPorts) == 0 {
		return c.Status(fiber.StatusOK).JSON(sales.PortsResDto{
			Status:  true,
			Message: "No port found",
			Data:    []sales.PortsRes{},
		})
	}

	response := sales.PortsResDto{
		Status:  true,
		Message: "ports fetched successfully",
		Data:    allPorts,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
