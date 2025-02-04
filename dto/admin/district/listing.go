package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictListingRes struct {
	Id               primitive.ObjectID `json:"id" bson:"id"`
	Name             string             `json:"name" bson:"name"`
	Dealer           Dealer             `json:"dealer" bson:"dealer"`
	Stores           []Stores           `json:"stores" bson:"stores"`
	DistrictManagers []DistrictManagers `json:"districtManagers" bson:"districtManagers"`
}

type Dealer struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type Stores struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type DistrictManagers struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type DistrictListingResDto struct {
	Status             bool                 `json:"status"`
	Message            string               `json:"message"`
	DistrictListingRes []DistrictListingRes `json:"data"`
}
