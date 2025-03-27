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
	IsSubscribed bool      `json:"isSubscribed" bson:"isSubscribed"`
	Price        float64   `json:"price" bson:"price"`
	Status       string    `json:"status" bson:"status"`
	Currency     string    `json:"currency" bson:"currency"`
	PurchasedAt  time.Time `json:"purchasedAt" bson:"purchasedAt"`
	ExpiryAt     time.Time `json:"expiryAt" bson:"expiryAt"`
}
