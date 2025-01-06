package customerAuth

type (
	CustomerReqDto struct {
		Email       string `json:"email" bson:"email"`
		PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	}
	SignupResponseDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)

type SignupVerifyOtpReqDto struct {
	FirstName         string  `json:"firstName" bson:"firstName"`
	LastName          string  `json:"lastName" bson:"lastName"`
	Password          string  `json:"password" bson:"password"`
	ZipCode           *string `json:"storeZipCode,omitempty" bson:"storeZipCode,omitempty"`
	Email             string  `json:"email" bson:"email"`
	Number            string  `json:"phoneNumber" bson:"phoneNumber"`
	Mobile            string  `json:"mobile" bson:"mobile"`
	Role              string  `json:"role" bson:"role"`
	Postion           *string `json:"dealer,omitempty" bson:"dealer,omitempty"`
	PositionShortName *string `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	TspId             *int64  `json:"tspId,omitempty" bson:"tspId,omitempty"`
	
	EnteredOTP        string  `json:"otp" bson:"otp"`
	OfficeAddress     Address `json:"officeAddress" bson:"officeAddress"`
}

type AddStoreReqDto struct {
	// StoreName    string    `json:"storeName" bson:"storeName"`
	TspId        int64   `json:"tspId" bson:"tspId"`
	BusinessName string  `json:"businessName" bson:"businessName"`
	DbaName      string  `json:"dbaName" bson:"dbaName"`
	MasterAgent  string  `json:"masterAgent" bson:"masterAgent"`
	Address      Address `json:"address" bson:"address"`
	LandLine     int64   `json:"landline" bson:"landline"`
	WhatsApp     int64   `json:"whatsApp" bson:"whatsApp"`
	Email        string  `json:"email" bson:"email"`
	// StoreName    string    `json:"storeName" bson:"storeName"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type SignupVerifyOtpResDto struct {
	Status   bool           `json:"status"`
	Message  string         `json:"message"`
	Token    string         `json:"token"`
	Customer CustomerResDto `json:"data"`
}

type AddStoreResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
