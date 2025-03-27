package userAuth

import (
	"time"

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
	Id           primitive.ObjectID `json:"id" bson:"id"`
	UserName     string             `json:"userName" bson:"userName"`
	Email        string             `json:"email" bson:"email"`
	Image        string             `json:"image" bson:"image"`
	Subscription Subscription       `json:"subscription" bson:"subscription"`
}

type Subscription struct {
	IsSubscribed             bool       `json:"isSubscribed" bson:"isSubscribed"`
	Price                    *float64   `json:"price,omitempty" bson:"price,omitempty"`
	PriceInPurchasedCurrency *float64   `json:"priceInPurchasedCurrency,omitempty" bson:"priceInPurchasedCurrency,omitempty"`
	Status                   *string    `json:"status,omitempty" bson:"status,omitempty"`
	Currency                 *string    `json:"currency,omitempty" bson:"currency,omitempty"`
	PurchasedAt              *time.Time `json:"purchasedAt,omitempty" bson:"purchasedAt,omitempty"`
	ExpiryAt                 *time.Time `json:"expiryAt,omitempty" bson:"expiryAt,omitempty"`
}
