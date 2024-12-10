package websiteUsers

type AddUserReqDto struct {
	IncidentExport string `json:"incidentExport" form:"incidentExport"`
	Calculator     string `json:"calculator" form:"calculator"`
	// SheetNumber       string       `json:"sheetNumber" form:"sheetNumber"`
	// SheetIds          *[]string    `json:"sheetIds" form:"sheetIds"`
	FirstName         string   `json:"firstName" form:"firstName"`
	LastName          string   `json:"lastName" form:"lastName"`
	Email             string   `json:"email" form:"email"`
	Number            string   `json:"phoneNumber" form:"phoneNumber"`
	Position          *string  `json:"position" form:"position"`
	PositionShortName *string `json:"positionShortName" form:"positionShortName"`
	SalesPermissions  []string `json:"salesPermissions" form:"salesPermissions"`
	StoreName         *string  `json:"storeName" form:"storeName"`
	ZipCode           *string  `json:"storeZipCode" form:"storeZipCode"`
	TspId             *string  `json:"tspId" form:"tspId"`
	Sheets            string   `json:"sheets" form:"sheets"`
}

type SheetsReqDto struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}

type AddUserResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
