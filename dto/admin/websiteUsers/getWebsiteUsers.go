package websiteUsers

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetWebsiteUsersPaginationRes struct {
	Status  bool                           `json:"status"`
	Message string                         `json:"message"`
	Data    WebsiteUsersPaginationResponse `json:"data"`
}

type WebsiteUsersPaginationResponse struct {
	Total           int                  `json:"total"`
	PerPage         int                  `json:"perPage"`
	CurrentPage     int                  `json:"currentPage"`
	TotalPages      int                  `json:"totalPages"`
	WebsiteUsersRes []GetWebsiteUsersRes `json:"websiteUsers"`
}

type GetWebsiteUsersRes struct {
	Id                string         `json:"id" bson:"_id"`
	FirstName         string         `json:"firstName" bson:"firstName"`
	LastName          string         `json:"lastName" bson:"lastName"`
	Email             string         `json:"email" bson:"email"`
	Image             string         `json:"image" bson:"image"`
	Number            string         `json:"number" bson:"number"`
	// Role              string         `json:"role" bson:"role"`
	Position          *string        `json:"position,omitempty" bson:"position,omitempty"`
	PositionShortName *string        `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Store             *Store         `json:"store,omitempty" bson:"store,omitempty"`
	ZipCode           *string        `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId             *int64         `json:"tspId,omitempty" bson:"tspId,omitempty"`
	Permissions       *[]Permissions `json:"permissions" bson:"permissions"`
	SalesPermissions  []string       `json:"salesPermissions" bson:"salesPermissions"`
}

type Permissions struct {
	IncidentReport []string              `json:"incidentReport" bson:"incidentReport"`
	Sales          []string              `json:"sales" bson:"sales"`
	Calculator     CalculatorPermissions `json:"calculator" bson:"calculator"`
}

type CalculatorPermissions struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}

type Calculator struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
