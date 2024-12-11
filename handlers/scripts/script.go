package scripts

// import (
// 	"tbvAssistant/database"
// 	incident "tbvAssistant/dto/admin/incidents"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// )

// func UpdateSheetsName(c *fiber.Ctx) error {
// 	customerColl := database.GetCollection("user")

// 	filter := bson.M{
// 		"role": bson.M{"$eq": "sales_member"},
// 	}

// 	var customers []entity.UserEntity
// 	cursor, err := customerColl.Find(c.Context(), filter)
// 	if err != nil {
// 		return c.Status(500).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to fetch customer data",
// 		})
// 	}
// 	defer cursor.Close(c.Context())

// 	if err = cursor.All(c.Context(), &customers); err != nil {
// 		return c.Status(500).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to decode customer data",
// 		})
// 	}

// 	for _, customer := range customers {
// 		if customer.Permissions.Calculator.Sheets != nil {
// 			for i, sheet := range *customer.Permissions.Calculator.Sheets {
// 				if sheet.SheetNumber == "A" {
// 					(*customer.Permissions.Calculator.Sheets)[i].SheetNumber = "C"
// 				} else if sheet.SheetNumber == "B" {
// 					(*customer.Permissions.Calculator.Sheets)[i].SheetNumber = "V"
// 				}
// 			}
// 			// Update the customer document in the database
// 			update := bson.M{"$set": bson.M{"permissions.calculator.sheets": customer.Permissions.Calculator.Sheets}}
// 			_, err = customerColl.UpdateOne(c.Context(), bson.M{"_id": customer.Id}, update)
// 			if err != nil {
// 				return c.Status(500).JSON(fiber.Map{
// 					"status":  false,
// 					"message": "Failed to update sheet names",
// 				})
// 			}
// 		}
// 	}

// 	return c.Status(200).JSON(fiber.Map{
// 		"status":  true,
// 		"message": "Sheet names updated successfully",
// 	})
// }

// func UpdatePermissionsForSalesMembers(c *fiber.Ctx) error {
// 	customerColl := database.GetCollection("testData")

// 	filter := bson.M{
// 		"role": bson.M{
// 			"$eq": "sales_member",
// 		},
// 	}

// 	cursor, err := customerColl.Find(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
// 			Status:  false,
// 			Message: "failed",
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	for cursor.Next(ctx) {
// 		var oldCustomer entity.CustomersEntity
// 		if err := cursor.Decode(&oldCustomer); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
// 				Status:  false,
// 				Message: "failed",
// 			})
// 		}

// 		newPermissions := TransformPermissions(oldCustomer.Permissions)

// 		update := bson.M{"$set": bson.M{"permissions": newPermissions}}
// 		_, err = customerColl.UpdateOne(ctx, bson.M{"_id": oldCustomer.Id}, update)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
// 				Status:  false,
// 				Message: "failed",
// 			})
// 		}
// 	}

// 	return c.Status(200).JSON(incident.ExportIncidentResDto{
// 		Status:  true,
// 		Message: "success",
// 	})
// }

// func TransformPermissions(oldPermissions entity.Permissions) entity.Permissions {
// 	newCalculator := TransformCalculatorData(oldPermissions.Calculator)

// 	return entity.Permissions{
// 		IncidentExport: oldPermissions.IncidentExport,
// 		Calculator:     newCalculator,
// 	}
// }

// func TransformCalculatorData(oldCalculator entity.Calculator) entity.Calculator {
// 	var sheetsData []entity.SheetsData

// 	if oldCalculator.SheetIds != nil {
// 		for _, sheetId := range *oldCalculator.SheetIds {
// 			sheetsData = append(sheetsData, entity.SheetsData{
// 				SheetNumber: oldCalculator.SheetNumber,
// 				SheetId:     sheetId,
// 			})
// 		}
// 	}

// 	return entity.Calculator{
// 		Calculator: oldCalculator.Calculator,
// 		Sheets:     &sheetsData,
// 	}
// }
