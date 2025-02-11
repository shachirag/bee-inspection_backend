package home

type AddDefaultValueReqDto struct {
	ApairyName         string `json:"apairyName" bson:"apairyName"`
	BeekeeperInspector string `json:"beekeeperInspector" bson:"beekeeperInspector"`
	HiveIdentifier     string `json:"hiveIdentifier" bson:"hiveIdentifier"`
	RegistrationNumber string `json:"registrationNumber" bson:"registrationNumber"`
}

type AddDefaultValueResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
