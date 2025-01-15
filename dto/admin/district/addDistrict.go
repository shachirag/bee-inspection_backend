package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddDistrictReqDto struct {
	Name               string               `json:"name" bson:"name"`
	DealerId           string               `json:"dealerId" bson:"dealerId"`
	StoreIds           []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictManagerIds []string             `json:"districtManagerIds" bson:"districtManagerIds"`
}

type AddDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
