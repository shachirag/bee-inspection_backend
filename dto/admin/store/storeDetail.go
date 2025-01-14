package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type StoreDetailRes struct {
	Id               primitive.ObjectID `json:"id" bson:"id"`
	BusinessName     string             `json:"businessName" bson:"businessName"`
	Dba              string             `json:"dba" bson:"dba"`
	StorePhoneNumber string             `json:"storePhoneNumber" bson:"storePhoneNumber"`
	Whatsapp         string             `json:"whatsapp" bson:"whatsapp"`
	Address          Address            `json:"address" bson:"address"`
	TspId            int64              `json:"tspId" bson:"tspId"`
	Email            string             `json:"email" bson:"email"`
	Dealer           Dealer             `json:"dealer" bson:"dealer"`
	MasterAgent      MasterAgent        `json:"masterAgent" bson:"masterAgent"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type StoreDetailResDto struct {
	Status         bool           `json:"status"`
	Message        string         `json:"message"`
	StoreDetailRes StoreDetailRes `json:"data"`
}
