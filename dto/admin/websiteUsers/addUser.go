package websiteUsers

type AddUserReqDto struct {
	IncidentExport    string    `json:"incidentExport"`
	Calculator        string    `json:"calculator"`
	SheetNumber       string    `json:"sheetNumber"`
	SheetIds          *[]string `json:"sheetIds"`
	FirstName         string    `json:"firstName" bson:"firstName"`
	LastName          string    `json:"lastName" bson:"lastName"`
	Email             string    `json:"email" bson:"email"`
	Number            string    `json:"phoneNumber" bson:"phoneNumber"`
	Role              string    `json:"role" bson:"role"`
	Postion           *string   `json:"dealer,omitempty" bson:"dealer,omitempty"`
	PositionShortName *string   `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	StoreName         *string   `json:"storeName,omitempty" bson:"storeName,omitempty"`
	ZipCode           *string   `json:"storeZipCode,omitempty" bson:"storeZipCode,omitempty"`
	TspId             *string   `json:"tspId,omitempty" bson:"tspId,omitempty"`
}

type AddUserResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
