package auth

// import (
// 	"context"
// 	"errors"
// 	"os"
// 	"strings"
// 	"tbvAssistant/database"
// 	customerAuth "tbvAssistant/dto/customer/auth"
// 	"tbvAssistant/entity"
// 	"tbvAssistant/entity/subEntity"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	jtoken "github.com/golang-jwt/jwt/v4"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// 	"golang.org/x/crypto/bcrypt"
// )

// @Summary Verify OTP for signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SignupVerifyOtpResDto
// @Router /customer/verify-otp-for-signup [post]
// func VerifyOtpForSignup(c *fiber.Ctx) error {

// 	var (
// 		otpColl = database.GetCollection("otp")
// 		data    customerAuth.SignupVerifyOtpReqDto
// 		otpData entity.OtpEntity
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	if data.EnteredOTP == "" {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "OTP is required",
// 		})
// 	}

// 	smallEmail := strings.ToLower(data.Email)

// 	otpFilter := bson.M{"email": smallEmail}

// 	err = otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 				Status:  false,
// 				Message: "Invalid OTP",
// 			})
// 		}

// 		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Internal server error, while getting the user: " + err.Error(),
// 		})
// 	}

// 	if data.EnteredOTP != otpData.Otp {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Invalid OTP",
// 		})
// 	}

// 	storeFilter := bson.M{
// 		"tspId": data.MainTspId,
// 	}
// 	result := database.GetCollection("store").FindOne(ctx, storeFilter)
// 	if result.Err() != nil {
// 		if result.Err() == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(customerAuth.SignupVerifyOtpResDto{
// 				Status:  false,
// 				Message: "store not found",
// 			})
// 		}

// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Error finding store",
// 		})
// 	}

// 	var storeData entity.StoreEntity
// 	err = result.Decode(&storeData)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to decode store data: " + err.Error(),
// 		})
// 	}

// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Failed to hash the password: " + err.Error(),
// 		})
// 	}

// 	if data.Position == nil {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Position is required",
// 		})
// 	}

// 	session, err := database.GetMongoClient().StartSession()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Failed to start session",
// 		})
// 	}
// 	defer session.EndSession(ctx)

// 	var userId string
// 	var positionShortName *string
// 	var userImage string
// 	var permissions *[]customerAuth.Permissions
// 	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
// 		displayedOnly := []string{}
// 		switch {
// 		case data.Position != nil && *data.Position == "dealer":
// 			displayedOnly = []string{"admin"}
// 			userId, userImage, positionShortName, permissions, err = processDealer(sessCtx, data, hashedPassword)
// 		case data.Position != nil && *data.Position == "masterAgent":
// 			displayedOnly = []string{"admin"}
// 			userId, userImage, positionShortName, permissions, err = processMasterAgent(sessCtx, data, hashedPassword)
// 		default:
// 			if data.Position != nil {
// 				switch *data.Position {
// 				case "districtManager":
// 					displayedOnly = []string{"admin", "dealer"}
// 				case "storeManager":
// 					displayedOnly = []string{"admin", "dealer", "districtManager"}
// 				case "storeAssociateManager":
// 					displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager"}
// 				case "storeAssociate":
// 					displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssociateManager", "operations"}
// 				case "operations":
// 					displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssociateManager", "storeAssociate"}
// 				default:
// 					return nil, errors.New("invalid position {role}")
// 				}
// 			}
// 			userId, userImage, positionShortName, permissions, err = processDefaultUser(sessCtx, data, hashedPassword)
// 		}

// 		position := ""
// 		if data.Position != nil {
// 			position = *data.Position
// 		}

// 		inboxEntity := entity.InboxEntity{
// 			Id:            primitive.NewObjectID(),
// 			FirstName:     data.FirstName,
// 			LastName:      data.LastName,
// 			UserId:        userId,
// 			Status:        "pending",
// 			Email:         data.Email,
// 			Number:        data.Number,
// 			Role:          position,
// 			DisplayedOnly: displayedOnly,
// 			CreatedAt:     time.Now().UTC(),
// 			UpdatedAt:     time.Now().UTC(),
// 		}

// 		_, err := database.GetCollection("inbox").InsertOne(sessCtx, inboxEntity)
// 		if err != nil {
// 			return nil, errors.New("failed to insert inbox data")
// 		}

// 		return nil, nil
// 	}
// 	_, err = session.WithTransaction(ctx, callback)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	_secret := os.Getenv("JWT_SECRET_KEY")

// 	month := (time.Hour * 24) * 30
// 	claims := jtoken.MapClaims{
// 		"email":    smallEmail,
// 		"position": data.Position,
// 		"sub":      userId,
// 		"aud":      os.Getenv("MONGODB_APP_SERVICE_ID"),
// 		"exp":      time.Now().Add(month * 6).Unix(),
// 	}

// 	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
// 	_token, err := token.SignedString([]byte(_secret))
// 	if err != nil {
// 		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
// 			Status:  false,
// 			Message: "Token is not valid" + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(customerAuth.SignupVerifyOtpResDto{
// 		Status:  true,
// 		Message: "OTP verified successfully and user data inserted",
// 		Token:   _token,
// 		Customer: customerAuth.CustomerResDto{
// 			Id:                userId,
// 			FirstName:         data.FirstName,
// 			LastName:          data.LastName,
// 			Email:             data.Email,
// 			Image:             userImage,
// 			Number:            data.Number,
// 			Position:          data.Position,
// 			StoreAddress:      convertAddAddressRes((*customerAuth.StoreAddress)(data.BusinessAddress)),
// 			PositionShortName: positionShortName,
// 			Permissions:       permissions,
// 		},
// 	})
// }

// func convertAddAddressRes(input *customerAuth.StoreAddress) *customerAuth.StoreAddress {
// 	if input == nil {
// 		return nil
// 	}

// 	keyEventsEntity := customerAuth.StoreAddress{
// 		MainOfficeAddress: input.Address,
// 		Address:           input.Address,
// 		ZipCode:           input.ZipCode,
// 		City:              input.City,
// 		State:             input.State,
// 	}

// 	return &keyEventsEntity
// }

// func convertAddAddress(input *customerAuth.StoreAddress) *subEntity.Address {
// 	if input == nil {
// 		return nil
// 	}

// 	keyEventsEntity := subEntity.Address{
// 		MainOfficeAddress: input.Address,
// 		Address:           input.Address,
// 		ZipCode:           input.ZipCode,
// 		City:              input.City,
// 		State:             input.State,
// 	}

// 	return &keyEventsEntity
// }

// func processDealer(sessCtx context.Context, data customerAuth.SignupVerifyOtpReqDto, hashedPassword []byte) (string, string, *string, *[]customerAuth.Permissions, error) {
// 	dealerColl := database.GetCollection("dealer")
// 	filter := bson.M{
// 		"email":     strings.ToLower(data.Email),
// 		"isDeleted": false,
// 		"status":    "accepted",
// 	}

// 	exists, err := dealerColl.CountDocuments(sessCtx, filter)
// 	if err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	if exists > 0 {
// 		return "", "", nil, nil, errors.New("email is already in use")
// 	}

// 	dealerFilter := bson.M{"email": strings.ToLower(data.Email), "isDeleted": false}
// 	result := dealerColl.FindOne(sessCtx, dealerFilter)
// 	if result.Err() != nil {
// 		if result.Err() == mongo.ErrNoDocuments {
// 			return "", "", nil, nil, result.Err()
// 		}
// 		return "", "", nil, nil, result.Err()
// 	}

// 	var dealerEntityData entity.DealerEntity
// 	if err := result.Decode(&dealerEntityData); err != nil {
// 		return "", "", nil, nil, err
// 	}
// 	// // Authorization logic
// 	// isAuthorized := isStoreAuthorized(dealerEntityData.Store, storeData.Id)
// 	// if !isAuthorized {
// 	// 	return "", "", "", nil, fmt.Errorf("dealer not found for the provided store ID")
// 	// }

// 	dealerEntity := subEntity.DealerSubEntity{
// 		FirstName: data.FirstName,
// 		LastName:  data.LastName,
// 		Number:    data.Number,
// 		Address:   convertAddAddress((*customerAuth.StoreAddress)(data.BusinessAddress)),
// 		PinNumber: data.PinNumber,
// 		Password:  string(hashedPassword),
// 		UpdatedAt: time.Now().UTC(),
// 	}

// 	_, err = dealerColl.UpdateOne(sessCtx, bson.M{"email": strings.ToLower(data.Email), "isDeleted": false}, bson.M{"$set": dealerEntity}, options.Update().SetUpsert(true))
// 	if err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	return dealerEntityData.Id, dealerEntityData.Image, dealerEntityData.PositionShortName, mapPermissions(dealerEntityData.Permissions), nil
// }

// func processMasterAgent(sessCtx context.Context, data customerAuth.SignupVerifyOtpReqDto, hashedPassword []byte) (string, string, *string, *[]customerAuth.Permissions, error) {
// 	masterAgentColl := database.GetCollection("masterAgent")
// 	filter := bson.M{
// 		"email":     strings.ToLower(data.Email),
// 		"isDeleted": false,
// 		"status":    "accepted",
// 	}

// 	exists, err := masterAgentColl.CountDocuments(sessCtx, filter)
// 	if err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	if exists > 0 {
// 		return "", "", nil, nil, errors.New("email is already in use")
// 	}

// 	masterAgentFilter := bson.M{"email": strings.ToLower(data.Email)}
// 	result := masterAgentColl.FindOne(sessCtx, masterAgentFilter)
// 	if result.Err() != nil {
// 		if result.Err() == mongo.ErrNoDocuments {
// 			return "", "", nil, nil, result.Err()
// 		}
// 		return "", "", nil, nil, result.Err()
// 	}

// 	var masterAgentEntityData entity.MasterAgentEntity
// 	if err := result.Decode(&masterAgentEntityData); err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	// Authorization logic
// 	// isAuthorized := isStoreAuthorized(masterAgentEntityData.Store, storeData.Id)
// 	// if !isAuthorized {
// 	// 	return "", "", "", nil, fmt.Errorf("masterAgent not found for the provided store ID")
// 	// }

// 	whatsWeb := ""
// 	if data.Whatsweb != nil {
// 		whatsWeb = *data.Whatsweb
// 	}

// 	masterAgentEntity := subEntity.MasterAgentSubEntity{
// 		FirstName: data.FirstName,
// 		LastName:  data.LastName,
// 		Number:    data.Number,
// 		WhatsApp:  whatsWeb,
// 		PinNumber: data.PinNumber,
// 		Password:  string(hashedPassword),
// 		UpdatedAt: time.Now().UTC(),
// 	}

// 	_, err = masterAgentColl.UpdateOne(sessCtx, bson.M{"email": strings.ToLower(data.Email), "isDeleted": false}, bson.M{"$set": masterAgentEntity}, options.Update().SetUpsert(true))
// 	if err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	return masterAgentEntityData.Id, masterAgentEntityData.Image, masterAgentEntityData.PositionShortName, mapPermissions(masterAgentEntityData.Permissions), nil
// }

// func processDefaultUser(sessCtx context.Context, data customerAuth.SignupVerifyOtpReqDto, hashedPassword []byte) (string, string, *string, *[]customerAuth.Permissions, error) {
// 	userColl := database.GetCollection("user")
// 	filter := bson.M{
// 		"email":     strings.ToLower(data.Email),
// 		"isDeleted": false,
// 		"status":    "accepted",
// 	}

// 	exists, err := userColl.CountDocuments(sessCtx, filter)
// 	if err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	if exists > 0 {
// 		return "", "", nil, nil, errors.New("email is already in use")
// 	}

// 	userFilter := bson.M{"email": strings.ToLower(data.Email)}
// 	result := userColl.FindOne(sessCtx, userFilter)
// 	if result.Err() != nil {
// 		if result.Err() == mongo.ErrNoDocuments {
// 			return "", "", nil, nil, result.Err()
// 		}
// 		return "", "", nil, nil, result.Err()
// 	}

// 	var userData entity.NewUserEntity
// 	if err := result.Decode(&userData); err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	// isAuthorized := isStoreAuthorized(userData.StoreInformation, storeData.Id)
// 	// if !isAuthorized {
// 	// 	return "", "", "", nil, fmt.Errorf("user not found for the provided store ID")
// 	// }

// 	customerEntity := subEntity.NewUserSubEntity{
// 		FirstName:       data.FirstName,
// 		LastName:        data.LastName,
// 		Number:          data.Number,
// 		BusinessAddress: convertAddAddress((*customerAuth.StoreAddress)(data.BusinessAddress)),
// 		PinNumber:       data.PinNumber,
// 		Password:        string(hashedPassword),
// 		UpdatedAt:       time.Now().UTC(),
// 	}

// 	_, err = userColl.UpdateOne(sessCtx, bson.M{"email": strings.ToLower(data.Email), "isDeleted": false}, bson.M{"$set": customerEntity}, options.Update().SetUpsert(true))
// 	if err != nil {
// 		return "", "", nil, nil, err
// 	}

// 	return userData.Id, userData.Image, userData.PositionShortName, mapPermissions(userData.Permissions), nil
// }
