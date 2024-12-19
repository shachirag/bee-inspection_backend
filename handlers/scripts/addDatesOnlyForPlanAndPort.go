package scripts

import (
	"fmt"
	"strings"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	customerAuth "tbvAssistant/dto/customer/auth"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func AddDatesinSalentryCollOnlyForPlanAndPort(c *fiber.Ctx) error {

	var salesEntry = database.GetCollection("salesEntry")

	salesEntryType := c.Query("type", "")
	if salesEntryType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Type query parameter is required",
		})
	}

	endDate := c.Query("endDate", "")
	if endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "endDate query parameter is required",
		})
	}

	endDateData, err := time.Parse("01/02/2006", endDate)
	if err != nil {
		return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
			Status:  false,
			Message: fmt.Sprintf("Invalid end date format: %v", err),
		})
	}

	filter := bson.M{
		"type":         salesEntryType,
		// "isDeleted":    false,
		strings.ToLower(salesEntryType) + ".endDate": bson.M{"$exists": false},
	}

	update := bson.M{
		"$set": bson.M{
			strings.ToLower(salesEntryType)+".endDate": endDateData,
		},
	}

	updateRes, err := salesEntry.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "failed to update salesEntry",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "no salesEntry found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Success",
	})
}
