package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DefaultValueEntity struct {
	Id                 primitive.ObjectID `json:"id" bson:"_id"`
	ApairyName         string             `json:"apairyName" bson:"apairyName"`
	BeekeeperInspector string             `json:"beekeeperInspector" bson:"beekeeperInspector"`
	HiveIdentifier     string             `json:"hiveIdentifier" bson:"hiveIdentifier"`
	UserId             primitive.ObjectID `json:"userId" bson:"userId"`
	IsDeleted          bool               `json:"isDeleted" bson:"isDeleted"`
	RegistrationNumber string             `json:"registrationNumber" bson:"registrationNumber"`
	CreatedAt          time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt          time.Time          `json:"updatedAt" bson:"updatedAt"`
}
