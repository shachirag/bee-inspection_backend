package dealer

type GetPermissionsResDto struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    PermissionsResponse `json:"data"`
}

type PermissionsResponse struct {
	AllPermissions     []AllPermissions `json:"allPermissions"`
	DefaultPermissions []AllPermissions `json:"defaultPermissions"`
}

type AllPermissions struct {
	IncidentReport []string `json:"incidentReport" bson:"incidentReport"`
	Sales          []string `json:"sales" bson:"sales"`
	Calculator     string   `json:"calculator" bson:"calculator"`
}
