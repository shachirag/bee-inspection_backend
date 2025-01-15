package dealer

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ctx = context.Background()

func ImportStore(c *fiber.Ctx) error {
	userCollection := database.GetCollection("dealer")
	storeCollection := database.GetCollection("store")
	masterAgentCollection := database.GetCollection("masterAgent")

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to parse form data: " + err.Error(),
		})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "No file uploaded",
		})
	}

	filePath := fmt.Sprintf("%s/uploaded_store_excel.xlsx", os.TempDir())
	if err := c.SaveFile(files[0], filePath); err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to save uploaded file: " + err.Error(),
		})
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to open Excel file: " + err.Error(),
		})
	}
	defer f.Close()

	rows, err := f.GetRows("Data Base")
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to read rows from Excel file: " + err.Error(),
		})
	}

	existingDealers := make(map[string]entity.DealerEntity)
	existingMasterAgents := make(map[string]entity.MasterAgentEntity)
	existingTspIds := make(map[int64]bool)

	cursor, err := userCollection.Find(ctx, bson.M{})
	if err == nil {
		var dealers []entity.DealerEntity
		if err := cursor.All(ctx, &dealers); err == nil {
			for _, dealer := range dealers {
				existingDealers[dealer.Email] = dealer
			}
		}
	}

	cursor, err = masterAgentCollection.Find(ctx, bson.M{})
	if err == nil {
		var masterAgents []entity.MasterAgentEntity
		if err := cursor.All(ctx, &masterAgents); err == nil {
			for _, agent := range masterAgents {
				existingMasterAgents[agent.FirstName] = agent
			}
		}
	}

	cursor, err = storeCollection.Find(ctx, bson.M{})
	if err == nil {
		var stores []entity.StoreEntity
		if err := cursor.All(ctx, &stores); err == nil {
			for _, store := range stores {
				existingTspIds[store.TspId] = true
			}
		}
	}

	var stores []interface{}
	var newUsers []interface{}
	var newMasterAgents []interface{}
	var dealerUpdates []mongo.WriteModel
	var masterAgentUpdates []mongo.WriteModel

	dealerStoreMap := make(map[string][]primitive.ObjectID)
	masterAgentStoreMap := make(map[string][]primitive.ObjectID)

	for i, row := range rows {
		if i == 0 {
			continue
		}

		getStringValue := func(index int) string {
			if len(row) > index {
				return row[index]
			}
			return ""
		}

		// getIntValue := func(index int) int64 {
		// 	if len(row) > index {
		// 		value, _ := strconv.ParseInt(row[index], 10, 64)
		// 		return value
		// 	}
		// 	return 0
		// }

		twsNumber := getStringValue(0)
		tspId := getStringValue(1)
		ownerTwt := getStringValue(2)
		dmTwtNumber := getStringValue(3)
		dealerName := getStringValue(4)
		businessName := getStringValue(5)
		contactNumber := getStringValue(6)
		businessAddress := getStringValue(7)
		businessCity := getStringValue(8)
		businessState := getStringValue(9)
		businessZipCode := getStringValue(10)
		email := getStringValue(11)
		masterAgentName := getStringValue(12)
		maTwt := getStringValue(13)
		storeNumber := getStringValue(14)
		whatsAppNumber := getStringValue(15)
		staticIp := getStringValue(16)

		if tspId == "-" {
			tspId = "0"
		}

		// Convert TSP ID
		tspIdInt, _ := strconv.ParseInt(tspId, 10, 64)

		dealerFirstName, dealerLastName := splitName(dealerName)
		masterAgentFirstName, masterAgentLastName := splitName(masterAgentName)
		var dealerId string
		if dealer, exists := existingDealers[email]; exists {
			dealerId = dealer.Id
		} else {
			dealerId = primitive.NewObjectID().Hex()
			positionShortName := "DLR"
			user := entity.DealerEntity{
				Id:                dealerId,
				FirstName:         dealerFirstName,
				LastName:          dealerLastName,
				Email:             email,
				PositionShortName: &positionShortName,
				Password:          "",
				IsDeleted:         false,
				Number:            contactNumber,
				IsRegistered:      false,
				CreatedAt:         time.Now().UTC(),
				UpdatedAt:         time.Now().UTC(),
			}
			newUsers = append(newUsers, user)
			existingDealers[email] = user
		}

		var masterAgentId string
		if agent, exists := existingMasterAgents[masterAgentName]; exists {
			masterAgentId = agent.Id
		} else {
			masterAgentId = primitive.NewObjectID().Hex()
			positionShortName := "MA"
			agent := entity.MasterAgentEntity{
				Id:                masterAgentId,
				FirstName:         masterAgentFirstName,
				LastName:          masterAgentLastName,
				Email:             "",
				Password:          "",
				PositionShortName: &positionShortName,
				IsDeleted:         false,
				LandLine:          "",
				IsRegistered:      false,
				CreatedAt:         time.Now().UTC(),
				UpdatedAt:         time.Now().UTC(),
			}
			newMasterAgents = append(newMasterAgents, agent)
			existingMasterAgents[masterAgentName] = agent
		}

		if len(businessZipCode) == 4 {
			businessZipCode = "0" + businessZipCode
		}

		storeId := primitive.NewObjectID()
		store := entity.StoreEntity{
			Id:             storeId,
			TwsNumber:      twsNumber,
			TspId:          tspIdInt,
			OwnerTwtNumber: ownerTwt,
			DmTwtNumber:    dmTwtNumber,
			Dealer: entity.DealerStoreEntity{
				Id:   dealerId,
				Name: dealerName,
			},
			IsDeleted:     false,
			ContactNumber: contactNumber,
			BusinessAddress: entity.Address{
				Address: businessAddress,
				City:    businessCity,
				State:   businessState,
				ZipCode: businessZipCode,
			},
			BusinessName: businessName,
			Email:        email,
			MasterAgent: entity.MasterAgentStoreEntity{
				Name: masterAgentName,
				Id:   masterAgentId,
			},
			MaTwt:            maTwt,
			StorePhoneNumber: storeNumber,
			WhatsApp:         whatsAppNumber,
			DbaName:          businessName,
			StaticIp:         staticIp,
			CreatedAt:        time.Now().UTC(),
			UpdatedAt:        time.Now().UTC(),
		}

		stores = append(stores, store)
		// existingTspIds[tspId] = true
		dealerStoreMap[email] = append(dealerStoreMap[email], storeId)
		masterAgentStoreMap[masterAgentFirstName] = append(masterAgentStoreMap[masterAgentFirstName], storeId)
	}

	for email, storeIds := range dealerStoreMap {
		update := mongo.NewUpdateOneModel()
		update.SetFilter(bson.M{"email": email})
		update.SetUpdate(bson.M{
			"$set": bson.M{
				"store.storeIds":             storeIds,
				"store.manageMultipleStores": len(storeIds) > 1,
				"isDeleted":                  false,
				"password":                   "",
			},
		})
		update.SetUpsert(true)
		dealerUpdates = append(dealerUpdates, update)
	}

	for masterAgentFirstName, storeIds := range masterAgentStoreMap {
		update := mongo.NewUpdateOneModel()
		update.SetFilter(bson.M{"firstName": masterAgentFirstName})
		update.SetUpdate(bson.M{
			"$set": bson.M{
				"store.storeIds":             storeIds,
				"store.manageMultipleStores": len(storeIds) > 1,
				"isDeleted":                  false,
				"password":                   "",
				"masterAgentRep":             []entity.MasterAgentRep{},
				"isRegistered":               false,
				"positionShortName":          "MA",
			},
		})
		update.SetUpsert(true)
		masterAgentUpdates = append(masterAgentUpdates, update)
	}

	if len(stores) > 0 {
		_, err := storeCollection.InsertMany(ctx, stores)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to insert store data: " + err.Error(),
			})
		}
	}

	if len(newUsers) > 0 {
		_, err := userCollection.InsertMany(ctx, newUsers)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to insert dealer data: " + err.Error(),
			})
		}
	}

	if len(newMasterAgents) > 0 {
		_, err := masterAgentCollection.InsertMany(ctx, newMasterAgents)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to update master agent data: " + err.Error(),
			})
		}
	}

	if len(dealerUpdates) > 0 {
		_, err := userCollection.BulkWrite(ctx, dealerUpdates)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to update dealer data: " + err.Error(),
			})
		}
	}

	if len(masterAgentUpdates) > 0 {
		result, err := masterAgentCollection.BulkWrite(ctx, masterAgentUpdates)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to update agent data: " + err.Error(),
			})
		}
		fmt.Printf("Bulk Write Result for Master Agents: %+v\n", result)
	}

	return c.JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Successfully imported store data.",
	})
}

func splitName(fullName string) (string, string) {
	parts := strings.Fields(fullName)
	if len(parts) == 0 {
		return "", ""
	}
	firstName := parts[0]
	lastName := strings.Join(parts[1:], " ")
	return firstName, lastName
}
