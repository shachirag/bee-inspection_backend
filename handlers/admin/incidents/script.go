package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func UpdatePermissionsForSalesMembers(c *fiber.Ctx) error {
	customerColl := database.GetCollection("testData")

	filter := bson.M{
		"role": bson.M{
			"$eq": "sales_member",
		},
	}

	cursor, err := customerColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed",
		})
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var oldCustomer entity.CustomersEntity
		if err := cursor.Decode(&oldCustomer); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
				Status:  false,
				Message: "failed",
			})
		}

		newPermissions := TransformPermissions(oldCustomer.Permissions)

		update := bson.M{"$set": bson.M{"permissions": newPermissions}}
		_, err = customerColl.UpdateOne(ctx, bson.M{"_id": oldCustomer.Id}, update)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
				Status:  false,
				Message: "failed",
			})
		}
	}

	return c.Status(200).JSON(incident.ExportIncidentResDto{
		Status:  true,
		Message: "success",
	})
}

func TransformPermissions(oldPermissions entity.Permissionss) entity.Permissions {
	newCalculator := TransformCalculatorData(oldPermissions.Calculator)

	return entity.Permissions{
		IncidentExport: oldPermissions.IncidentExport,
		Calculator:     newCalculator,
	}
}

func TransformCalculatorData(oldCalculator entity.Calculators) entity.Calculator {
	var sheetsData []entity.SheetsData

	if oldCalculator.SheetIds != nil {
		for _, sheetId := range *oldCalculator.SheetIds {
			sheetsData = append(sheetsData, entity.SheetsData{
				SheetNumber: oldCalculator.SheetNumber,
				SheetId:     sheetId,
			})
		}
	}

	return entity.Calculator{
		Calculator: oldCalculator.Calculator,
		Sheets:     &sheetsData,
	}
}
