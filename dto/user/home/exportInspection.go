package home

type ExportInspectionResDto struct {
	Status        bool     `json:"status" bson:"status"`
	Message       string   `json:"message" bson:"message"`
	ExportedFiles []string `json:"exportedFiles" bson:"exportedFiles"`
}
