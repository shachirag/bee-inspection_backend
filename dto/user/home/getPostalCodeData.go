package home

type PlaceDetailsResDto struct {
	PinCode string `json:"pinCode"`
}

type GetPostalCodeResDto struct {
	Status  bool               `json:"status"`
	Message string             `json:"message"`
	Data    PlaceDetailsResDto `json:"data"`
}

type GetPostalCodeReqReqDto struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}
