package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type DealersRes struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type GetDealersRes struct {
	Status     bool              `json:"status"`
	Message    string            `json:"message"`
	DealersRes []DealersRes `json:"data"`
}
