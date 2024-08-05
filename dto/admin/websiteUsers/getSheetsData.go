package websiteUsers

import "time"

type GetSheetsResDto struct {
	Status  bool             `json:"status"`
	Message string           `json:"message"`
	Data    []SheetsResponse `json:"data"`
}

type SheetsResponse struct {
	ModifiedDateTime time.Time `json:"modifiedDateTime" bson:"modifiedDateTime"`
	Name             string    `json:"name" bson:"name"`
	SheetId          string    `json:"sheetId" bson:"sheetId"`
	SheetName        string    `json:"sheetName" bson:"sheetName"`
}
