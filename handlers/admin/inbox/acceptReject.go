package inbox

// import (
// 	"context"
// 	"errors"
// 	"os"
// 	"tbvAssistant/database"
// 	dealer "tbvAssistant/dto/admin/dealer"
// 	"tbvAssistant/dto/middleware"
// 	"tbvAssistant/entity"
// 	"tbvAssistant/utils"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary accept or reject request
// // @Description accept or reject request
// // @Tags admin
// // @Accept json
// //
// // @Param Authorization header	string true	"Authentication header"
// //
// // @Param admin body dealer.AcceptRejectInvitationReqDto true "Update data of Incident"
// // @Produce json
// // @Success 200 {object} dealer.AcceptRejectInvitationResDto
// // @Router /customerAdmin/inboxes/acceptOrRejectRequest [post]
// func AcceptOrRejectRequest(c *fiber.Ctx) error {
// 	var (
// 		data dealer.AcceptRejectInvitationReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	middlewareData := middleware.GetMiddlewareData(c)

// 	var inboxData entity.InboxEntity

// 	inboxColl := database.GetCollection("inbox")

// 	err = inboxColl.FindOne(ctx, bson.M{"_id": data.RequestId}).Decode(&inboxData)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(dealer.AcceptRejectInvitationResDto{
// 				Status:  false,
// 				Message: "inbox not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: "Failed to fetch inbox from MongoDB: " + err.Error(),
// 		})
// 	}

// 	session, err := database.GetMongoClient().StartSession()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: "Failed to start session",
// 		})
// 	}
// 	defer session.EndSession(ctx)

// 	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

// 		storeIds := []primitive.ObjectID{}
// 		switch data.Role {
// 		case "dealer":
// 			dealerEntity, updateErr := updateDealerData(sessCtx, inboxData.UserId, data.Status, middlewareData)
// 			if updateErr != nil {
// 				return nil, updateErr
// 			}

// 			if dealerEntity.Store != nil {
// 				storeIds = append(storeIds, dealerEntity.Store.StoreIds...)
// 			}

// 		case "masterAgent":
// 			masterAgentEntity, updateErr := updateMasterAgentData(sessCtx, inboxData.UserId, data.Status, middlewareData)
// 			if updateErr != nil {
// 				return nil, updateErr
// 			}

// 			if masterAgentEntity.Store != nil {
// 				storeIds = append(storeIds, masterAgentEntity.Store.StoreIds...)
// 			}

// 		default:
// 			userEntity, updateErr := updateUserData(sessCtx, inboxData.UserId, data.Status, middlewareData)
// 			if updateErr != nil {
// 				return nil, updateErr
// 			}

// 			if userEntity.Position != nil && *userEntity.Position == "districtManager" {
// 				districtStoreIds := []primitive.ObjectID{}
// 				if userEntity.StoreInformation.DistrictStores != nil {
// 					for _, districtStore := range *userEntity.StoreInformation.DistrictStores {
// 						districtStoreIds = append(districtStoreIds, districtStore.StoreIds...)
// 					}
// 				}

// 				districtManagerStoreIds := []primitive.ObjectID{}
// 				if userEntity.StoreInformation != nil {
// 					districtManagerStoreIds = userEntity.StoreInformation.StoreIds
// 				}

// 				storeIds = append(districtStoreIds, districtManagerStoreIds...)
// 			} else if userEntity.Position != nil && *userEntity.Position == "storeManager" {
// 				if userEntity.StoreInformation != nil {
// 					storeIds = append(storeIds, userEntity.StoreInformation.StoreIds...)
// 				}
// 			} else if userEntity.Position != nil && *userEntity.Position == "storeAssociateManager" {
// 				if userEntity.StoreInformation != nil {
// 					storeIds = append(storeIds, userEntity.StoreInformation.StoreIds...)
// 				}
// 			} else if userEntity.Position != nil && *userEntity.Position == "storeAssociate" {
// 				if userEntity.StoreInformation != nil {
// 					storeIds = append(storeIds, userEntity.StoreInformation.StoreIds...)
// 				}
// 			} else if userEntity.Position != nil && *userEntity.Position == "operations" {
// 				if userEntity.StoreInformation != nil {
// 					storeIds = append(storeIds, userEntity.StoreInformation.StoreIds...)
// 				}
// 			}
// 		}

// 		inboxFilter := bson.M{
// 			"_id": data.RequestId,
// 		}

// 		inboxUpdate := bson.M{
// 			"$set": bson.M{
// 				"status": data.Status,
// 			},
// 		}

// 		_, err := database.GetCollection("inbox").UpdateOne(sessCtx, inboxFilter, inboxUpdate)
// 		if err != nil {
// 			return nil, errors.New("failed to update inbox" + err.Error())
// 		}

// 		storeFilter := bson.M{
// 			"_id": bson.M{
// 				"$in": storeIds,
// 			},
// 		}

// 		if data.Role == "districtManager" {

// 			storeUpdate := bson.M{
// 				"$push": bson.M{
// 					"districtManagers": inboxData.UserId,
// 				},
// 			}

// 			_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
// 			if err != nil {
// 				return nil, errors.New("failed to update store" + err.Error())
// 			}

// 		} else if data.Role=="storeManager"{
// 			storeUpdate := bson.M{
// 				"$push": bson.M{
// 					"storeManagers": inboxData.UserId,
// 				},
// 			}

// 			_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
// 			if err != nil {
// 				return nil, errors.New("failed to update store" + err.Error())
// 			}
// 		} else if data.Role=="storeAssociateManager"{
// 			storeUpdate := bson.M{
// 				"$push": bson.M{
// 					"storeAssociateManagers": inboxData.UserId,
// 				},
// 			}

// 			_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
// 			if err != nil {
// 				return nil, errors.New("failed to update store" + err.Error())
// 			}
// 		} else if data.Role=="storeAssociate"{
// 			storeUpdate := bson.M{
// 				"$push": bson.M{
// 					"storeAssociates": inboxData.UserId,
// 				},
// 			}

// 			_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
// 			if err != nil {
// 				return nil, errors.New("failed to update store" + err.Error())
// 			}
// 		} else if data.Role=="operations"{
// 			storeUpdate := bson.M{
// 				"$push": bson.M{
// 					"operations": inboxData.UserId,
// 				},
// 			}

// 			_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
// 			if err != nil {
// 				return nil, errors.New("failed to update store" + err.Error())
// 			}
// 		}

// 		return nil, nil
// 	}
// 	_, err = session.WithTransaction(ctx, callback)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	if data.Status == "accepted" {
// 		err = utils.SendInvitationUrlEmail(inboxData.Email, os.Getenv("WEBSITE_URL"))
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 				Status:  false,
// 				Message: "Invitation accepted, but failed to send email: " + err.Error(),
// 			})
// 		}
// 	}

// 	message := ""
// 	if data.Status == "accepted" {
// 		message = "invitation accepted"
// 	} else {
// 		message = "invitation rejected"
// 	}

// 	return c.Status(fiber.StatusOK).JSON(dealer.AcceptRejectInvitationResDto{
// 		Status:  true,
// 		Message: message,
// 	})
// }

// func updateDealerData(ctx context.Context, id string, status string, data middleware.MiddlwareDto) (*entity.DealerEntity, error) {
// 	filter := bson.M{"_id": id}

// 	var dealerEntity entity.DealerEntity
// 	err := database.GetCollection("dealer").FindOne(ctx, bson.M{"_id": id}).Decode(&dealerEntity)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return nil, errors.New("dealer not found")
// 		}
// 		return nil, errors.New("failed to fetch dealer")
// 	}

// 	update := bson.M{"$set": bson.M{"status": status}}

// 	if status == "rejected" {
// 		update["$set"].(bson.M)["rejectedBy"] = bson.M{
// 			"id":   data.Id,
// 			"role": data.Position,
// 		}
// 	}

// 	if status == "accepted" {
// 		update["$set"].(bson.M)["isRegistered"] = true
// 		update["$set"].(bson.M)["acceptedBy"] = bson.M{
// 			"id":   data.Id,
// 			"role": data.Position,
// 		}
// 	}

// 	_, err = database.GetCollection("dealer").UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return nil, errors.New("failed to update dealer")
// 	}

// 	return &dealerEntity, nil
// }

// func updateMasterAgentData(ctx context.Context, id string, status string, data middleware.MiddlwareDto) (*entity.MasterAgentEntity, error) {
// 	filter := bson.M{"_id": id}

// 	var masterAgentEntity entity.MasterAgentEntity
// 	err := database.GetCollection("masterAgent").FindOne(ctx, bson.M{"_id": id}).Decode(&masterAgentEntity)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return nil, errors.New("masterAgent not found")
// 		}
// 		return nil, errors.New("failed to fetch masterAgent")
// 	}

// 	update := bson.M{"$set": bson.M{"status": status}}

// 	if status == "rejected" {
// 		update["$set"].(bson.M)["rejectedBy"] = bson.M{
// 			"id":   data.Id,
// 			"role": data.Position,
// 		}
// 	}

// 	if status == "accepted" {
// 		update["$set"].(bson.M)["isRegistered"] = true
// 		update["$set"].(bson.M)["acceptedBy"] = bson.M{
// 			"id":   data.Id,
// 			"role": data.Position,
// 		}
// 	}

// 	_, err = database.GetCollection("masterAgent").UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return nil, errors.New("failed to update masterAgent")
// 	}

// 	return &masterAgentEntity, nil
// }

// func updateUserData(ctx context.Context, id string, status string, data middleware.MiddlwareDto) (*entity.NewUserEntity, error) {
// 	filter := bson.M{"_id": id}

// 	var userEntity entity.NewUserEntity
// 	err := database.GetCollection("user").FindOne(ctx, bson.M{"_id": id}).Decode(&userEntity)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return nil, errors.New("user not found")
// 		}
// 		return nil, errors.New("failed to fetch user")
// 	}

// 	update := bson.M{"$set": bson.M{"status": status}}

// 	if status == "rejected" {
// 		update["$set"].(bson.M)["rejectedBy"] = bson.M{
// 			"id":   data.Id,
// 			"role": data.Position,
// 		}
// 	}

// 	if status == "accepted" {
// 		update["$set"].(bson.M)["isRegistered"] = true
// 		update["$set"].(bson.M)["acceptedBy"] = bson.M{
// 			"id":   data.Id,
// 			"role": data.Position,
// 		}
// 	}

// 	_, err = database.GetCollection("user").UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return nil, errors.New("failed to update user")
// 	}

// 	return &userEntity, nil
// }
