package entity

import (
	"time"
)

type UserEntity struct {
	Id               string      `json:"id" bson:"_id"`
	FirstName        string      `json:"firstName" bson:"firstName"`
	LastName         string      `json:"lastName" bson:"lastName"`
	Password         string      `json:"password" bson:"password"`
	PinNumber        *string     `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Email            string      `json:"email" bson:"email"`
	Number           string      `json:"number" bson:"number"`
	ZipCode          *string     `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	Image            string      `json:"image" bson:"image"`
	Role             string      `json:"role" bson:"role"`
	Position         *string     `json:"position,omitempty" bson:"position,omitempty"`
	PostionShortName *string     `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Store            *Store      `json:"store,omitempty" bson:"store,omitempty"`
	CreatedAt        time.Time   `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt" bson:"updatedAt"`
	Permissions      Permissions `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string    `json:"salesPermissions" bson:"salesPermissions"`
	Address          Address     `json:"address" bson:"address"`
	MainStoreTspId   *string     `json:"mainStoreTspId,omitempty" bson:"mainStoreTspId,omitempty"`
}

type OldUserEntity struct {
	Id               string      `json:"id" bson:"_id"`
	FirstName        string      `json:"firstName" bson:"firstName"`
	LastName         string      `json:"lastName" bson:"lastName"`
	Password         string      `json:"password" bson:"password"`
	PinNumber        *string     `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Email            string      `json:"email" bson:"email"`
	Number           string      `json:"number" bson:"number"`
	ZipCode          *string     `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	Image            string      `json:"image" bson:"image"`
	Role             string      `json:"role" bson:"role"`
	Position         *string     `json:"position,omitempty" bson:"position,omitempty"`
	PostionShortName *string     `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Store            *Store      `json:"store,omitempty" bson:"store,omitempty"`
	CreatedAt        time.Time   `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt" bson:"updatedAt"`
	Permissions      Permissions `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string    `json:"salesPermissions" bson:"salesPermissions"`
	Address          Address     `json:"address" bson:"address"`
}

type Store struct {
	TspId                []string `json:"tspId,omitempty" bson:"tspId,omitempty"`
	AssignTsp            string   `json:"assignTsp" bson:"assignTsp"`
	ManageMultipleStores bool     `json:"manageMultipleStores" bson:"manageMultipleStores"`
}

type Permissions struct {
	IncidentExport string     `json:"incidentExport" bson:"incidentExport"`
	Calculator     Calculator `json:"calculator" bson:"calculator"`
}

type Calculator struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
