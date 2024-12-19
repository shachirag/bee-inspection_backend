package scripts

import (
	"context"
// 	"tbvAssistant/database"
// 	customerAuth "tbvAssistant/dto/customer/auth"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// func AddSerialNumberScript(c *fiber.Ctx) error {
// 	var (
// 		salesEntryColl = database.GetCollection("salesEntry")
// 	)

// 	salesEntryType := c.Query("type", "")
// 	if salesEntryType == "" {
// 		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 			Status:  false,
// 			Message: "Type query parameter is required",
// 		})
// 	}

// 	filter := bson.M{
// 		"type":      salesEntryType,
// 		"isDeleted": false,
// 	}

// 	cursor, err := salesEntryColl.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to fetch documents: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	var serialNumber int32 = 1

// 	for cursor.Next(ctx) {
// 		var salesEntry entity.SalesEntryEntity
// 		if err := cursor.Decode(&salesEntry); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 				Status:  false,
// 				Message: "Failed to decode document: " + err.Error(),
// 			})
// 		}

// 		update := bson.M{
// 			"$set": bson.M{
// 				"serialNumber": serialNumber,
// 			},
// 		}

// 		if salesEntry.Port != nil {
// 			_, err := salesEntryColl.UpdateOne(ctx, bson.M{"_id": salesEntry.Id}, update)
// 			if err != nil {
// 				return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 					Status:  false,
// 					Message: "Failed to update Port document: " + err.Error(),
// 				})
// 			}
// 		} else if salesEntry.Career != nil {
// 			_, err := salesEntryColl.UpdateOne(ctx, bson.M{"_id": salesEntry.Id}, update)
// 			if err != nil {
// 				return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 					Status:  false,
// 					Message: "Failed to update Career document: " + err.Error(),
// 				})
// 			}
// 		} else if salesEntry.Plan != nil {
// 			_, err := salesEntryColl.UpdateOne(ctx, bson.M{"_id": salesEntry.Id}, update)
// 			if err != nil {
// 				return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 					Status:  false,
// 					Message: "Failed to update Plan document: " + err.Error(),
// 				})
// 			}
// 		}

// 		serialNumber++
// 	}

// 	if err := cursor.Err(); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 			Status:  false,
// 			Message: "Error iterating through documents: " + err.Error(),
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 		Status:  true,
// 		Message: "Serial numbers updated successfully",
// 	})
// }
