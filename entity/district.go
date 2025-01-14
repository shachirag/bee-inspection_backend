package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DistrictEntity struct {
	Id                 primitive.ObjectID   `json:"id" bson:"_id"`
	Name               string               `json:"name" bson:"name"`
	DealerId           primitive.ObjectID   `json:"dealerId" bson:"dealerId"`
	StoreIds           []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictManagerIds []primitive.ObjectID `json:"districtManagerIds" bson:"districtManagerIds"`
	IsDeleted          bool                 `json:"isDeleted" bson:"isDeleted"`
	CreatedAt          time.Time            `json:"createdAt" bson:"createdAt"`
	UpdatedAt          time.Time            `json:"updatedAt" bson:"updatedAt"`
}
