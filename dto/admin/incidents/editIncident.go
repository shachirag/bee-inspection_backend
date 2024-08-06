package incident

type UpdateIncidentReqDto struct {
	Brand            string `json:"brand" bson:"brand"`
	Number           string `json:"number" bson:"number"`
	Type             string `json:"type" bson:"type"`
	Esn              string `json:"esn" bson:"esn"`
	Sim              string `json:"sim" bson:"sim"`
	LongDescription  string `json:"longDescription" bson:"longDescription"`
	ShortDescription string `json:"shortDescription" bson:"shortDescription"`
}

type UpdateIncidentResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}

type ExportIncidentResDto struct {
	Status       bool   `json:"status" bson:"status"`
	Message      string `json:"message" bson:"message"`
	ExportedFile string `json:"exportedFile" bson:"exportedFile"`
}
