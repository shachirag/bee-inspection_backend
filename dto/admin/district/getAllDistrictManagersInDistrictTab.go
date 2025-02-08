package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictManagersRes struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
}

type GetDistrictManagersRes struct {
	Status              bool                  `json:"status"`
	Message             string                `json:"message"`
	DistrictManagersRes []DistrictManagersRes `json:"data"`
}
