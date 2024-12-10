package entity

import (
	"time"
)

type CustomerEntity struct {
	Id               string      `json:"id" bson:"_id"`
	FirstName        string      `json:"firstName" bson:"firstName"`
	LastName         string      `json:"lastName" bson:"lastName"`
	Email            string      `json:"email" bson:"email"`
	Image            string      `json:"image" bson:"image"`
	Number           string      `json:"number" bson:"number"`
	Role             string      `json:"role" bson:"role"`
	Password         string      `json:"password" bson:"password"`
	Position         *string     `json:"position,omitempty" bson:"position,omitempty"`
	PostionShortName *string     `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	StoreName        *string     `json:"storeName,omitempty" bson:"storeName,omitempty"`
	ZipCode          *string     `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId            *string     `json:"tspId,omitempty" bson:"tspId,omitempty"`
	CreatedAt        time.Time   `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt" bson:"updatedAt"`
	Permissions      Permissions `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string    `json:"salesPermissions,omitempty" bson:"salesPermissions,omitempty"`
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

func TransformCalculatorData(oldCalculator Calculators) Calculator {
	var sheetsData []SheetsData

	if oldCalculator.SheetIds != nil {
		for _, sheetId := range *oldCalculator.SheetIds {
			sheetsData = append(sheetsData, SheetsData{
				SheetNumber: oldCalculator.SheetNumber,
				SheetId:     sheetId,
			})
		}
	}

	return Calculator{
		Calculator: oldCalculator.Calculator,
		Sheets:     &sheetsData,
	}
}
