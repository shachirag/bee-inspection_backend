package inbox

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetInboxPaginationRes struct {
	Status  bool                    `json:"status"`
	Message string                  `json:"message"`
	Data    InboxPaginationResponse `json:"data"`
}

type InboxPaginationResponse struct {
	Total       int           `json:"total"`
	PerPage     int           `json:"perPage"`
	CurrentPage int           `json:"currentPage"`
	TotalPages  int           `json:"totalPages"`
	InboxRes    []GetInboxRes `json:"inboxRes"`
}

type GetInboxRes struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Role          string             `json:"role" bson:"role"`
	Email         string             `json:"email" bson:"email"`
	MobileNumber  MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	DisplayedOnly []string           `json:"displayedOnly" bson:"displayedOnly"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}
