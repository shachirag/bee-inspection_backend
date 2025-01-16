package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InboxEntity struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	FirstName      string             `json:"firstName" bson:"firstName"`
	LastName       string             `json:"lastName" bson:"lastName"`
	Role           string             `json:"role" bson:"role"`
	UserId         string             `json:"userId" bson:"userId"`
	Status         string             `json:"status" bson:"status"`
	DistrictStores *[]DistrictStores  `json:"districtStores" bson:"districtStores"`
	Email          string             `json:"email" bson:"email"`
	Number         string             `json:"number" bson:"number"`
	DisplayedOnly  []string           `json:"displayedOnly" bson:"displayedOnly"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt" bson:"updatedAt"`
}
