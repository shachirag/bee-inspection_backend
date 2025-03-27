package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserEntity struct {
	Id           primitive.ObjectID `json:"id" bson:"_id"`
	UserName     string             `json:"userName" bson:"userName"`
	Image        string             `json:"image" bson:"image"`
	Password     string             `json:"password" bson:"password"`
	IsDeleted    bool               `json:"isDeleted" bson:"isDeleted"`
	Email        string             `json:"email" bson:"email"`
	Subscription Subscription       `json:"subscription" bson:"subscription"`
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt" bson:"updatedAt"`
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
