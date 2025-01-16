package incident

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetIncidentsPaginationRes struct {
	Status  bool                        `json:"status"`
	Message string                      `json:"message"`
	Data    IncidentsPaginationResponse `json:"data"`
}

type IncidentsPaginationResponse struct {
	Total        int               `json:"total"`
	PerPage      int               `json:"perPage"`
	CurrentPage  int               `json:"currentPage"`
	TotalPages   int               `json:"totalPages"`
	IncidentsRes []GetIncidentsRes `json:"incidents"`
}

type GetIncidentsRes struct {
	Id               primitive.ObjectID  `json:"id" bson:"id"`
	Inc              string              `json:"inc" bson:"inc"`
	Date             string              `json:"date" bson:"date"`
	Type             string              `json:"type" bson:"Type"`
	ShortDesc        string              `json:"shortDesc" bson:"shortDesc"`
	LongDesc         string              `json:"longDesc" bson:"longDesc"`
	Sim              string              `json:"sim" bson:"sim"`
	Esn              string              `json:"esn" bson:"esn"`
	StoreName        *string             `json:"storeName,omitempty" bson:"storeName,omitempty"`
	StoreId          *primitive.ObjectID `json:"StoreId,omitempty" bson:"StoreId,omitempty"`
	ZipCode          *string             `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	RepName          *string             `json:"repName,omitempty" bson:"repName,omitempty"`
	Brand            string              `json:"brand" bson:"brand"`
	Position         *string             `json:"position,omitempty" bson:"position,omitempty"`
	Phone            string              `json:"phone" bson:"phone"`
	UploadMedia      []string            `json:"uploadMedia" bson:"uploadMedia"`
	PasteScreenshots []string            `json:"pasteScreenshots" bson:"pasteScreenshots"`
	SubmittedBy      string              `json:"submittedBy" bson:"pasteScreenshots"`
	User             UserDetails         `json:"user" bson:"user"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}

type UserDetails struct {
	Id        string              `json:"id" bson:"_id"`
	FirstName string              `json:"firstName" bson:"firstName"`
	LastName  string              `json:"lastName" bson:"lastName"`
	Email     string              `json:"email" bson:"email"`
	Image     string              `json:"image" bson:"image"`
	Number    string              `json:"number" bson:"number"`
	// Role      string              `json:"role" bson:"role"`
	Position  *string             `json:"position,omitempty" bson:"position,omitempty"`
	StoreName *string             `json:"storeName,omitempty" bson:"storeName,omitempty"`
	StoreId   *primitive.ObjectID `json:"StoreId,omitempty" bson:"StoreId,omitempty"`
	ZipCode   *string             `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId     *int64              `json:"tspId,omitempty" bson:"tspId,omitempty"`
}
