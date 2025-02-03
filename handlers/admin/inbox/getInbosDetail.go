package inbox

import (
	"fmt"
	"tbvAssistant/database"
	inbox "tbvAssistant/dto/admin/inbox"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch inbox detail
// @Description Fetch inbox detail
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param inboxId query string true "inboxId"
// @Produce json
// @Success 200 {object} inbox.InboxDetailResDto
// @Router /customerAdmin/inboxs/get-inbox-detail [get]
func FetchInboxById(c *fiber.Ctx) error {
	id := c.Query("inboxId", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "inboxId is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var inboxData entity.InboxEntity
	err = database.GetCollection("inbox").FindOne(ctx, bson.M{"_id": objID}).Decode(&inboxData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "inbox not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch inbox data: " + err.Error(),
		})
	}

	var userData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}

	var address inbox.Address
	switch userData.Role {
	case "dealer":
		address = inbox.Address{
			MainOfficeAddress: userData.Dealer.Address.MainOfficeAddress,
			City:              userData.Dealer.Address.City,
			State:             userData.Dealer.Address.State,
			Address:           userData.Dealer.Address.Address,
			ZipCode:           userData.Dealer.Address.ZipCode,
		}
	case "districtManager":
		address = inbox.Address{
			MainOfficeAddress: userData.DistrictManager.Address.MainOfficeAddress,
			City:              userData.DistrictManager.Address.City,
			State:             userData.DistrictManager.Address.State,
			Address:           userData.DistrictManager.Address.Address,
			ZipCode:           userData.DistrictManager.Address.ZipCode,
		}
	case "masterAgent":
		address = inbox.Address{
			MainOfficeAddress: userData.MasterAgent.Address.MainOfficeAddress,
			City:              userData.MasterAgent.Address.City,
			State:             userData.MasterAgent.Address.State,
			Address:           userData.MasterAgent.Address.Address,
			ZipCode:           userData.MasterAgent.Address.ZipCode,
		}
	case "storeManager":
		address = inbox.Address{
			MainOfficeAddress: userData.StoreManager.Address.MainOfficeAddress,
			City:              userData.StoreManager.Address.City,
			State:             userData.StoreManager.Address.State,
			Address:           userData.StoreManager.Address.Address,
			ZipCode:           userData.StoreManager.Address.ZipCode,
		}
	case "storeAssistantManager":
		address = inbox.Address{
			MainOfficeAddress: userData.StoreAssistantManager.Address.MainOfficeAddress,
			City:              userData.StoreAssistantManager.Address.City,
			State:             userData.StoreAssistantManager.Address.State,
			Address:           userData.StoreAssistantManager.Address.Address,
			ZipCode:           userData.StoreAssistantManager.Address.ZipCode,
		}
	case "storeAssociate":
		address = inbox.Address{
			MainOfficeAddress: userData.StoreAssociate.Address.MainOfficeAddress,
			City:              userData.StoreAssociate.Address.City,
			State:             userData.StoreAssociate.Address.State,
			Address:           userData.StoreAssociate.Address.Address,
			ZipCode:           userData.StoreAssociate.Address.ZipCode,
		}
	case "operation":
		address = inbox.Address{
			MainOfficeAddress: userData.Operation.Address.MainOfficeAddress,
			City:              userData.Operation.Address.City,
			State:             userData.Operation.Address.State,
			Address:           userData.Operation.Address.Address,
			ZipCode:           userData.Operation.Address.ZipCode,
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Invalid role",
		})
	}

	storeDetails, err := fetchStoresByIds(userData.Id, userData.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch store details: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(inbox.InboxDetailResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		InboxDetailRes: inbox.InboxDetailRes{
			Id:        userData.Id,
			FirstName: userData.Dealer.FirstName,
			LastName:  userData.Dealer.LastName,
			Email:     userData.Login.Email,
			MobileNumber: inbox.MobileNumber{
				DialCode: userData.Dealer.MobileNumber.DialCode,
				Number:   userData.Dealer.MobileNumber.Number,
			},
			PinNumber: userData.Dealer.PinNumber,
			Address:   &address,
			Stores:    storeDetails,
		},
	})
}

func fetchStoresByIds(userId primitive.ObjectID, role string) ([]inbox.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")
	var filter bson.M

	switch role {
	case "dealer":
		filter = bson.M{"dealer.id": userId}
	case "masterAgent":
		filter = bson.M{"masterAgent.id": userId}
	default:
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return nil, err
	}

	masterAgentIDs := make(map[primitive.ObjectID]bool)
	dealerIDs := make(map[primitive.ObjectID]bool)

	for _, store := range stores {
		if !store.MasterAgent.Id.IsZero() {
			masterAgentIDs[store.MasterAgent.Id] = true
		}
		if !store.Dealer.Id.IsZero() {
			dealerIDs[store.Dealer.Id] = true
		}
	}

	masterAgents, err := fetchUsersByIds(userColl, masterAgentIDs)
	if err != nil {
		return nil, err
	}

	dealers, err := fetchUsersByIds(userColl, dealerIDs)
	if err != nil {
		return nil, err
	}

	var storeList []inbox.Stores
	for _, store := range stores {
		storeList = append(storeList, inbox.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer: inbox.Dealer{
				Id:           store.Dealer.Id,
				FirstName:    store.Dealer.FirstName,
				LastName:     store.Dealer.LastName,
				IsRegistered: dealers[store.Dealer.Id],
			},
			MasterAgent: inbox.MasterAgent{
				Id:           store.MasterAgent.Id,
				FirstName:    store.MasterAgent.FirstName,
				LastName:     store.MasterAgent.LastName,
				IsRegistered: masterAgents[store.MasterAgent.Id],
			},
		})
	}

	return storeList, nil
}

func fetchUsersByIds(userColl *mongo.Collection, idMap map[primitive.ObjectID]bool) (map[primitive.ObjectID]bool, error) {
	ids := make([]primitive.ObjectID, 0, len(idMap))
	for id := range idMap {
		ids = append(ids, id)
	}

	users := make(map[primitive.ObjectID]bool)
	if len(ids) > 0 {
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		var userEntities []entity.VeryUserEntity
		if err := cursor.All(ctx, &userEntities); err != nil {
			return nil, err
		}

		for _, user := range userEntities {
			users[user.Id] = user.Status.Registration.IsRegistered
		}
	}
	return users, nil
}
