package websiteUsers

type AddPermissionReqDto struct {
	IncidentExport string    `json:"incidentExport"`
	Calculator     string    `json:"calculator"`
	SheetNumber    string    `json:"sheetNumber"`
	SheetIds       *[]string `json:"sheetIds"`
}

type AddPermissionResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
