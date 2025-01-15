package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DealerEntity struct {
	Id               string       `json:"id" bson:"_id"`
	FirstName        string       `json:"firstName" bson:"firstName"`
	LastName         string       `json:"lastName" bson:"lastName"`
	Password         string       `json:"password" bson:"password"`
	PinNumber        *string      `json:"pinNumber" bson:"pinNumber"`
	Email            string       `json:"email" bson:"email"`
	IsDeleted        bool         `json:"isDeleted" bson:"isDeleted"`
	Number           string       `json:"number" bson:"number"`
	NotesToAdmin     *string      `json:"notesToAdmin" bson:"notesToAdmin"`
	ZipCode          *string      `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	Image            string       `json:"image" bson:"image"`
	IsRegistered     bool         `json:"isRegistered" bson:"isRegistered"`
	PositionShortName *string      `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Store            *StoreDealer `json:"store,omitempty" bson:"store,omitempty"`
	Permissions      Permissions  `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string     `json:"salesPermissions" bson:"salesPermissions"`
	Address          Address      `json:"address" bson:"address"`
	AcceptedBy       *AcceptedBy  `json:"acceptedBy,omitempty" bson:"acceptedBy,omitempty"`
	RejectedBy       *RejectedBy  `json:"rejectedBy,omitempty" bson:"rejectedBy,omitempty"`
	TspId            *int64       `json:"tspId,omitempty" bson:"tspId,omitempty"`
	CreatedAt        time.Time    `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time    `json:"updatedAt" bson:"updatedAt"`
}

type AcceptedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type RejectedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type StoreDealer struct {
	ManageMultipleStores bool                 `json:"manageMultipleStores" bson:"manageMultipleStores"`
	StoreIds             []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
}
