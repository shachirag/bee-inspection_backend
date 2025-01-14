package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type MasterAgentsRes struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type GetMasterAgentsRes struct {
	Status          bool              `json:"status"`
	Message         string            `json:"message"`
	MasterAgentsRes []MasterAgentsRes `json:"data"`
}
