package subEntity

// import (
// 	"time"

// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// type DealerSubEntity struct {
// 	FirstName    string     `json:"firstName" bson:"firstName"`
// 	LastName     string     `json:"lastName" bson:"lastName"`
// 	Password     string     `json:"password" bson:"password"`
// 	PinNumber    *string    `json:"pinNumber" bson:"pinNumber"`
// 	Number       string     `json:"number" bson:"number"`
// 	NotesToAdmin *string    `json:"notesToAdmin" bson:"notesToAdmin"`
// 	ZipCode      *string    `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
// 	Address      *Address   `json:"address,omitempty" bson:"address,omitempty"`
// 	UpdatedAt    time.Time  `json:"updatedAt" bson:"updatedAt"`
// 	ComesUnder   ComesUnder `json:"comesUnder,omitempty" bson:"comesUnder,omitempty"`
// }

// type StoreDealer struct {
// 	ManageMultipleStores bool                 `json:"manageMultipleStores" bson:"manageMultipleStores"`
// 	DistrictStores       *[]DistrictStores    `json:"districtStores" bson:"districtStores"`
// 	StoreIds             []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
// }
