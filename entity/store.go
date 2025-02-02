package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NewStoreEntity struct {
	Id                     primitive.ObjectID `json:"id" bson:"_id"`
	TspId                  int64              `json:"tspId" bson:"tspId"`
	BusinessName           string             `json:"businessName" bson:"businessName"`
	DbaName                string             `json:"dbaName" bson:"dbaName"`
	MasterAgent            string             `json:"masterAgent" bson:"masterAgent"`
	Address                Address            `json:"address" bson:"address"`
	LandLine               int64              `json:"landline" bson:"landline"`
	WhatsApp               int64              `json:"whatsApp" bson:"whatsApp"`
	Email                  string             `json:"email" bson:"email"`
	DistrictManagers       *[]string          `json:"districtManagers" bson:"districtManagers"`
	StoreManagers          *[]string          `json:"storeManagers" bson:"storeManagers"`
	StoreAssociateManagers *[]string          `json:"storeAssociateManagers" bson:"storeAssociateManagers"`
	StoreAssociate         *[]string          `json:"storeAssociate" bson:"storeAssociate"`
	Operations             *[]string          `json:"operations" bson:"operations"`
	StoreName              string             `json:"storeName" bson:"storeName"`
	CreatedAt              time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt              time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type NewAddress struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}


