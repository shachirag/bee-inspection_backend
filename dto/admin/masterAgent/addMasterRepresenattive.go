package masterAgent

type AddMasterAgentRepReqDto struct {
	RepName       string `json:"repName" bson:"repName"`
	RepMobile     string `json:"repMobile" bson:"repMobile"`
	RepPosition   string `json:"repPosition" bson:"repPosition"`
	MasterAgentId string `json:"masterAgentId" bson:"masterAgentId"`
}

type AddMasterAgentRepResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
