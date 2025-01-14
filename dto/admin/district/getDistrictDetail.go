package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictDetailRes struct {
	Id               primitive.ObjectID `json:"id" bson:"id"`
	Name             string             `json:"name" bson:"name"`
	Dealer           Dealer             `json:"dealer" bson:"dealer"`
	Stores           []Stores           `json:"stores" bson:"stores"`
	DistrictManagers []DistrictManagers `json:"districtManagers" bson:"districtManagers"`
}

type DistrictDetailResDto struct {
	Status            bool                `json:"status"`
	Message           string              `json:"message"`
	DistrictDetailRes DistrictDetailRes `json:"data"`
}
