package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StoreEntity struct {
	Id               primitive.ObjectID     `json:"id" bson:"_id"`
	TwsNumber        string                 `json:"twsNumber" bson:"twsNumber"`
	TspId            int64                  `json:"tspId" bson:"tspId"`
	OwnerTwtNumber   string                 `json:"ownerTwtNumber" bson:"ownerTwtNumber"`
	DmTwtNumber      string                 `json:"dmTwtNumber" bson:"dmTwtNumber"`
	Dealer           DealerStoreEntity      `json:"dealer" bson:"dealer"`
	ContactNumber    string                 `json:"contactNumber" bson:"contactNumber"`
	BusinessAddress  Address                `json:"businessAddress" bson:"businessAddress"`
	BusinessName     string                 `json:"businessName" bson:"businessName"`
	Email            string                 `json:"email" bson:"email"`
	MasterAgent      MasterAgentStoreEntity `json:"masterAgent" bson:"masterAgent"`
	MaTwt            string                 `json:"maTwt" bson:"maTwt"`
	StorePhoneNumber string                 `json:"storePhoneNumber" bson:"storePhoneNumber"`
	WhatsApp         string                 `json:"whatsApp" bson:"whatsApp"`
	StaticIp         string                 `json:"staticIp" bson:"staticIp"`
	DbaName          string                 `json:"dbaName" bson:"dbaName"`
	LandLine         int64                  `json:"landline" bson:"landline"`
	StoreName        string                 `json:"storeName" bson:"storeName"`
	CreatedAt        time.Time              `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time              `json:"updatedAt" bson:"updatedAt"`
}

type MasterAgentStoreEntity struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type DealerStoreEntity struct {
	Name string             `json:"name" bson:"name"`
	Id   primitive.ObjectID `json:"id" bson:"id"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}
