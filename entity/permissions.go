package entity

type PermissionsMisc struct {
	Id                                      string          `json:"id" bson:"_id"`
	Permissions                             AllPermissions  `json:"permissions" bson:"permissions"`
	DealerDefaultPermissions                *AllPermissions `json:"dealerDefaultPermissions" bson:"dealerDefaultPermissions"`
	MasterAgentDefaultPermissions           *AllPermissions `json:"masterAgentDefaultPermissions" bson:"masterAgentDefaultPermissions"`
	DistrictManagerDefaultPermissions       *AllPermissions `json:"districtManagerDefaultPermissions" bson:"districtManagerDefaultPermissions"`
	StoreManagerDefaultPermissions          *AllPermissions `json:"storeManagerDefaultPermissions" bson:"storeManagerDefaultPermissions"`
	StoreAssociateManagerDefaultPermissions *AllPermissions `json:"storeAssociateManagerDefaultPermissions" bson:"storeAssociateManagerDefaultPermissions"`
	StoreAssociateDefaultPermissions        *AllPermissions `json:"storeAssociateDefaultPermissions" bson:"storeAssociateDefaultPermissions"`
	OperationsDefaultPermissions            *AllPermissions `json:"operationsDefaultPermissions" bson:"operationsDefaultPermissions"`
}

type AllPermissions struct {
	IncidentReports []string         `json:"incidentReports" bson:"incidentReports"`
	Sales           []string         `json:"sales" bson:"sales"`
	Calculator      []CalculatorData `json:"calculator" bson:"calculator"`
}

type CalculatorData struct {
	Calculator string        `json:"calculatorPerm" bson:"calculatorPerm"`
	Sheets     *[]SheetsData `json:"sheets" bson:"sheets"`
}

// type DefaultPermissions struct {
// 	IncidentReports []string `json:"incidentReports" bson:"incidentReports"`
// 	Sales           []string `json:"sales" bson:"sales"`
// 	Calculator      string   `json:"calculator" bson:"calculator"`
// }
