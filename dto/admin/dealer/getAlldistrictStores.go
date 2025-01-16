package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictStoresRes struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Name   string             `json:"name" bson:"name"`
	Stores []DistrictStores   `json:"stores" bson:"stores"`
}

type DistrictStores struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type DistrictStoresResDto struct {
	Status            bool                `json:"status"`
	Message           string              `json:"message"`
	DistrictStoresRes []DistrictStoresRes `json:"data"`
}
