package home

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetInspectionPaginationRes struct {
	Status  bool                         `json:"status"`
	Message string                       `json:"message"`
	Data    []GetInspectionRes `json:"data"`
}

// type InspectionPaginationResponse struct {
// 	Total         int                `json:"total"`
// 	PerPage       int                `json:"perPage"`
// 	CurrentPage   int                `json:"currentPage"`
// 	TotalPages    int                `json:"totalPages"`
// 	InspectionRes []GetInspectionRes `json:"inspections"`
// }

type GetInspectionRes struct {
	Id                 primitive.ObjectID `json:"id" bson:"id"`
	HiveIdentifier     string             `json:"hiveIdentifier" bson:"hiveIdentifier"`
	BeekeeperInspector string             `json:"beekeeperInspector" bson:"beekeeperInspector"`
	DateTime           time.Time          `json:"dateTime" bson:"dateTime"`
	Color              string             `json:"color" bson:"color"`
	Report             int64              `json:"report" bson:"report"`
	Images             []string           `json:"images" bson:"images"`
}
