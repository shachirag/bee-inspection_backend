package dealer

type GetPermissionsResDto struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    PermissionsResponse `json:"data"`
}

type PermissionsResponse struct {
	AllPermissions     AllPermissions `json:"allPermissions"`
	DefaultPermissions AllPermissions `json:"defaultPermissions"`
}

type AllPermissions struct {
	Calculator     []CalculatorData `json:"calculator" bson:"calculator"`
	IncidentReport []string         `json:"incidentReport" bson:"incidentReport"`
	Sales          []string         `json:"sales" bson:"sales"`
}

type CalculatorData struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets" bson:"sheets"`
}
