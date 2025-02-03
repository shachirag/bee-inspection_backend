package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DistrictEntity struct {
	Id                 primitive.ObjectID   `json:"id" bson:"_id"`
	Name               string               `json:"name" bson:"name"`
	DealerId           string               `json:"dealerId" bson:"dealerId"`
	StoreIds           []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictManagerIds []string             `json:"districtManagerIds" bson:"districtManagerIds"`
	IsDeleted          bool                 `json:"isDeleted" bson:"isDeleted"`
	CreatedBy          CreatedBy            `json:"createdBy" bson:"createdBy"`
	CreatedAt          time.Time            `json:"createdAt" bson:"createdAt"`
	UpdatedAt          time.Time            `json:"updatedAt" bson:"updatedAt"`
}

type CreatedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Type string             `json:"type" bson:"type"`
}
