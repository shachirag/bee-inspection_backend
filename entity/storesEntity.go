package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StoreEntity struct {
	Id                     primitive.ObjectID     `json:"id" bson:"_id"`
	TwsNumber              string                 `json:"twsNumber" bson:"twsNumber"`
	TspId                  int64                  `json:"tspId" bson:"tspId"`
	OwnerTwtNumber         string                 `json:"ownerTwtNumber" bson:"ownerTwtNumber"`
	DmTwtNumber            string                 `json:"dmTwtNumber" bson:"dmTwtNumber"`
	Dealer                 DealerStoreEntity      `json:"dealer" bson:"dealer"`
	IsDeleted              bool                   `json:"isDeleted" bson:"isDeleted"`
	ContactNumber          string                 `json:"contactNumber" bson:"contactNumber"`
	BusinessAddress        Address                `json:"businessAddress" bson:"businessAddress"`
	BusinessName           string                 `json:"businessName" bson:"businessName"`
	Email                  string                 `json:"email" bson:"email"`
	MasterAgent            MasterAgentStoreEntity `json:"masterAgent" bson:"masterAgent"`
	DistrictManagers       *[]string              `json:"districtManagers" bson:"districtManagers"`
	StoreManagers          *[]string              `json:"storeManagers" bson:"storeManagers"`
	StoreAssociateManagers *[]string              `json:"storeAssociateManagers" bson:"storeAssociateManagers"`
	StoreAssociate         *[]string              `json:"storeAssociate" bson:"storeAssociate"`
	Operations             *[]string              `json:"operations" bson:"operations"`
	MaTwt                  string                 `json:"maTwt" bson:"maTwt"`
	StorePhoneNumber       string                 `json:"storePhoneNumber" bson:"storePhoneNumber"`
	DistrictId             primitive.ObjectID     `json:"districtId" bson:"districtId"`
	WhatsApp               string                 `json:"whatsApp" bson:"whatsApp"`
	StaticIp               string                 `json:"staticIp" bson:"staticIp"`
	DbaName                string                 `json:"dbaName" bson:"dbaName"`
	LandLine               int64                  `json:"landline" bson:"landline"`
	StoreName              string                 `json:"storeName" bson:"storeName"`
	CreatedAt              time.Time              `json:"createdAt" bson:"createdAt"`
	UpdatedAt              time.Time              `json:"updatedAt" bson:"updatedAt"`
}

type MasterAgentStoreEntity struct {
	Id   string `json:"id" bson:"id"`
	Name string `json:"name" bson:"name"`
}

type DealerStoreEntity struct {
	Name string `json:"name" bson:"name"`
	Id   string `json:"id" bson:"id"`
}

type VeryNewStoreEntity struct {
	Id                     primitive.ObjectID         `json:"id" bson:"_id"`
	TwsNumber              string                     `json:"twsNumber" bson:"twsNumber"`
	TspId                  int64                      `json:"tspId" bson:"tspId"`
	Dealer                 VeryDealerStoreEntity      `json:"dealer" bson:"dealer"`
	MasterAgent            VeryMasterAgentStoreEntity `json:"masterAgent" bson:"masterAgent"`
	DistrictManagers       *[]primitive.ObjectID      `json:"districtManagers" bson:"districtManagers"`
	StoreManagers          *[]primitive.ObjectID      `json:"storeManagers" bson:"storeManagers"`
	StoreAssistantManagers *[]primitive.ObjectID      `json:"storeAssistantManagers" bson:"storeAssistantManagers"`
	StoreAssociates        *[]primitive.ObjectID      `json:"storeAssociates" bson:"storeAssociates"`
	Operations             *[]primitive.ObjectID      `json:"operations" bson:"operations"`
	StorePhoneNumber       string                     `json:"storePhoneNumber" bson:"storePhoneNumber"`
	DistrictId             *string                    `json:"districtId" bson:"districtId"`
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
