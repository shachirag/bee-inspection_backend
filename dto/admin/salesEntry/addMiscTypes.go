package salesentry

type AddPortTypeReqDto struct {
	PortType string `json:"portType"`
}

type AddPortTypeResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

type AddPlanTypeReqDto struct {
	PlanType string `json:"planType"`
}

type AddPlanTypeResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

type AddKittReqDto struct {
	KittType string `json:"kittType"`
}

type AddKittResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Kitt    string `json:"kitt"`
}

type AddModelSkuTypesReqDto struct {
	ModelSkuTypes string `json:"modelSkuType"`
	Type          string `json:"type"`
}

type AddModelSkuTypesResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

type AddPlanFromExcelReqDto struct {
	ExcelFile string `json:"excelFile" form:"excelFile"`
}

type AddPlanFromExcelResDto struct {
	Status  bool     `json:"status"`
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}

type AddModelSkuFromExcelResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
