package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddDistrictReqDto struct {
	Name               string               `json:"name" bson:"name"`
	DealerId           primitive.ObjectID   `json:"dealerId" bson:"dealerId"`
	StoreIds           []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictManagerIds []primitive.ObjectID `json:"districtManagerIds" bson:"districtManagerIds"`
}

type AddDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
