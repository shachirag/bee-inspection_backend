package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VeryNewStoreEntity struct {
	Id                     primitive.ObjectID         `json:"id" bson:"_id"`
	TwsNumber              string                     `json:"twsNumber" bson:"twsNumber"`
	TspId                  int64                      `json:"tspId" bson:"tspId"`
	Dealer                 VeryDealerStoreEntity      `json:"dealer" bson:"dealer"`
	MasterAgent            VeryMasterAgentStoreEntity `json:"masterAgent" bson:"masterAgent"`
	DistrictManagers       *[]primitive.ObjectID      `json:"districtManagers,omitempty" bson:"districtManagers,omitempty"`
	StoreManagers          *[]primitive.ObjectID      `json:"storeManagers,omitempty" bson:"storeManagers,omitempty"`
	StoreAssistantManagers *[]primitive.ObjectID      `json:"storeAssistantManagers,omitempty" bson:"storeAssistantManagers,omitempty"`
	StoreAssociates        *[]primitive.ObjectID      `json:"storeAssociates,omitempty" bson:"storeAssociates,omitempty"`
	Operations             *[]primitive.ObjectID      `json:"operations,omitempty" bson:"operations,omitempty"`
	StorePhoneNumber       string                     `json:"storePhoneNumber" bson:"storePhoneNumber"`
	DistrictId             *primitive.ObjectID        `json:"districtId,omitempty" bson:"districtId,omitempty"`
	IsDeleted              bool                       `json:"isDeleted" bson:"isDeleted"`
	StoreEmail             string                     `json:"storeEmail" bson:"storeEmail"`
	StoreAddress           Address                    `json:"businessAddress" bson:"businessAddress"`
	BusinessName           string                     `json:"businessName" bson:"businessName"`
	DbaName                string                     `json:"dbaName" bson:"dbaName"`
	StoreWhatsAppNumber    string                     `json:"storeWhatsAppNumber" bson:"storeWhatsAppNumber"`
	CreatedAt              time.Time                  `json:"createdAt" bson:"createdAt"`
	UpdatedAt              time.Time                  `json:"updatedAt" bson:"updatedAt"`
}

type VeryMasterAgentStoreEntity struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
}

type VeryDealerStoreEntity struct {
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Id        primitive.ObjectID `json:"id" bson:"id"`
}
