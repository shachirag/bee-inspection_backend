package dealer

import (
	"encoding/base64"
	"fmt"
	"os"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary send Email link
// @Description send Email link
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.SendEmailDealerReqDto true "dealer"
// @Produce json
// @Success 200 {object} dealer.SendEmailDealerResDto
// @Router /cutomerAdmin/common/send-email-link [post]
func SendEmailLink(c *fiber.Ctx) error {
	var (
		data dealer.SendEmailUserReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Error parsing request body: " + err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.NewUserEntity
	userColl := database.GetCollection("user")
	err = userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.SendEmailDealerResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	var storeData entity.StoreEntity
	if data.StoreIds != nil && len(*data.StoreIds) > 0 {
		storeColl := database.GetCollection("store")
		firstIndexStoreId := (*data.StoreIds)[0]
		err = storeColl.FindOne(ctx, bson.M{"_id": firstIndexStoreId}).Decode(&storeData)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(dealer.SendEmailDealerResDto{
					Status:  false,
					Message: "store not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.SendEmailDealerResDto{
				Status:  false,
				Message: "Failed to fetch store from MongoDB: " + err.Error(),
			})
		}
	}

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

	var newEntity entity.NewUserEntity
	var positionShortName string
	var comesUnder entity.ComesUnder
	switch data.Role {
	case "districtManager":
		positionShortName = "DM"
		comesUnder = entity.ComesUnder{
			DealerId:      &storeData.Dealer.Id,
			MasterAgentId: &storeData.MasterAgent.Id,
		}
	case "storeManager":
		positionShortName = "RSM"
		comesUnder = entity.ComesUnder{
			DealerId:          &storeData.Dealer.Id,
			MasterAgentId:     &storeData.MasterAgent.Id,
			DistrictManagerId: userData.ComesUnder.DistrictManagerId,
		}
	case "storeAssociateManager":
		positionShortName = "RAM"
		comesUnder = entity.ComesUnder{
			DealerId:          &storeData.Dealer.Id,
			MasterAgentId:     &storeData.MasterAgent.Id,
			DistrictManagerId: userData.ComesUnder.DistrictManagerId,
			StoreManagerId:    userData.ComesUnder.StoreManagerId,
		}
	case "storeAssociate":
		positionShortName = "RSA"
		comesUnder = entity.ComesUnder{
			MasterAgentId:           &storeData.MasterAgent.Id,
			DistrictManagerId:       userData.ComesUnder.DistrictManagerId,
			StoreManagerId:          userData.ComesUnder.StoreManagerId,
			StoreAssociateManagerId: userData.ComesUnder.StoreAssociateManagerId,
		}
	case "operations":
		positionShortName = "OPS"
		comesUnder = entity.ComesUnder{
			DealerId:                &storeData.Dealer.Id,
			MasterAgentId:           &storeData.MasterAgent.Id,
			DistrictManagerId:       userData.ComesUnder.DistrictManagerId,
			StoreManagerId:          userData.ComesUnder.StoreManagerId,
			StoreAssociateManagerId: userData.ComesUnder.StoreAssociateManagerId,
			StoreAssociateId:        userData.ComesUnder.StoreAssociateId,
		}
	}

	var districtStores []entity.DistrictStores
	if data.Districts != nil {
		for _, district := range *data.Districts {
			districtStores = append(districtStores, entity.DistrictStores{
				Id:       district.Id,
				StoreIds: district.StoreIds,
			})
		}
	}

	storeIds := []primitive.ObjectID{}
	if data.StoreIds != nil {
		storeIds = *data.StoreIds
	}

	userId := primitive.NewObjectID().Hex()
	newEntity = entity.NewUserEntity{
		Id:        userId,
		FirstName: "",
		LastName:  "",
		Image:     "",
		Number:    "",
		Password:  "",
		Email:     data.Email,
		StoreInformation: &entity.StoreInformation{
			StoreIds:       storeIds,
			DistrictStores: &districtStores,
		},
		ComesUnder:        comesUnder,
		Position:          &data.Role,
		PositionShortName: &positionShortName,
		IsDeleted:         false,
		IsRegistered:      false,
		Status:            "pending",
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
		Permissions:       mapPermissions(data.Perimssions),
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

		var existingUser interface{}
		err = database.GetCollection("user").FindOne(sessCtx, bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}).Decode(&existingUser)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				_, insertErr := database.GetCollection("user").InsertOne(sessCtx, newEntity)
				if insertErr != nil {
					return nil, err
				}

				selfFilter := bson.M{
					"_id": middlewareData.Id,
				}

				var targetCollection string
				switch middlewareData.Position {
				case "dealer":
					targetCollection = "dealer"
				case "masterAgent":
					targetCollection = "masterAgent"
				default:
					targetCollection = "user"
				}

				selfUpdate := bson.M{}
				switch data.Role {
				case "districtManager":
					selfUpdate = bson.M{
						"$push": bson.M{
							"districtManagers": userId,
						},
					}
				case "storeManager":
					selfUpdate = bson.M{
						"$push": bson.M{
							"storeManagers": userId,
						},
					}
				case "storeAssociateManager":
					selfUpdate = bson.M{
						"$push": bson.M{
							"storeAssociateManagers": userId,
						},
					}
				case "storeAssociate":
					selfUpdate = bson.M{
						"$push": bson.M{
							"storeAssociates": userId,
						},
					}
				case "operations":
					selfUpdate = bson.M{
						"$push": bson.M{
							"operations": userId,
						},
					}
				}

				_, updateErr := database.GetCollection(targetCollection).UpdateOne(sessCtx, selfFilter, selfUpdate)
				if updateErr != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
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

	sendErr := utils.SendInvitationUrlEmail(data.Email, emailLink)
	if sendErr != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
	})
}

func mapPermissions(input *dealer.Permissions) *[]entity.Permissions {
	if input == nil {
		return nil
	}
	return &[]entity.Permissions{
		{
			IncidentReport: input.IncidentReport,
			Sales:          input.Sales,
			Calculator: entity.CalculatorPermissions{
				Calculator: input.Calculator.Calculator,
				Sheets:     mapSheetsData(input.Calculator.Sheets),
			},
		},
	}
}

func mapSheetsData(input *[]dealer.SheetsData) *[]entity.SheetsData {
	if input == nil {
		return nil
	}

	result := make([]entity.SheetsData, len(*input))
	for i, sheet := range *input {
		result[i] = entity.SheetsData{
			SheetNumber: sheet.SheetNumber,
			SheetId:     sheet.SheetId,
		}
	}
	return &result
}
