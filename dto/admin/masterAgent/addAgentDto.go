package masterAgent

type AddMasterAgentDto struct {
	Name           string           `json:"name" bson:"name"`
	OfficeAddress  string           `json:"officeAddress" bson:"officeAddress"`
	LandLine       string           `json:"landLine" bson:"landLine"`
	WhatsApp       string           `json:"whatsApp" bson:"whatsApp"`
	Email          string           `json:"email" bson:"email"`
	MasterAgentRep []MasterAgentRep `json:"masterAgentRep" bson:"masterAgentRep"`
	TspId          int64            `json:"tspId" bson:"tspId"`
}

type MasterAgentRep struct {
	RepName     string `json:"repName" bson:"repName"`
	RepMobile   string `json:"repMobile" bson:"repMobile"`
	RepPosition string `json:"repPosition" bson:"repPositions"`
}

type MasterAgentResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
