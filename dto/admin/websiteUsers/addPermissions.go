package websiteUsers

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddPermissionReqDto struct {
	SalesPermissions []string `json:"salesPermissions" form:"salesPermissions"`
	IncidentExport   string   `json:"incidentExport" form:"incidentExport"`
	Calculator       string   `json:"calculator" form:"calculator"`
	// SheetNumber       string    `json:"sheetNumber" form:"sheetNumber"`
	// SheetIds          *[]string `json:"sheetIds" form:"sheetIds"`
	FirstName         string              `json:"firstName" form:"firstName"`
	LastName          string              `json:"lastName" form:"lastName"`
	Email             string              `json:"email" form:"email"`
	Number            string              `json:"phoneNumber" form:"phoneNumber"`
	Position          *string             `json:"position" form:"position"`
	PositionShortName *string             `json:"positionShortName" form:"positionShortName"`
	StoreId           *primitive.ObjectID `json:"storeId" form:"storeId"`
	ZipCode           *string             `json:"storeZipCode" form:"storeZipCode"`
	TspId             *int64              `json:"tspId" form:"tspId"`
	OldImageUrl       string              `json:"oldImageUrl" form:"oldImageUrl"`
	Sheets            string              `json:"sheets" form:"sheets"`
}

type AddPermissionResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
