package userAuth

type EditUserReqDto struct {
	UserName string `json:"userName" bson:"userName"`
}

type AddUserReqDto struct {
	UserName   string `json:"userName" bson:"userName"`
	Email      string `json:"email" bson:"email"`
	Password   string `json:"password" bson:"password"`
	EnteredOTP string `json:"otp" bson:"otp"`
}

type UpdateUserImageReqDto struct {
	OldImage   string `json:"oldImage" bson:"oldImage"`
}
