package dealer

import (
	"context"
	"errors"
	"os"
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary accept or reject request
// @Description accept or reject request
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.AcceptRejectInvitationReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} dealer.AcceptRejectInvitationResDto
// @Router /customerAdmin/acceptOrRejectRequest [post]
func AcceptOrRejectRequest(c *fiber.Ctx) error {
	var (
		data dealer.AcceptRejectInvitationReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	var inboxData entity.InboxEntity

	inboxColl := database.GetCollection("inbox")

	err = inboxColl.FindOne(ctx, bson.M{"_id": data.RequestId}).Decode(&inboxData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.AcceptRejectInvitationResDto{
				Status:  false,
				Message: "inbox not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Failed to fetch inbox from MongoDB: " + err.Error(),
		})
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		var updateErr error

		switch data.Role {
		case "dealer":
			updateErr = updateDealerData(sessCtx, inboxData.UserId, data.Status, middlewareData)
		case "masterAgent":
			updateErr = updateMasterAgentData(sessCtx, inboxData.UserId, data.Status, middlewareData)
		default:
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Status, middlewareData)
		}

		if updateErr != nil {
			return nil, updateErr
		}

		inboxFilter := bson.M{
			"_id": data.RequestId,
		}

		inboxUpdate := bson.M{
			"status": data.Status,
		}

		_, err := database.GetCollection("inbox").UpdateOne(sessCtx, inboxFilter, inboxUpdate)
		if err != nil {
			return nil, errors.New("failed to update inbox")
		}

		return nil, nil
	}
	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.Status == "accepted" {
		err = utils.SendInvitationUrlEmail(inboxData.Email, os.Getenv("WEBSITE_URL"))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
				Status:  false,
				Message: "Invitation accepted, but failed to send email: " + err.Error(),
			})
		}
	}

	message := ""
	if data.Status == "" {
		message = "invitation accepted"
	} else {
		message = "invitation rejected"
	}

	return c.Status(fiber.StatusOK).JSON(dealer.AcceptRejectInvitationResDto{
		Status:  true,
		Message: message,
	})
}

func updateDealerData(ctx context.Context, id primitive.ObjectID, status string, data middleware.MiddlwareDto) error {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"status": status}}

	if status == "rejected" {
		update["$set"].(bson.M)["rejectedBy"] = bson.M{
			"id":   data.Id,
			"role": data.Role,
		}
	}

	if status == "accepted" {
		update["$set"].(bson.M)["isRegistered"] = true
		update["$set"].(bson.M)["acceptedBy"] = bson.M{
			"id":   data.Id,
			"role": data.Role,
		}
	}

	_, err := database.GetCollection("dealer").UpdateOne(ctx, filter, update)
	if err != nil {
		return errors.New("failed to update dealer")
	}

	return nil
}

func updateMasterAgentData(ctx context.Context, id primitive.ObjectID, status string, data middleware.MiddlwareDto) error {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"status": status}}

	if status == "rejected" {
		update["$set"].(bson.M)["rejectedBy"] = bson.M{
			"id":   data.Id,
			"role": data.Role,
		}
	}

	if status == "accepted" {
		update["$set"].(bson.M)["isRegistered"] = true
		update["$set"].(bson.M)["acceptedBy"] = bson.M{
			"id":   data.Id,
			"role": data.Role,
		}
	}

	_, err := database.GetCollection("masterAgent").UpdateOne(ctx, filter, update)
	if err != nil {
		return errors.New("failed to update masterAgent")
	}

	return nil
}

func updateUserData(ctx context.Context, id primitive.ObjectID, status string, data middleware.MiddlwareDto) error {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"status": status}}

	if status == "rejected" {
		update["$set"].(bson.M)["rejectedBy"] = bson.M{
			"id":   data.Id,
			"role": data.Role,
		}
	}

	if status == "accepted" {
		update["$set"].(bson.M)["isRegistered"] = true
		update["$set"].(bson.M)["acceptedBy"] = bson.M{
			"id":   data.Id,
			"role": data.Role,
		}
	}

	_, err := database.GetCollection("user").UpdateOne(ctx, filter, update)
	if err != nil {
		return errors.New("failed to update user")
	}

	return nil
}
