package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NewUserEntity struct {
	Id                string      `json:"id" bson:"_id"`
	FirstName         string      `json:"firstName" bson:"firstName"`
	LastName          string      `json:"lastName" bson:"lastName"`
	Email             string      `json:"email" bson:"email"`
	Image             string      `json:"image" bson:"image"`
	Number            string      `json:"number" bson:"number"`
	Status            string      `json:"status" bson:"status"`
	IsDeleted         bool        `json:"isDeleted" bson:"isDeleted"`
	IsRegistered      string      `json:"isRegistered" bson:"isRegistered"`
	Role              string      `json:"role" bson:"role"`
	AcceptedBy        *AcceptedBy `json:"acceptedBy,omitempty" bson:"acceptedBy,omitempty"`
	RejectedBy        *RejectedBy `json:"rejectedBy,omitempty" bson:"rejectedBy,omitempty"`
	Password          string      `json:"password" bson:"password"`
	Position          *string     `json:"position,omitempty" bson:"position,omitempty"`
	PositionShortName *string     `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	PinNumber         *string     `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	BusinessAddress   *Address    `json:"businessAddress,omitempty" bson:"businessAddress,omitempty"`
	// BusinessName      *string           `json:"businessName,omitempty" bson:"businessName,omitempty"`
	NotesToAdmin     *string           `json:"notesToAdmin,omitempty" bson:"notesToAdmin,omitempty"`
	StoreInformation *StoreInformation `json:"store,omitempty" bson:"store,omitempty"`
	CreatedAt        time.Time         `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time         `json:"updatedAt" bson:"updatedAt"`
	Permissions      Permissions       `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string          `json:"salesPermissions" bson:"salesPermissions"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type StoreInformation struct {
	ManageMultipleStores      *bool                `json:"manageMultipleStores,omitempty" bson:"manageMultipleStores,omitempty"`
	AssociateMultipleStores   *bool                `json:"associateMultipleStores,omitempty" bson:"associateMultipleStores,omitempty"`
	OperateWithMultilpeStores *bool                `json:"operateWithMultilpeStores,omitempty" bson:"operateWithMultilpeStores,omitempty"`
	StoreIds                  []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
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
