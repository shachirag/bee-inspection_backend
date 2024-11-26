package sales

import "go.mongodb.org/mongo-driver/bson/primitive"

type CareersResDto struct {
	Status  bool         `json:"status"`
	Message string       `json:"message"`
	Data    []CareersRes `json:"data"`
}

type CareersRes struct {
	Id   primitive.ObjectID `json:"id"`
	Name string             `json:"name"`
}

type PortsResDto struct {
	Status  bool       `json:"status"`
	Message string     `json:"message"`
	Data    []PortsRes `json:"data"`
}

type PortsRes struct {
	Id   primitive.ObjectID `json:"id"`
	Name string             `json:"name"`
}

type ModelSkusResDto struct {
	Status  bool           `json:"status"`
	Message string         `json:"message"`
	Data    []ModelSkusRes `json:"data"`
}

type ModelSkusRes struct {
	Id   primitive.ObjectID `json:"id"`
	Name string             `json:"name"`
}

type PlansResDto struct {
	Status  bool       `json:"status"`
	Message string     `json:"message"`
	Data    []PlansRes `json:"data"`
}

type PlansRes struct {
	Id    primitive.ObjectID `json:"id"`
	Name  string             `json:"name"`
	Value float64            `json:"value"`
}
