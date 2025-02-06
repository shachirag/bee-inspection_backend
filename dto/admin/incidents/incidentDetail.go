package incident

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetIncidentsDetails struct {
	Status  bool                    `json:"status"`
	Message string                  `json:"message"`
	Data    IncidentsDetailResponse `json:"data"`
}

type IncidentsDetailResponse struct {
	UserInfo     UserInfo     `json:"userInfo"`
	IncidentInfo IncidentInfo `json:"incidentInfo"`
}

type UserInfo struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	FirstName         string             `json:"firstName" bson:"firstName"`
	LastName          string             `json:"lastName" bson:"lastName"`
	Email             string             `json:"email" bson:"email"`
	Image             string             `json:"image" bson:"image"`
	Number            string             `json:"number" bson:"number"`
	Position          string             `json:"position" bson:"position"`
	PositionShortName string             `json:"positionShortName" bson:"positionShortName"`
	Store             *Store             `json:"store,omitempty" bson:"store,omitempty"`
	ZipCode           *string            `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId             *int64             `json:"tspId,omitempty" bson:"tspId,omitempty"`
}

type IncidentInfo struct {
	Id               primitive.ObjectID `json:"id" bson:"id"`
	Inc              string             `json:"inc" bson:"inc"`
	Date             string             `json:"date" bson:"date"`
	Type             string             `json:"type" bson:"Type"`
	ShortDesc        string             `json:"shortDesc" bson:"shortDesc"`
	LongDesc         string             `json:"longDesc" bson:"longDesc"`
	Sim              string             `json:"sim" bson:"sim"`
	Esn              string             `json:"esn" bson:"esn"`
	Store            *Store             `json:"store,omitempty" bson:"store,omitempty"`
	ZipCode          *string            `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	RepName          string             `json:"repName" bson:"repName"`
	Brand            string             `json:"brand" bson:"brand"`
	Phone            string             `json:"phone" bson:"phone"`
	UploadMedia      []string           `json:"uploadMedia" bson:"uploadMedia"`
	PasteScreenshots []string           `json:"pasteScreenshots" bson:"pasteScreenshots"`
	SubmittedBy      string             `json:"submittedBy" bson:"pasteScreenshots"`
}
