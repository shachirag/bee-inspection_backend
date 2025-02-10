package userAuth

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SignupCustomerReqDto struct {
	Email       string `json:"email" bson:"email"`
	DialCode    string `json:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
}

type (
	LoginUserReqDto struct {
		Email    string `json:"email" bson:"email"`
		Password string `json:"password" bson:"password"`
	}

	LoginUserResDto struct {
		Status  bool       `json:"status"`
		Message string     `json:"message"`
		User    UserResDto `json:"data"`
		Token   string     `json:"token"`
	}
)

type UserResDto struct {
	Id       primitive.ObjectID `json:"id" bson:"id"`
	UserName string             `json:"userName" bson:"userName"`
	Email    string             `json:"email" bson:"email"`
	Image    string             `json:"image" bson:"image"`
}
