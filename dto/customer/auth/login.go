package customerAuth

import "go.mongodb.org/mongo-driver/bson/primitive"

type LoginCustomerReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type LoginCustomerResDto struct {
	Status   bool            `json:"status"`
	Message  string          `json:"message"`
	Customer *CustomerResDto `json:"data"`
	Token    string          `json:"token"`
}

type CustomerResDto struct {
	Id                string        `json:"id" bson:"_id"`
	FirstName         string        `json:"firstName" bson:"firstName"`
	LastName          string        `json:"lastName" bson:"lastName"`
	Email             string        `json:"email" bson:"email"`
	Image             string        `json:"image" bson:"image"`
	Number            string        `json:"number" bson:"number"`
	Role              string        `json:"role" bson:"role"`
	NotesToAdmin      *string       `json:"notesToAdmin,omitempty" bson:"notesToAdmin,omitempty"`
	Position          *string       `json:"position,omitempty" bson:"position,omitempty"`
	PositionShortName *string       `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	StoreAddress      *StoreAddress `json:"storeAddress,omitempty" bson:"storeAddress,omitempty"`
	Permissions       Permissions   `json:"permissions" bson:"permissions"`
	SalesPermissions  []string      `json:"salesPermissions" bson:"salesPermissions"`
}

type StoreAddress struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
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
