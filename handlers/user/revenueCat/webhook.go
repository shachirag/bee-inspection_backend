package revenueCat

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bee_inspection/database"
	revenueCat "bee_inspection/dto/revenueCat"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func RevenueCatWebhookHandler(c *fiber.Ctx) error {
	var payload revenueCat.RevenueCatWebhookReqPayload
	fmt.Println(string(c.Request().Body()))
	if err := c.BodyParser(&payload); err != nil {
		fmt.Println("Error parsing webhook payload:", err)
		response := revenueCat.RevenueCatWebhookPayloadResDto{
			Status:  false,
			Message: "Error parsing webhook payload",
		}
		return c.Status(fiber.StatusBadRequest).JSON(response)
	}

	bytes, _ := json.Marshal(payload)
	fmt.Println("payload", string(bytes))

	relevantPayload := revenueCat.RevenueCatWebhookPayload{
		Type:                     payload.Event.Type,
		PurchasedAtMilliseconds:  payload.Event.PurchasedAtMs,
		ExpirationAtMilliseconds: payload.Event.EventTimestampMs,
		OriginalAppUserID:        payload.Event.OriginalAppUserID,
		AppUserID:                payload.Event.AppUserID,
		Currency:                 payload.Event.Currency,
		Price:                    payload.Event.Price,
		PriceInPurchasedCurrency: payload.Event.PriceInPurchasedCurrency,
	}

	appUserID, err := primitive.ObjectIDFromHex(relevantPayload.AppUserID)
	if err != nil {
		fmt.Println("Error converting AppUserID to ObjectID:", err)
		response := revenueCat.RevenueCatWebhookPayloadResDto{
			Status:  false,
			Message: "Error converting AppUserID to ObjectID",
		}
		return c.Status(fiber.StatusBadRequest).JSON(response)
	}

	expirationTime := time.UnixMilli(relevantPayload.ExpirationAtMilliseconds).UTC()
	purchasedTime := time.UnixMilli(relevantPayload.PurchasedAtMilliseconds).UTC()

	var update bson.M
	switch relevantPayload.Type {
	case "NON_RENEWING_PURCHASE":
		update = bson.M{
			"$set": bson.M{
				"subscription.isSubscribed":             true,
				"subscription.purchasedAt":              purchasedTime,
				"subscription.exipryAt":                 expirationTime,
				"subscription.status":                   relevantPayload.Type,
				"subscription.price":                    relevantPayload.Price,
				"subscription.priceInPurchasedCurrency": relevantPayload.Price,
				"subscription.currency":                 relevantPayload.Currency,
			},
		}

	case "RENEWAL":
		update = bson.M{
			"$set": bson.M{
				"subscription.isSubscribed":             true,
				"subscription.purchasedAt":              purchasedTime,
				"subscription.exipryAt":                 expirationTime,
				"subscription.status":                   relevantPayload.Type,
				"subscription.price":                    relevantPayload.Price,
				"subscription.priceInPurchasedCurrency": relevantPayload.Price,
				"subscription.currency":                 relevantPayload.Currency,
			},
		}

	case "EXPIRATION":
		update = bson.M{
			"$set": bson.M{
				"subscription.isSubscribed":             false,
				"subscription.status":                   relevantPayload.Type,
				"subscription.price":                    relevantPayload.Price,
				"subscription.exipryAt":                 expirationTime,
				"subscription.priceInPurchasedCurrency": relevantPayload.PriceInPurchasedCurrency,
				"subscription.currency":                 relevantPayload.Currency,
				"subscription.purchasedAt":              purchasedTime,
			},
		}

	default:
		fmt.Println("Unhandled event type:", relevantPayload.Type)
		response := revenueCat.RevenueCatWebhookPayloadResDto{
			Status:  false,
			Message: fmt.Sprintf("Unhandled event type: %s", relevantPayload.Type),
		}
		return c.Status(fiber.StatusBadRequest).JSON(response)
	}

	_, err = database.GetCollection("user").UpdateOne(ctx, bson.M{"_id": appUserID}, update)
	if err != nil {
		fmt.Println("Error updating user subscription status:", err)
		response := revenueCat.RevenueCatWebhookPayloadResDto{
			Status:  false,
			Message: "Error updating user subscription status",
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response)
	}

	response := revenueCat.RevenueCatWebhookPayloadResDto{
		Status:  true,
		Message: "Event handled successfully",
	}
	return c.Status(fiber.StatusOK).JSON(response)
}

// package customerHandlers

// import (
//     "context"
//     // "encoding/json"
//     "fmt"
//     "time"

//     // "os"
//     "tagme/database"
//     "tagme/dto/customer"

//     "github.com/gofiber/fiber/v2"
//     "go.mongodb.org/mongo-driver/bson"
//     "go.mongodb.org/mongo-driver/bson/primitive"
// )

// func WebhookHandlerOne(c *fiber.Ctx) error {
//     var payload customer.RevenueCatWebhookReqPayload

//     if err := c.BodyParser(&payload); err != nil {
//         fmt.Println("Error parsing webhook payload:", err)
//         response := customer.RevenueCatWebhookPayloadResDto{
//             Status:  false,
//             Message: "Error parsing webhook payload",
//         }
//         return c.Status(fiber.StatusBadRequest).JSON(response)
//     }
//     // bytes, _ := json.Marshal(payload)
//     // fmt.Println("payload", string(bytes))

//     relevantPayload := customer.RevenueCatWebhookPayload{
//         OriginalTransactionID:    payload.Event.OriginalTransactionID,
//         TransactionID:            payload.Event.TransactionID,
//         Type:                     payload.Event.Type,
//         ExpirationAtMilliseconds: payload.Event.ExpirationAtMs,
//         EntitlementID:            payload.Event.EntitlementID,
//         EntitlementIDs:           payload.Event.EntitlementIDs,
//         PurchasedAtMilliseconds:  payload.Event.PurchasedAtMs,
//         OriginalAppUserID:        payload.Event.OriginalAppUserID,
//         AppUserID:                payload.Event.AppUserID,
//         Currency:                 payload.Event.Currency,
//         Price:                    payload.Event.Price,
//         PriceInPurchasedCurrency: payload.Event.PriceInPurchasedCurrency,
//         Store:                    payload.Event.Store,
//         ID:                       payload.Event.ID,
//         AppID:                    payload.Event.AppID,
//     }

//     appUserID, err := primitive.ObjectIDFromHex(relevantPayload.AppUserID)
//     if err != nil {
//         fmt.Println("Error converting AppUserID to ObjectID:", err)
//         response := customer.RevenueCatWebhookPayloadResDto{
//             Status:  false,
//             Message: "Error converting AppUserID to ObjectID",
//         }
//         return c.Status(fiber.StatusBadRequest).JSON(response)
//     }

//     switch relevantPayload.Type {
//     case "INITIAL_PURCHASE":
//         if len(relevantPayload.EntitlementIDs) > 0 {
//             entitlementID := relevantPayload.EntitlementIDs[0]
//             if entitlementID == "tackme customer entitlements" {
//                 err := handleInitialPurchaseOne(relevantPayload)
//                 if err != nil {
//                     fmt.Println("Error handling initial purchase:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error handling initial purchase",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//                 err = updateSMSStatusByAppUserIDOne(appUserID, true, relevantPayload.Type, relevantPayload.ExpirationAtMilliseconds)
//                 if err != nil {
//                     fmt.Println("Error updating SMS status:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error updating SMS status",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//             } else if entitlementID == "tagme vendor stop entitlement" || entitlementID == "tagme vendor location entitlement" {
//                 err := handleInitialPurchaseOne(relevantPayload)
//                 if err != nil {
//                     fmt.Println("Error handling initial purchase:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error handling initial purchase",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//                 err = updateVendorByEntitlementID(appUserID, entitlementID, true, relevantPayload.Type, relevantPayload.ExpirationAtMilliseconds)
//                 if err != nil {
//                     fmt.Println("Error updating vendor:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error updating vendor",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//             }
//         } else {
//             // Handle the case where EntitlementIDs is empty
//             fmt.Println("EntitlementIDs array is empty")
//             response := customer.RevenueCatWebhookPayloadResDto{
//                 Status:  false,
//                 Message: "EntitlementIDs array is empty",
//             }
//             return c.Status(fiber.StatusBadRequest).JSON(response)
//         }

//     case "RENEWAL":
//         if len(relevantPayload.EntitlementIDs) > 0 {
//             entitlementID := relevantPayload.EntitlementIDs[0]
//             if entitlementID == "tackme customer entitlements" {
//                 err := handleRenewalOne(relevantPayload)
//                 if err != nil {
//                     fmt.Println("Error handling renewal:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error handling renewal",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//                 err = updateSMSStatusByAppUserIDOne(appUserID, true, relevantPayload.Type, relevantPayload.ExpirationAtMilliseconds)
//                 if err != nil {
//                     fmt.Println("Error updating SMS status:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error updating SMS status",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//             } else if entitlementID == "tagme vendor stop entitlement" || entitlementID == "tagme vendor location entitlement" {
//                 err := handleRenewalOne(relevantPayload)
//                 if err != nil {
//                     fmt.Println("Error handling renewal:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error handling renewal",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//                 err = updateVendorByEntitlementID(appUserID, entitlementID, true, relevantPayload.Type, relevantPayload.ExpirationAtMilliseconds)
//                 if err != nil {
//                     fmt.Println("Error updating SMS status:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error updating SMS status",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//             }
//         } else {
//             fmt.Println("EntitlementIDs array is empty")
//             response := customer.RevenueCatWebhookPayloadResDto{
//                 Status:  false,
//                 Message: "EntitlementIDs array is empty",
//             }
//             return c.Status(fiber.StatusBadRequest).JSON(response)
//         }

//     case "CANCELLATION", "EXPIRATION", "UNCANCELLATION", "SUBSCRIPTION_PAUSED":
//         if len(relevantPayload.EntitlementIDs) > 0 {
//             entitlementID := relevantPayload.EntitlementIDs[0]
//             if entitlementID == "tackme customer entitlements" {
//                 err := handleTypeUpdateOne(relevantPayload)
//                 if err != nil {
//                     fmt.Printf("Error handling %s: %v\n", relevantPayload.Type, err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: fmt.Sprintf("Error handling %s", relevantPayload.Type),
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//                 err = updateSMSStatusByAppUserIDOne(appUserID, true, relevantPayload.Type, relevantPayload.ExpirationAtMilliseconds)
//                 if err != nil {
//                     fmt.Println("Error updating SMS status:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error updating SMS status",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//             } else if entitlementID == "tagme vendor stop entitlement" || entitlementID == "tagme vendor location entitlement" {
//                 err := handleTypeUpdateOne(relevantPayload)
//                 if err != nil {
//                     fmt.Println("Error handling initial purchase:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error handling initial purchase",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//                 err = updateVendorByEntitlementID(appUserID, entitlementID, true, relevantPayload.Type, relevantPayload.ExpirationAtMilliseconds)
//                 if err != nil {
//                     fmt.Println("Error updating SMS status:", err)
//                     response := customer.RevenueCatWebhookPayloadResDto{
//                         Status:  false,
//                         Message: "Error updating SMS status",
//                     }
//                     return c.Status(fiber.StatusInternalServerError).JSON(response)
//                 }
//             }
//         } else {
//             // Handle the case where EntitlementIDs is empty
//             fmt.Println("EntitlementIDs array is empty")
//             response := customer.RevenueCatWebhookPayloadResDto{
//                 Status:  false,
//                 Message: "EntitlementIDs array is empty",
//             }
//             return c.Status(fiber.StatusBadRequest).JSON(response)
//         }

//     default:
//         fmt.Println("Unhandled event type:", relevantPayload.Type)
//         response := customer.RevenueCatWebhookPayloadResDto{
//             Status:  false,
//             Message: fmt.Sprintf("Unhandled event type: %s", relevantPayload.Type),
//         }
//         return c.Status(fiber.StatusBadRequest).JSON(response)
//     }

//     response := customer.RevenueCatWebhookPayloadResDto{
//         Status:  true,
//         Message: "Event handled successfully",
//     }
//     return c.Status(fiber.StatusOK).JSON(response)
// }

// func handleInitialPurchaseOne(payload customer.RevenueCatWebhookPayload) error {
//     subscriptionColl := database.GetCollection("subscriptions")

//     subscription := customer.RevenueCatWebhookPayload{
//         OriginalTransactionID:    payload.OriginalTransactionID,
//         TransactionID:            payload.TransactionID,
//         Type:                     payload.Type,
//         ExpirationAtMilliseconds: payload.ExpirationAtMilliseconds,
//         PurchasedAtMilliseconds:  payload.PurchasedAtMilliseconds,
//         EntitlementID:            payload.EntitlementID,
//         EntitlementIDs:payload.EntitlementIDs,
//         OriginalAppUserID:        payload.OriginalAppUserID,
//         AppUserID:                payload.AppUserID,
//         Currency:                 payload.Currency,
//         Price:                    payload.Price,
//         PriceInPurchasedCurrency: payload.PriceInPurchasedCurrency,
//         Store:                    payload.Store,
//         ID:                       payload.ID,
//         AppID:                    payload.AppID,
//         CreatedAt:                time.Now().UTC(),
//     }

//     _, err := subscriptionColl.InsertOne(context.Background(), subscription)
//     if err != nil {
//         return fmt.Errorf("failed to insert subscription: %v", err)
//     }

//     return nil
// }

// func handleRenewalOne(payload customer.RevenueCatWebhookPayload) error {
//     subscriptionColl := database.GetCollection("subscriptions")

//     filter := bson.M{
//         "transaction_id":   payload.TransactionID,
//         "purchased_at_ms":  payload.PurchasedAtMilliseconds,
//         "expiration_at_ms": payload.ExpirationAtMilliseconds,
//     }

//     update := bson.M{
//         "$set": bson.M{
//             "original_transaction_id":     payload.OriginalTransactionID,
//             "type":                        payload.Type,
//             "entitlement_id":              payload.EntitlementID,
//             "entitlement_ids":              payload.EntitlementIDs,
//             "original_app_user_id":        payload.OriginalAppUserID,
//             "app_user_id":                 payload.AppUserID,
//             "currency":                    payload.Currency,
//             "price":                       payload.Price,
//             "price_in_purchased_currency": payload.PriceInPurchasedCurrency,
//             "store":                       payload.Store,
//             "id":                          payload.ID,
//             "app_id":                      payload.AppID,
//             "updatedAt":                   time.Now().UTC(),
//         },
//     }

//     result, err := subscriptionColl.UpdateOne(context.Background(), filter, update)
//     if err != nil {
//         return fmt.Errorf("failed to update subscription: %v", err)
//     }

//     if result.ModifiedCount == 0 {
//         err := handleInitialPurchaseOne(payload)
//         if err != nil {
//             return fmt.Errorf("failed to insert subscription: %v", err)
//         }
//     }

//     return nil
// }

// func handleTypeUpdateOne(payload customer.RevenueCatWebhookPayload) error {
//     subscriptionColl := database.GetCollection("subscriptions")

//     filter := bson.M{
//         "transaction_id":   payload.TransactionID,
//         "purchased_at_ms":  payload.PurchasedAtMilliseconds,
//         "expiration_at_ms": payload.ExpirationAtMilliseconds,
//     }

//     update := bson.M{
//         "$set": bson.M{
//             "type":      payload.Type,
//             "updatedAt": time.Now().UTC(),
//         },
//     }

//     result, err := subscriptionColl.UpdateOne(context.Background(), filter, update)
//     if err != nil {
//         fmt.Println("Error updating subscription:", err)
//         return fmt.Errorf("failed to update subscription: %v", err)
//     }

//     if result.ModifiedCount == 0 {
//         return fmt.Errorf("no document found to update for %s", payload.Type)
//     }

//     return nil
// }

// func updateSMSStatusByAppUserIDOne(appUserID primitive.ObjectID, isActive bool, eventType string, expiryMilliseconds int64) error {
//     customerColl := database.GetCollection("customers")

//     var setStatus bool
//     switch eventType {
//     case "INITIAL_PURCHASE", "RENEWAL", "UNCANCELLATION":
//         setStatus = true
//     default:
//         setStatus = false
//     }

//     expiryTime := time.Unix(expiryMilliseconds/1000, 0)

//     filter := bson.M{"_id": appUserID}
//     update := bson.M{"$set": bson.M{"sms.isActive": setStatus,
//         "sms.expiry": expiryTime}}

//     _, err := customerColl.UpdateOne(context.Background(), filter, update)
//     if err != nil {
//         return fmt.Errorf("failed to update SMS status: %v", err)
//     }

//     return nil
// }

// func updateVendorByEntitlementIDOne(appUserID primitive.ObjectID, entitlementIDs []string, isActive bool, eventType string, expiryMilliseconds int64) error {
//     vendorColl := database.GetCollection("vendor")

//     var setStatus bool
//     var subscriptionType string

//     switch eventType {
//     case "INITIAL_PURCHASE", "RENEWAL", "UNCANCELLATION":
//         setStatus = true
//     default:
//         setStatus = false
//     }

//     if len(entitlementIDs) > 0 {
//         entitlementID := entitlementIDs[0] // Get the first element of the entitlementIDs array
//         switch entitlementID {
//         case "tagme_vendor_stop_entitlement":
//             subscriptionType = "stop"
//         case "tagme_vendor_location_entitlement":
//             subscriptionType = "location"
//         default:
//             subscriptionType = ""
//         }
//     }

//     expiryTime := time.Unix(expiryMilliseconds/1000, 0)

//     filter := bson.M{"_id": appUserID}
//     update := bson.M{"$set": bson.M{"subscription.isActive": setStatus,
//         "subscription.expiry": expiryTime, "subscription.type": subscriptionType}}

//     _, err := vendorColl.UpdateOne(context.Background(), filter, update)
//     if err != nil {
//         return fmt.Errorf("failed to update vendor: %v", err)
//     }

//     return nil
// }
