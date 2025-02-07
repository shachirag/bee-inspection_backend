package subEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VeryNewStoreSubEntity struct {
	TwsNumber           string                        `json:"twsNumber" bson:"twsNumber"`
	TspId               int64                         `json:"tspId" bson:"tspId"`
	StorePhoneNumber    string                        `json:"storePhoneNumber" bson:"storePhoneNumber"`
	StoreEmail          string                        `json:"storeEmail" bson:"storeEmail"`
	Dealer              VeryDealerStoreSubEntity      `json:"dealer" bson:"dealer"`
	MasterAgent         VeryMasterAgentStoreSubEntity `json:"masterAgent" bson:"masterAgent"`
	StoreAddress        Address                       `json:"businessAddress" bson:"businessAddress"`
	BusinessName        string                        `json:"businessName" bson:"businessName"`
	DbaName             string                        `json:"dbaName" bson:"dbaName"`
	StoreWhatsAppNumber string                        `json:"storeWhatsAppNumber" bson:"storeWhatsAppNumber"`
	UpdatedAt           time.Time                     `json:"updatedAt" bson:"updatedAt"`
}

type VeryMasterAgentStoreSubEntity struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
}

type VeryDealerStoreSubEntity struct {
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Id        primitive.ObjectID `json:"id" bson:"id"`
}
