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
	FirstName         string   `json:"firstName" bson:"firstName"`
	LastName          string   `json:"lastName" bson:"lastName"`
	Email             string   `json:"email" bson:"email"`
	Number            string   `json:"phoneNumber" bson:"phoneNumber"`
	PinNumber         *string  `json:"pinNumber" bson:"pinNumber"`
	Role              string   `json:"role" bson:"role"`
	Postion           *string  `json:"position,omitempty" bson:"position,omitempty"`
	PositionShortName *string  `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	MainTspId         string   `json:"mainTspId" bon:"mainTspId"`
	BusinessAddress   *Address `json:"businessAddress,omitempty" bson:"businessAddress,omitempty"`
	NotesToAdmin      *string  `json:"notesToAdmin,omitempty" bson:"notesToAdmin,omitempty"`
	Password          string   `json:"password" bson:"password"`
	EnteredOTP        string   `json:"otp" bson:"otp"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type AddStoreReqDto struct {
	StoreName string `json:"storeName" bson:"storeName"`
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
	Data    Data   `json:"data"`
}

type Data struct {
	Id        string `json:"id"`
	StoreName string `json:"storeName"`
}
