package home

type ExportInspectionResDto struct {
	Status       bool   `json:"status" bson:"status"`
	Message      string `json:"message" bson:"message"`
	ExportedFile string `json:"exportedFile" bson:"exportedFile"`
}
