package websiteUsers

type AddUserReqDto struct {
	IncidentExport string `json:"incidentExport" form:"incidentExport"`
	Calculator     string `json:"calculator" form:"calculator"`
	// SheetNumber       string       `json:"sheetNumber" form:"sheetNumber"`
	// SheetIds          *[]string    `json:"sheetIds" form:"sheetIds"`
	FirstName         string        `json:"firstName" form:"firstName"`
	LastName          string        `json:"lastName" form:"lastName"`
	Email             string        `json:"email" form:"email"`
	Number            string        `json:"phoneNumber" form:"phoneNumber"`
	Position          *string       `json:"position" form:"position"`
	PositionShortName *string       `json:"positionShortName" form:"positionShortName"`
	StoreName         *string       `json:"storeName" form:"storeName"`
	ZipCode           *string       `json:"storeZipCode" form:"storeZipCode"`
	TspId             *string       `json:"tspId" form:"tspId"`
	Sheets            *[]SheetsData `json:"sheets" form:"sheets"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetIds    string `json:"sheetIds" bson:"sheetIds"`
}

type AddUserResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
