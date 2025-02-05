package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type TabListingRes struct {
	Id             primitive.ObjectID `json:"id" bson:"id"`
	FirstName      string             `json:"firstName" bson:"firstName"`
	LastName       string             `json:"lastName" bson:"lastName"`
	Email          string             `json:"email" bson:"email"`
	MobileNumber   MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	FirstStoreName string             `json:"firstStoreName" bson:"firstStoreName"`
	NumbOfStores   int64              `json:"numbOfStores" bson:"numbOfStores"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type GetTabListingRes struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	DataRes []TabListingRes `json:"data"`
}
