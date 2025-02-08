package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type TabDetailRes struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Email         string             `json:"email" bson:"email"`
	PinNumber     *string            `json:"pinNumber" bson:"pinNumber"`
	MobileNumber  MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	Address       StoreAddress       `json:"address" bson:"address"`
	Role          string             `json:"role" bson:"role"`
	RoleShortName string             `json:"roleShortName" bson:"roleShortName"`
	Stores        []Stores           `json:"stores" bson:"stores"`
	Permissions   *Permissions       `json:"permissions" bson:"permissions"`
}

type Permissions struct {
	IncidentReport       []string              `json:"incidentReport" bson:"incidentReport"`
	Sales                []string              `json:"sales" bson:"sales"`
	Calculator           CalculatorPermissions `json:"calculator" bson:"calculator"`
	CalculatorPermission []string              `json:"calculatorPermission" bson:"calculatorPermission"`
	// Other                Other                 `json:"other" bson:"other"`
}

type Other struct {
	Store                 []string `json:"store" bson:"store"`
	MasterAgent           []string `json:"masterAgent" bson:"masterAgent"`
	Dealer                []string `json:"dealer" bson:"dealer"`
	District              []string `json:"district" bson:"district"`
	DistrictManager       []string `json:"districtManager" bson:"districtManager"`
	StoreManager          []string `json:"storeManager" bson:"storeManager"`
	StoreAssociateManager []string `json:"storeAssociateManager" bson:"storeAssociateManager"`
	StoreAssociate        []string `json:"storeAssociate" bson:"storeAssociate"`
	Operations            []string `json:"operations" bson:"operations"`
}

type CalculatorPermissions struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type StoreAddress struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type Stores struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type GetTabDetailRes struct {
	Status  bool         `json:"status"`
	Message string       `json:"message"`
	DataRes TabDetailRes `json:"data"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
