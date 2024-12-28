package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CustomerEntity struct {
	Id        primitive.ObjectID `json:"id" bson:"_id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Email     string             `json:"email" bson:"email"`
	Address   string             `json:"address" bson:"address"`
	UserId    string             `json:"userId" bson:"userId"`
	// SaleIds   []primitive.ObjectID `json:"saleIds" bson:"saleIds"`
	StoreId   primitive.ObjectID `json:"storeId" bson:"storeId"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
}
