package sales

import "go.mongodb.org/mongo-driver/bson/primitive"

type CustomerResDto struct {
	Status  bool          `json:"status"`
	Message string        `json:"message"`
	Data    []CustomerRes `json:"data"`
}

type CustomerRes struct {
	Id        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Name      string             `json:"name"`
}
