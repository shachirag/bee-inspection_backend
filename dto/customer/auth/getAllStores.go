package customerAuth

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StoreRes struct {
	Status  bool          `json:"status"`
	Message string        `json:"message"`
	Data    []GetStoreRes `json:"data"`
}

type GetStoreRes struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}
