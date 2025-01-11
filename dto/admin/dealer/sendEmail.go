package dealer

type SendEmailDealerReqDto struct {
	Email string `json:"email" bson:"email"`
	Role  string `json:"role" bson:"role"`
}

type SendEmailDealerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
