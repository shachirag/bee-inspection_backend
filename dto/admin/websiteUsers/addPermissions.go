package websiteUsers

type AddPermissionReqDto struct {
	IncidentExport    string    `json:"incidentExport"`
	Calculator        string    `json:"calculator"`
	SheetNumber       string    `json:"sheetNumber"`
	SheetIds          *[]string `json:"sheetIds"`
	FirstName         string    `json:"firstName" bson:"firstName"`
	LastName          string    `json:"lastName" bson:"lastName"`
	Email             string    `json:"email" bson:"email"`
	Number            string    `json:"number" bson:"number"`
	Role              string    `json:"role" bson:"role"`
	Position          *string   `json:"position" bson:"position"`
	PositionShortName *string   `json:"positionShortName" bson:"positionShortName"`
	StoreName         *string   `json:"storeName" bson:"storeName"`
	ZipCode           *string   `json:"zipCode" bson:"zipCode"`
	TspId             *string   `json:"tspId" bson:"tspId"`
	OldImageUrl       string    `json:"oldImageUrl" bson:"oldImageUrl"`
}

type AddPermissionResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
