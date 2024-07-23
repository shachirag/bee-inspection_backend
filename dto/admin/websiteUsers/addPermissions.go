package websiteUsers

type AddPermissionReqDto struct {
	IncidentExport string  `json:"incidentExport"`
	Calculator     string  `json:"calculator"`
	SheetNumber    string `json:"sheetNumber"`
}

type AddPermissionResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
