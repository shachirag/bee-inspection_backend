package customerAuth

type UpdateCustomerReqDto struct {
	FirstName         string  `json:"firstName" bson:"firstName"`
	LastName          string  `json:"lastName" bson:"lastName"`
	Number            string  `json:"number" bson:"number"`
	Position          *string `json:"position" bson:"position"`
	PositionShortName *string `json:"positionShortName" bson:"positionShortName"`
	StoreName         *string `json:"storeName" bson:"storeName"`
	ZipCode           *string `json:"zipCode" bson:"zipCode"`
	TspId             *string `json:"tspId" bson:"tspId"`
	OldImageUrl       string  `json:"oldImageUrl" bson:"oldImageUrl"`
}

type UpdateCustomerResDto struct {
	Status   bool            `json:"status"`
	Message  string          `json:"message"`
	Customer *CustomerResDto `json:"data"`
}
