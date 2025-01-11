package dealer

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetDealersPaginationRes struct {
	Status  bool                      `json:"status"`
	Message string                    `json:"message"`
	Data    DealersPaginationResponse `json:"data"`
}

type DealersPaginationResponse struct {
	Total       int             `json:"total"`
	PerPage     int             `json:"perPage"`
	CurrentPage int             `json:"currentPage"`
	TotalPages  int             `json:"totalPages"`
	DealersRes  []GetDealersRes `json:"dealersRes"`
}

type GetDealersRes struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	Email        string             `json:"email" bson:"email"`
	Number       string             `json:"number" bson:"number"`
	NoOfStores   int64              `json:"noOfStores" bson:"noOfStores"`
	IsRegistered bool               `json:"isRegistered" bson:"isRegistered"`
}
