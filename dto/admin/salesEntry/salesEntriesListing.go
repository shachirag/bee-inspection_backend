package salesentry

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSalesEntiresPaginationRes struct {
	Status  bool                           `json:"status"`
	Message string                         `json:"message"`
	Data    SalesEntiresPaginationResponse `json:"data"`
}

type SalesEntiresPaginationResponse struct {
	Total           int                  `json:"total"`
	PerPage         int                  `json:"perPage"`
	CurrentPage     int                  `json:"currentPage"`
	TotalPages      int                  `json:"totalPages"`
	SalesEntiresRes []GetSalesEntiresRes `json:"salesEntires"`
}

type GetSalesEntiresRes struct {
	Id       primitive.ObjectID `json:"id" bson:"id"`
	Type     string             `json:"type" bson:"type"`
	Plan     *PlanResDto        `json:"plan,omitempty" bson:"plan,omitempty"`
	ModelSku *ModelSkuResDto    `json:"modelSku,omitempty" bson:"modelSku,omitempty"`
	Career   *CareerResDto      `json:"career,omitempty" bson:"career,omitempty"`
	Port     *PortResDto        `json:"port,omitempty" bson:"port,omitempty"`
}

type PlanResDto struct {
	Name      string    `json:"name" bson:"name"`
	Code      string    `json:"code" bson:"code"`
	Value     string    `json:"value" bson:"value"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type CareerResDto struct {
	PlanDropDown string `json:"planDropDown" bson:"planDropDown"`
}

type PortResDto struct {
	Name      string    `json:"name" bson:"name"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type ModelSkuResDto struct {
	CommonName string `json:"commonName" bson:"commonName"`
	Name       string `json:"name" bson:"name"`
	Sku        string `json:"sku" bson:"sku"`
	Upc        string `json:"upc" bson:"upc"`
	ProductId  string `json:"productId" bson:"productId"`
	Kitt       string `json:"kitt" bson:"kitt"`
	Type       string `json:"type" bson:"endDate"`
}
