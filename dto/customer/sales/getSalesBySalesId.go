package sales

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSalesBySaleIdRes struct {
	Status  bool                    `json:"status"`
	Message string                  `json:"message"`
	Data    []SalesBySaleIdResponse `json:"data"`
}

type SalesBySaleIdResponse struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	Line          string             `json:"line" bson:"line"`
	VpOrderNumber string             `json:"vpOrderNumber" bson:"vpOrderNumber"`
	ModelSku      ModelSku           `json:"modelSku" bson:"modelSku"`
	Imei          string             `json:"imei" bson:"imei"`
	Sim           string             `json:"sim" bson:"sim"`
	IdVerified    bool               `json:"idVerified" bson:"idVerified"`
	AutoPay       bool               `json:"autoPay" bson:"autoPay"`
	Carrier       Carrier            `json:"carrier" bson:"carrier"`
	Port          Port               `json:"port" bson:"port"`
	Plan          Plan               `json:"plan" bson:"plan"`
	Monthly       float64            `json:"monthly" bson:"monthly"`
	Pin           string             `json:"pin" bson:"pin"`
	Notes         string             `json:"notes" bson:"notes"`
	Today         float64            `json:"today" bson:"today"`
}

type Plan struct {
	Id    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	Value float64            `json:"value" bson:"value"`
}

type ModelSku struct {
	Id         primitive.ObjectID `json:"id" bson:"id"`
	CommonName string             `json:"commonName" bson:"commonName"`
}

type Carrier struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type Port struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}
