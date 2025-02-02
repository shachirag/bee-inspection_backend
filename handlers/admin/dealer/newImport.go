package dealer

import (
	"fmt"
	"os"
	"strconv"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func NewImportStore(c *fiber.Ctx) error {
	userCollection := database.GetCollection("newUsers")
	storeCollection := database.GetCollection("newStore")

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

	if len(rows) < 2 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Excel file is empty or has no data.",
		})
	}

	storeEntries := []interface{}{}

	for _, row := range rows[1:] {
		if len(row) < 5 {
			continue
		}

		getStringValue := func(index int) string {
			if len(row) > index {
				return row[index]
			}
			return ""
		}

		twsNumber := getStringValue(0)
		tspId := getStringValue(1)
		dealerName := getStringValue(4)
		businessName := getStringValue(5)
		contactNumber := getStringValue(6)
		businessAddress := getStringValue(7)
		businessCity := getStringValue(8)
		businessState := getStringValue(9)
		businessZipCode := getStringValue(10)
		storeEmail := getStringValue(11)
		masterAgentName := getStringValue(12)
		storeNumber := getStringValue(14)

		if tspId == "-" {
			tspId = "0"
		}

		tspIdInt, _ := strconv.ParseInt(tspId, 10, 64)

		dealerFirstName, dealerLastName := splitName(dealerName)
		masterAgentFirstName, masterAgentLastName := splitName(masterAgentName)
		dealerObjID := ensureUserEntry(userCollection, dealerFirstName, dealerLastName, storeEmail, contactNumber, "dealer")
		masterAgentObj := ensureUserEntry(userCollection, masterAgentFirstName, masterAgentLastName, storeEmail, contactNumber, "masterAgent")

		storePhoneNumber := ""
		if storeNumber == "-" {
			storePhoneNumber = contactNumber
		} else {
			storePhoneNumber = storeNumber
		}

		store := entity.VeryNewStoreEntity{
			Id:           primitive.NewObjectID(),
			TwsNumber:    twsNumber,
			TspId:        tspIdInt,
			BusinessName: businessName,
			Dealer: entity.VeryDealerStoreEntity{
				Id:        dealerObjID,
				FirstName: masterAgentFirstName,
				LastName:  masterAgentLastName,
			},
			MasterAgent: entity.VeryMasterAgentStoreEntity{
				Id:        masterAgentObj,
				FirstName: dealerFirstName,
				LastName:  dealerLastName,
			},
			StorePhoneNumber:    storePhoneNumber,
			StoreWhatsAppNumber: storePhoneNumber,
			StoreEmail:          storeEmail,
			DbaName:             "",
			StoreAddress: entity.Address{
				MainOfficeAddress: businessAddress,
				Address:           businessAddress,
				ZipCode:           businessZipCode,
				State:             businessState,
				City:              businessCity,
			},
			IsDeleted: false,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		storeEntries = append(storeEntries, store)
	}

	if len(storeEntries) > 0 {
		_, err := storeCollection.InsertMany(ctx, storeEntries)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to insert store data: " + err.Error(),
			})
		}
	}

	return c.JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Successfully imported store data.",
	})
}

func ensureUserEntry(collection *mongo.Collection, firstName, lastName, email, phone, role string) primitive.ObjectID {
	if firstName == "" {
		return primitive.NilObjectID
	}

	getRoleShortName := ""
	filter := bson.M{}
	update := bson.M{}
	if role == "dealer" {
		filter = bson.M{"dealer.firstName": firstName, "dealer.lastName": lastName, "role": role}
		getRoleShortName = "DLR"
		update = bson.M{
			"$addToSet": bson.M{
				"dealer.contactEmails":  email,
				"dealer.contactNumbers": phone,
			},
			"$setOnInsert": bson.M{
				"_id":           primitive.NewObjectID(),
				"role":          role,
				"createdAt":     time.Now().UTC(),
				"updatedAt":     time.Now().UTC(),
				"roleShortName": getRoleShortName,
				"login":         bson.M{"email": email, "password": ""},
				"status":        bson.M{"isDeleted": false, "isBlocked": false, "registation.isRegistered": false, "registation.registrationRequestStatus": "pending"},
				"dealer": bson.M{
					"firstName": firstName,
					"lastName":  lastName,
					"image":     "",
					"address.mainOfficeAddress": bson.M{
						"mainOfficeAddress": "",
						"address":           "",
						"city":              "",
						"state":             "",
						"zipCode":           "",
					},
					"mobileNumber": bson.M{
						"dialCode": "",
						"number":   "",
					},
					"contactEmails":  []string{email},
					"contactNumbers": []string{phone},
				},
			},
		}
	} else {
		filter = bson.M{"masterAgent.firstName": firstName, "masterAgent.lastName": lastName, "role": role}
		getRoleShortName = "MA"
		update = bson.M{
			"$addToSet": bson.M{
				"masterAgent.contactEmails":  email,
				"masterAgent.contactNumbers": phone,
			},
			"$setOnInsert": bson.M{
				"_id":           primitive.NewObjectID(),
				"role":          role,
				"roleShortName": getRoleShortName,
				"createdAt":     time.Now().UTC(),
				"updatedAt":     time.Now().UTC(),
				"login":         bson.M{"email": email, "password": ""},
				"status":        bson.M{"isDeleted": false, "isBlocked": false, "registation.isRegistered": false, "registation.registrationRequestStatus": "pending"},
				"address.mainOfficeAddress": bson.M{
					"mainOfficeAddress": "",
					"address":           "",
					"city":              "",
					"state":             "",
					"zipCode":           "",
				},
				"mobileNumber": bson.M{
					"dialCode": "",
					"number":   "",
				},
				"masterAgent": bson.M{
					"firstName":      firstName,
					"lastName":       lastName,
					"image":          "",
					"contactEmails":  []string{email},
					"contactNumbers": []string{phone},
				},
			},
		}
	}

	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)

	var result entity.VeryDealerEntity
	err := collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&result)
	if err != nil {
		return primitive.NilObjectID
	}

	return result.Id
}
