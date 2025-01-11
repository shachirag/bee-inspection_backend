package masterAgent

type SendEmailMasterAgentReqDto struct {
	Email string `json:"email" bson:"email"`
	Role  string `json:"role" bson:"role"`
}

type SendEmailMasterAgentResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
