package sales

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddSalesReqDto struct {
	Type          string              `json:"type" bson:"type"`
	OldCustomerId *primitive.ObjectID `json:"oldCustomerId" bson:"oldCustomerId"`
	DisplayDate   string              `json:"displayDate" bson:"displayDate"`
	NewCustomer   *NewCustomer        `json:"newCustomer" bson:"newCustomer"`
	Sales         []Sales             `json:"sales" bson:"sales"`
}

type EditSalesReqDto struct {
	DisplayDate   string              `json:"displayDate" bson:"displayDate"`
	OldCustomerId *primitive.ObjectID `json:"oldCustomerId" bson:"oldCustomerId"`
	NewCustomer   *NewCustomer        `json:"newCustomer" bson:"newCustomer"`
	RemoveSale    []string            `json:"removeSale" bson:"removeSale"`
	Sales         []Sales             `json:"sales" bson:"sales"`
	Type          string              `json:"type" bson:"type"`
}

type EditSalesChiragReqDto struct {
	Type          string              `json:"type" bson:"type"`
	OldCustomerId *primitive.ObjectID `json:"oldCustomerId" bson:"oldCustomerId"`
	NewCustomer   *NewCustomer        `json:"newCustomer" bson:"newCustomer"`
	DisplayDate   string              `json:"displayDate" bson:"displayDate"`
	Sales         []Sales             `json:"sales" bson:"sales"`
	RemoveSale    []string            `json:"removeSale" bson:"removeSale"`
	// RemoveSaleByIds []primitive.ObjectID `json:"removeSaleByIds" bson:"removeSaleByIds"`
}

type Sales struct {
	Id            *primitive.ObjectID `json:"id" bson:"_id"`
	Line          string              `json:"line" bson:"line"`
	VpOrderNumber string              `json:"vpOrderNumber" bson:"vpOrderNumber"`
	Plan          PlanReq             `json:"plan" bson:"plan"`
	Number        string              `json:"number" bson:"number"`
	ModelSku      ModelSkuReq         `json:"modelSku" bson:"modelSku"`
	Imei          string              `json:"imei" bson:"imei"`
	Sim           string              `json:"sim" bson:"sim"`
	Career        CareerReq           `json:"carrier" bson:"carrier"`
	Port          PortReq             `json:"port" bson:"port"`
	IdVerify      bool                `json:"idVerify" bson:"idVerify"`
	Autopay       bool                `json:"autopay" bson:"autopay"`
	Today         float64             `json:"today" bson:"today"`
	Monthly       float64             `json:"monthly" bson:"monthly"`
	Pins          *string             `json:"pins,omitempty" bson:"pins,omitempty"`
	Notes         *string             `json:"notes,omitempty" bson:"notes,omitempty"`
	Type          string              `json:"type" bson:"type"`
}

type PlanReq struct {
	Id    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	Value float64            `json:"value" bson:"value"`
}

type ModelSkuReq struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type CareerReq struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type PortReq struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type AddSalesResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type NewCustomer struct {
	Name    string `json:"name" bson:"name"`
	Email   string `json:"email" bson:"email"`
	Address string `json:"address" bson:"address"`
}
