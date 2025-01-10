package customerAuth

import "go.mongodb.org/mongo-driver/bson/primitive"

type (
	CustomerReqDto struct {
		Email       string `json:"email" bson:"email"`
		PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	}
	SignupResponseDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)

type SignupVerifyOtpReqDto struct {
	FirstName         string              `json:"firstName" bson:"firstName"`
	LastName          string              `json:"lastName" bson:"lastName"`
	Email             string              `json:"email" bson:"email"`
	Number            string              `json:"phoneNumber" bson:"phoneNumber"`
	Role              string              `json:"role" bson:"role"`
	Postion           *string             `json:"dealer,omitempty" bson:"dealer,omitempty"`
	PositionShortName *string             `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	StoreId           *primitive.ObjectID `json:"storeId,omitempty" bson:"storeId,omitempty"`
	ZipCode           *string             `json:"storeZipCode,omitempty" bson:"storeZipCode,omitempty"`
	TspId             *int64              `json:"tspId,omitempty" bson:"tspId,omitempty"`
	Password          string              `json:"password" bson:"password"`
	EnteredOTP        string              `json:"otp" bson:"otp"`
}

type AddStoreReqDto struct {
	StoreName string `json:"storeName" bson:"storeName"`
}

type SignupVerifyOtpResDto struct {
	Status   bool           `json:"status"`
	Message  string         `json:"message"`
	Token    string         `json:"token"`
	Customer CustomerResDto `json:"data"`
}

type AddStoreResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    Data   `json:"data"`
}

type Data struct {
	Id        string `json:"id"`
	StoreName string `json:"storeName"`
}
