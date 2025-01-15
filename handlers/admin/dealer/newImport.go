package dealer

// import (
// 	"fmt"
// 	"os"
// 	"strconv"
// 	"tbvAssistant/database"
// 	salesentry "tbvAssistant/dto/admin/salesEntry"
// 	"tbvAssistant/entity"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"github.com/xuri/excelize/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )
// func NewImportStore(c *fiber.Ctx) error {
//     dealerCollection := database.GetCollection("dealerss")
//     storeCollection := database.GetCollection("storess")
//     masterAgentCollection := database.GetCollection("masterAgentss")

//     form, err := c.MultipartForm()
//     if err != nil {
//         return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "Failed to parse form data: " + err.Error(),
//         })
//     }

//     files := form.File["file"]
//     if len(files) == 0 {
//         return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "No file uploaded",
//         })
//     }

//     filePath := fmt.Sprintf("%s/uploaded_store_excel.xlsx", os.TempDir())
//     if err := c.SaveFile(files[0], filePath); err != nil {
//         return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "Failed to save uploaded file: " + err.Error(),
//         })
//     }

//     f, err := excelize.OpenFile(filePath)
//     if err != nil {
//         return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "Failed to open Excel file: " + err.Error(),
//         })
//     }
//     defer f.Close()

//     rows, err := f.GetRows("Data Base")
//     if err != nil {
//         return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "Failed to read rows from Excel file: " + err.Error(),
//         })
//     }

//     // Fetch existing dealers and master agents
//     existingDealers := make(map[string]entity.DealerEntity)
//     existingMasterAgents := make(map[string]entity.MasterAgentEntity)

//     cursor, err := dealerCollection.Find(ctx, bson.M{})
//     if err != nil {
//         return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "Failed to fetch existing dealers: " + err.Error(),
//         })
//     }
//     for cursor.Next(ctx) {
//         var dealer entity.DealerEntity
//         err := cursor.Decode(&dealer)
//         if err != nil {
//             return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//                 Status:  false,
//                 Message: "Failed to decode dealer data: " + err.Error(),
//             })
//         }
//         existingDealers[dealer.Email] = dealer
//     }

//     cursor, err = masterAgentCollection.Find(ctx, bson.M{})
//     if err != nil {
//         return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//             Status:  false,
//             Message: "Failed to fetch existing master agents: " + err.Error(),
//         })
//     }
//     for cursor.Next(ctx) {
//         var masterAgent entity.MasterAgentEntity
//         err := cursor.Decode(&masterAgent)
//         if err != nil {
//             return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//                 Status:  false,
//                 Message: "Failed to decode master agent data: " + err.Error(),
//             })
//         }
//         existingMasterAgents[masterAgent.FirstName] = masterAgent
//     }

//     var stores []entity.StoreEntity
//     var newDealers []entity.DealerEntity
//     var newMasterAgents []entity.MasterAgentEntity
//     dealerStoreMap := make(map[string][]primitive.ObjectID)
//     masterAgentStoreMap := make(map[string][]primitive.ObjectID)

//     for i, row := range rows {
//         if i == 0 {
//             continue
//         }

//         getStringValue := func(index int) string {
//             if len(row) > index {
//                 return row[index]
//             }
//             return ""
//         }

//         getIntValue := func(index int) int64 {
//             if len(row) > index {
//                 value, _ := strconv.ParseInt(row[index], 10, 64)
//                 return value
//             }
//             return 0
//         }

//         twsNumber := getStringValue(0)
//         tspId := getIntValue(1)
//         ownerTwt := getStringValue(2)
//         dmTwtNumber := getStringValue(3)
//         dealerName := getStringValue(4)
//         businessName := getStringValue(5)
//         contactNumber := getStringValue(6)
//         businessAddress := getStringValue(7)
//         businessCity := getStringValue(8)
//         businessState := getStringValue(9)
//         businessZipCode := getStringValue(10)
//         email := getStringValue(11)
//         masterAgentName := getStringValue(12)
//         maTwt := getStringValue(13)
//         storeNumber := getStringValue(14)
//         whatsAppNumber := getStringValue(15)
//         staticIp := getStringValue(16)

//         dealerFirstName, dealerLastName := splitName(dealerName)
//         masterAgentFirstName, masterAgentLastName := splitName(masterAgentName)

//         var dealerId primitive.ObjectID
//         // Check if dealer exists by email, if not create a new dealer
//         if dealer, exists := existingDealers[email]; exists {
//             dealerId = dealer.Id
//         } else {
//             dealerId = primitive.NewObjectID()
//             user := entity.DealerEntity{
//                 Id:           dealerId,
//                 FirstName:    dealerFirstName,
//                 LastName:     dealerLastName,
//                 Email:        email,
//                 Number:       contactNumber,
//                 IsRegistered: false,
//                 CreatedAt:    time.Now().UTC(),
//                 UpdatedAt:    time.Now().UTC(),
//             }
//             newDealers = append(newDealers, user)
//         }

//         var masterAgentId primitive.ObjectID
//         // Check if master agent exists by name, if not create a new master agent
//         if agent, exists := existingMasterAgents[masterAgentName]; exists {
//             masterAgentId = agent.Id
//         } else {
//             masterAgentId = primitive.NewObjectID()
//             agent := entity.MasterAgentEntity{
//                 Id:           masterAgentId,
//                 FirstName:    masterAgentFirstName,
//                 LastName:     masterAgentLastName,
//                 Email:        "",
//                 LandLine:     "",
//                 IsRegistered: false,
//                 CreatedAt:    time.Now().UTC(),
//                 UpdatedAt:    time.Now().UTC(),
//             }
//             newMasterAgents = append(newMasterAgents, agent)
//         }

//         if len(businessZipCode) == 4 {
//             businessZipCode = "0" + businessZipCode
//         }

//         storeId := primitive.NewObjectID()
//         store := entity.StoreEntity{
//             Id:             storeId,
//             TwsNumber:      twsNumber,
//             TspId:          tspId,
//             OwnerTwtNumber: ownerTwt,
//             DmTwtNumber:    dmTwtNumber,
//             Dealer: entity.DealerStoreEntity{
//                 Id:   dealerId,
//                 Name: dealerName,
//             },
//             ContactNumber: contactNumber,
//             BusinessAddress: entity.Address{
//                 Address: businessAddress,
//                 City:    businessCity,
//                 State:   businessState,
//                 ZipCode: businessZipCode,
//             },
//             BusinessName: businessName,
//             Email:        email,
//             MasterAgent: entity.MasterAgentStoreEntity{
//                 Name: masterAgentName,
//                 Id:   masterAgentId,
//             },
//             MaTwt:            maTwt,
//             StorePhoneNumber: storeNumber,
//             WhatsApp:         whatsAppNumber,
//             DbaName:          businessName,
//             StaticIp:         staticIp,
//             CreatedAt:        time.Now().UTC(),
//             UpdatedAt:        time.Now().UTC(),
//         }

//         stores = append(stores, store)
//         dealerStoreMap[email] = append(dealerStoreMap[email], storeId)
//         masterAgentStoreMap[masterAgentFirstName] = append(masterAgentStoreMap[masterAgentFirstName], storeId)
//     }

//     // Insert stores, dealers, and master agents
//     if len(stores) > 0 {
//         var storesInterface []interface{}
//         for _, store := range stores {
//             storesInterface = append(storesInterface, store)
//         }
//         _, err := storeCollection.InsertMany(ctx, storesInterface)
//         if err != nil {
//             return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//                 Status:  false,
//                 Message: "Failed to insert store data: " + err.Error(),
//             })
//         }
//     }

//     if len(newDealers) > 0 {
//         var dealerInterface []interface{}
//         for _, dealer := range newDealers {
//             dealerInterface = append(dealerInterface, dealer)
//         }
//         _, err := dealerCollection.InsertMany(ctx, dealerInterface)
//         if err != nil {
//             return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//                 Status:  false,
//                 Message: "Failed to insert dealer data: " + err.Error(),
//             })
//         }
//     }

//     if len(newMasterAgents) > 0 {
//         var masterAgentInterface []interface{}
//         for _, masterAgent := range newMasterAgents {
//             masterAgentInterface = append(masterAgentInterface, masterAgent)
//         }
//         _, err := masterAgentCollection.InsertMany(ctx, masterAgentInterface)
//         if err != nil {
//             return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//                 Status:  false,
//                 Message: "Failed to insert master agent data: " + err.Error(),
//             })
//         }
//     }

//     // Bulk update for master agents and dealers
//     var bulkOps []mongo.WriteModel

//     for masterAgentName, storeIds := range masterAgentStoreMap {
//         op := mongo.NewUpdateManyModel().SetFilter(bson.M{"firstName": masterAgentName}).SetUpdate(bson.M{
//             "$addToSet": bson.M{"stores": bson.M{"$each": storeIds}},
//         })
//         bulkOps = append(bulkOps, op)
//     }

//     for dealerEmail, storeIds := range dealerStoreMap {
//         op := mongo.NewUpdateManyModel().SetFilter(bson.M{"email": dealerEmail}).SetUpdate(bson.M{
//             "$addToSet": bson.M{"stores": bson.M{"$each": storeIds}},
//         })
//         bulkOps = append(bulkOps, op)
//     }

//     if len(bulkOps) > 0 {
//         _, err := dealerCollection.BulkWrite(ctx, bulkOps)
//         if err != nil {
//             return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
//                 Status:  false,
//                 Message: "Failed to bulk update dealer data: " + err.Error(),
//             })
//         }
//     }

//     return c.Status(200).JSON(salesentry.AddPlanFromExcelResDto{
//         Status:  true,
//         Message: "Data imported successfully",
//     })
// }
