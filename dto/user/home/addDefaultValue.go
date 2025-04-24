package home

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AddDefaultValueReqDto struct {
	ApairyName         string `json:"apairyName" bson:"apairyName"`
	BeekeeperInspector string `json:"beekeeperInspector" bson:"beekeeperInspector"`
	HiveIdentifier     string `json:"hiveIdentifier" bson:"hiveIdentifier"`
	RegistrationNumber string `json:"registrationNumber" bson:"registrationNumber"`
}

type ExportInspectionsReqDto struct {
	UserId        primitive.ObjectID   `json:"userId" bson:"userId"`
	InspectionIds []primitive.ObjectID `json:"inspectionIds" bson:"inspectionIds"`
}

type AddDefaultValueResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type AudioToTextResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Text    string `json:"text"`
}

type InspectionDetailResDto struct {
	Status  bool                      `json:"status"`
	Message string                    `json:"message"`
	Data    GetInspectionDetailResDto `json:"data"`
}

type GetInspectionDetailResDto struct {
	Id             primitive.ObjectID `json:"id"`
	Inspector      string             `json:"inspection"`
	HiveIdentifier string             `json:"hiveIdentifier"`
	DateTime       time.Time          `json:"dateTime"`
	PdfFileUrl     string             `json:"pdfFileUrl"`
	Color          string             `json:"color"`
}
