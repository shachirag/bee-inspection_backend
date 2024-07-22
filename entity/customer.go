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
	Image     string             `json:"image" bson:"image"`
	Number    string             `json:"number" bson:"number"`
	Role      string             `json:"role" bson:"role"`
	Postion   string             `json:"postion" bson:"postion"`
	StoreName string             `json:"storeName" bson:"storeName"`
	ZipCode   string             `json:"zipCode" bson:"zipCode"`
	TspId     string             `json:"tspId" bson:"tspId"`
	Password  string             `json:"password" bson:"password"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
}
