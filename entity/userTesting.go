package entity

import (
	"time"
)

type UserEntityTesting struct {
	Id               string             `json:"id" bson:"_id"`
	FirstName        string             `json:"firstName" bson:"firstName"`
	LastName         string             `json:"lastName" bson:"lastName"`
	Email            string             `json:"email" bson:"email"`
	Image            string             `json:"image" bson:"image"`
	Number           string             `json:"number" bson:"number"`
	Role             string             `json:"role" bson:"role"`
	Password         string             `json:"password" bson:"password"`
	Position         *string            `json:"position,omitempty" bson:"position,omitempty"`
	PostionShortName *string            `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	StoreName        *string            `json:"storeName,omitempty" bson:"storeName,omitempty"`
	ZipCode          *string            `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId            *string            `json:"tspId,omitempty" bson:"tspId,omitempty"`
	CreatedAt        time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time          `json:"updatedAt" bson:"updatedAt"`
	Permissions      PermissionsTesting `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string           `json:"salesPermissions,omitempty" bson:"salesPermissions,omitempty"`
}

type PermissionsTesting struct {
	IncidentExport string            `json:"incidentExport" bson:"incidentExport"`
	Calculator     CalculatorTesting `json:"calculator" bson:"calculator"`
}

type CalculatorTesting struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type SheetsDataTesting struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
