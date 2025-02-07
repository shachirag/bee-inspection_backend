package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DeleteDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EditDistrictReqDto struct {
	Name       string             `json:"name"`
	Districtid primitive.ObjectID `json:"districtid"`
}

type EditDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
