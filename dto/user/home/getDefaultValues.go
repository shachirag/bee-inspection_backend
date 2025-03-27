package home

import "go.mongodb.org/mongo-driver/bson/primitive"

type DefaultValueRes struct {
	Id                 primitive.ObjectID `json:"id" bson:"id"`
	ApairyName         string             `json:"apairyName" bson:"apairyName"`
	BeekeeperInspector string             `json:"beekeeperInspector" bson:"beekeeperInspector"`
	HiveIdentifier     string             `json:"hiveIdentifier" bson:"hiveIdentifier"`
	RegistrationNumber string             `json:"registrationNumber" bson:"registrationNumber"`
}

type GetDefaultValueResDto struct {
	Status  bool             `json:"status"`
	Message string           `json:"message"`
	Data    *DefaultValueRes `json:"data"`
}
