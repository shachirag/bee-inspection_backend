package sales

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSalesPaginationRes struct {
	Status  bool                    `json:"status"`
	Message string                  `json:"message"`
	Data    SalesPaginationResponse `json:"data"`
}

type SalesPaginationResponse struct {
	Total       int           `json:"total"`
	PerPage     int           `json:"perPage"`
	CurrentPage int           `json:"currentPage"`
	TotalPages  int           `json:"totalPages"`
	SalesRes    []GetSalesRes `json:"sales"`
}

type GetSalesRes struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	Type          string             `json:"type" bson:"type"`
	SaleId        string             `json:"saleId" bson:"saleId"`
	VpOrderNumber string             `json:"vpOrderNumber" bson:"vpOrderNumber"`
	TspId         *string            `json:"tspId" bson:"tspId"`
	Store         *Store             `json:"store" bson:"store"`
	RepName       string             `json:"repName" bson:"repName"`
	RepId         string             `json:"repId" bson:"repId"`
	DateTime      time.Time          `json:"dateTime" bson:"dateTime"`
	Number        string             `json:"number" bson:"number"`
	ModelSku      string             `json:"modelSku" bson:"modelSku"`
	Imei          string             `json:"imei" bson:"imei"`
	Sim           string             `json:"sim" bson:"sim"`
	IdVerified    bool               `json:"idVerified" bson:"idVerified"`
	AutoPay       bool               `json:"autoPay" bson:"autoPay"`
	Carrier       string             `json:"carrier" bson:"carrier"`
	Port          string             `json:"port" bson:"port"`
	Line          string             `json:"line" bson:"line"`
	Plan          string             `json:"plan" bson:"plan"`
	PlanValue     float64            `json:"planValue" bson:"planValue"`
	FirstPayment  float64            `json:"firstPayment" bson:"firstPayment"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}
