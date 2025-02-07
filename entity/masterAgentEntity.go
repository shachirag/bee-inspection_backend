package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MasterAgentEntity struct {
	Id                string            `json:"id" bson:"_id"`
	FirstName         string            `json:"firstName" bson:"firstName"`
	LastName          string            `json:"lastName" bson:"lastName"`
	OfficeAddress     string            `json:"officeAddress" bson:"officeAddress"`
	LandLine          string            `json:"landLine" bson:"landLine"`
	Password          string            `json:"password" bson:"password"`
	WhatsApp          string            `json:"whatsApp" bson:"whatsApp"`
	Image             string            `json:"image" bson:"image"`
	IsDeleted         bool              `json:"isDeleted" bson:"isDeleted"`
	Number            string            `json:"number" bson:"number"`
	PinNumber         *string           `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	PositionShortName *string           `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Position          *string           `json:"position,omitempty" bson:"position,omitempty"`
	Email             string            `json:"email" bson:"email"`
	MasterAgentRep    *[]MasterAgentRep `json:"masterAgentRep,omitempty" bson:"masterAgentRep,omitempty"`
	Store             *StoreMasterAgent `json:"store,omitempty" bson:"store,omitempty"`
	IsRegistered      bool              `json:"isRegistered,omitempty" bson:"isRegistered,omitempty"`
	Permissions       *[]Permissions    `json:"permissions,omitempty" bson:"permissions,omitempty"`
	Status            string            `json:"status" bson:"status"`
	// ComesUnder        ComesUnder        `json:"comesUnder,omitempty" bson:"comesUnder,omitempty"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type StoreMasterAgent struct {
	ManageMultipleStores bool                 `json:"manageMultipleStores" bson:"manageMultipleStores"`
	StoreIds             []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
}

// type Store struct {
//  TspId                []string `json:"tspId,omitempty" bson:"tspId,omitempty"`
//  AssignTsp            string   `json:"assignTsp" bson:"assignTsp"`
//  ManageMultipleStores bool     `json:"manageMultipleStores" bson:"manageMultipleStores"`
// }

type MasterAgentRep struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	RepName     string             `json:"repName" bson:"repName"`
	RepMobile   string             `json:"repMobile" bson:"repMobile"`
	RepPosition string             `json:"repPosition" bson:"repPosition"`
}
