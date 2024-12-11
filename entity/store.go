package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StoreEntity struct {
	Id               primitive.ObjectID `json:"id" bson:"_id"`
	UserId           string             `json:"userId" bson:"userId"`
	StoreName        string             `json:"storeName" bson:"storeName"`
	CreatedAt        time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time          `json:"updatedAt" bson:"updatedAt"`
}
