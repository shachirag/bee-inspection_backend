package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MasterAgent struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	Name           string             `json:"name" bson:"name"`
	OfficeAddress  string             `json:"officeAddress" bson:"officeAddress"`
	LandLine       string             `json:"landLine" bson:"landLine"`
	WhatsApp       string             `json:"whatsApp" bson:"whatsApp"`
	Email          string             `json:"email" bson:"email"`
	MasterAgentRep []MasterAgentRep   `json:"masterAgentRep" bson:"masterAgentRep"`
	TspId          int64              `json:"tspId" bson:"tspId"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type MasterAgentRep struct {
	RepName     string `json:"repName" bson:"repName"`
	RepMobile   string `json:"repMobile" bson:"repMobile"`
	RepPosition string `json:"repPosition" bson:"repPositions"`
}
