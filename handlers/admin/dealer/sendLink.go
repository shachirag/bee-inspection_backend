package dealer

import (
	"encoding/base64"
	"fmt"
	"os"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	customerAuth "tbvAssistant/dto/customer/auth"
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
// @Router /cutomerAdmin/send-email-link [post]
func SendEmailLink(c *fiber.Ctx) error {
	var (
		data dealer.SendEmailDealerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Error parsing request body: " + err.Error(),
		})
	}

	// middlewareData := middleware.GetMiddlewareData(c)

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

	var (
		collection *mongo.Collection
		newEntity  interface{}
	)

	var positionShortName string

	switch data.Role {
	case "dealer":
		collection = database.GetCollection("dealer")
		positionShortName = "DLR"
		newEntity = entity.DealerEntity{
			Id:                primitive.NewObjectID().Hex(),
			FirstName:         "",
			LastName:          "",
			Image:             "",
			Number:            "",
			Password:          "",
			Email:             data.Email,
			PositionShortName: &positionShortName,
			Position:          &data.Role,
			Status:            "pending",
			IsDeleted:         false,
			IsRegistered:      false,
			Permissions: &[]entity.Permissions{
				{
					IncidentReport: []string{"create", "view", "edit", "delete", "export"},
					Sales:          []string{"create", "view", "edit", "delete"},
					Other: entity.Other{
						Store:                 []string{"view"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"no"},
						District:              []string{"create", "view"},
						DistrictManager:       []string{"approve/reject", "create", "view"},
						StoreManager:          []string{"approve/reject", "create", "view"},
						StoreAssociateManager: []string{"approve/reject", "create", "view"},
						StoreAssociate:        []string{"approve/reject", "create", "view"},
						Operations:            []string{"approve/reject", "create", "view"},
					},
				},
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
	case "masterAgent":
		positionShortName = "MA"
		collection = database.GetCollection("masterAgent")
		newEntity = entity.MasterAgentEntity{
			Id:                primitive.NewObjectID().Hex(),
			FirstName:         "",
			LastName:          "",
			Image:             "",
			Number:            "",
			OfficeAddress:     "",
			LandLine:          "",
			WhatsApp:          "",
			Password:          "",
			Email:             data.Email,
			Position:          &data.Role,
			PositionShortName: &positionShortName,
			IsDeleted:         false,
			IsRegistered:      false,
			Permissions: &[]entity.Permissions{
				{
					IncidentReport: []string{"view"},
					Sales:          []string{"view"},
					Other: entity.Other{
						Store:                 []string{"view"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"view"},
						District:              []string{"view"},
						DistrictManager:       []string{"view"},
						StoreManager:          []string{"view"},
						StoreAssociateManager: []string{"view"},
						StoreAssociate:        []string{"view"},
						Operations:            []string{"view"},
					},
				},
			},
			Status:    "pending",
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
	default:
		collection = database.GetCollection("user")
		var permissions *[]entity.Permissions
		switch data.Role {
		case "districtManager":
			positionShortName = "DM"
			permissions = &[]entity.Permissions{
				{
					IncidentReport: []string{"create", "view", "edit", "delete", "export"},
					Sales:          []string{"create", "view", "edit", "delete"},
					Other: entity.Other{
						Store:                 []string{"no"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"no"},
						District:              []string{"no"},
						DistrictManager:       []string{"no"},
						StoreManager:          []string{"approve/reject", "create", "view"},
						StoreAssociateManager: []string{"approve/reject", "create", "view"},
						StoreAssociate:        []string{"approve/reject", "create", "view"},
						Operations:            []string{"approve/reject", "create", "view"},
					},
				},
			}
		case "storeManager":
			positionShortName = "RSM"
			permissions = &[]entity.Permissions{
				{
					IncidentReport: []string{"create", "view", "edit", "delete"},
					Sales:          []string{"create", "view", "edit", "delete"},
					Other: entity.Other{
						Store:                 []string{"no"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"no"},
						District:              []string{"no"},
						DistrictManager:       []string{"no"},
						StoreManager:          []string{"no"},
						StoreAssociateManager: []string{"approve/reject", "create", "view"},
						StoreAssociate:        []string{"approve/reject", "create", "view"},
						Operations:            []string{"approve/reject", "create", "view"},
					},
				},
			}
		case "storeAssociateManager":
			positionShortName = "RAM"
			permissions = &[]entity.Permissions{
				{
					IncidentReport: []string{"create", "view", "edit", "delete"},
					Sales:          []string{"create", "view", "edit", "delete"},
					Other: entity.Other{
						Store:                 []string{"no"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"no"},
						District:              []string{"no"},
						DistrictManager:       []string{"no"},
						StoreManager:          []string{"no"},
						StoreAssociateManager: []string{"no"},
						StoreAssociate:        []string{"approve/reject", "create", "view"},
						Operations:            []string{"approve/reject", "create", "view"},
					},
				},
			}
		case "storeAssociate":
			positionShortName = "RSA"
			permissions = &[]entity.Permissions{
				{
					IncidentReport: []string{"view", "edit24Hours", "delete24Hours"},
					Sales:          []string{"create", "view", "edit24Hours", "delete24Hours"},
					Other: entity.Other{
						Store:                 []string{"no"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"no"},
						District:              []string{"no"},
						DistrictManager:       []string{"no"},
						StoreManager:          []string{"no"},
						StoreAssociateManager: []string{"no"},
						StoreAssociate:        []string{"no"},
						Operations:            []string{"approve/reject", "create", "view"},
					},
				},
			}
		case "operations":
			positionShortName = "OPS"
			permissions = &[]entity.Permissions{
				{
					IncidentReport: []string{"view", "edit24Hours", "delete24Hours"},
					Sales:          []string{"create", "view", "edit24Hours", "delete24Hours"},
					Other: entity.Other{
						Store:                 []string{"no"},
						MasterAgent:           []string{"no"},
						Dealer:                []string{"no"},
						District:              []string{"no"},
						DistrictManager:       []string{"no"},
						StoreManager:          []string{"no"},
						StoreAssociateManager: []string{"no"},
						StoreAssociate:        []string{"approve/reject", "view"},
						Operations:            []string{"no"},
					},
				},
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

		newEntity = entity.NewUserEntity{
			Id:        primitive.NewObjectID().Hex(),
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
			ComesUnder: entity.ComesUnder{
				// AdminId: &middlewareData.Id,
			},
			Position:          &data.Role,
			PositionShortName: &positionShortName,
			IsDeleted:         false,
			IsRegistered:      false,
			Status:            "pending",
			CreatedAt:         time.Now().UTC(),
			UpdatedAt:         time.Now().UTC(),
			Permissions:       permissions,
		}
	}

	var existingUser interface{}
	err = collection.FindOne(ctx, bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}).Decode(&existingUser)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			_, insertErr := collection.InsertOne(ctx, newEntity)
			if insertErr != nil {
				return c.Status(500).JSON(dealer.SendEmailDealerResDto{
					Status:  false,
					Message: "Error inserting new user: " + insertErr.Error(),
				})
			}
		} else {
			return c.Status(500).JSON(dealer.SendEmailDealerResDto{
				Status:  false,
				Message: "Error checking user existence: " + err.Error(),
			})
		}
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
