package incident

type GetBrandsAndTypesResDto struct {
	Status  bool                   `json:"status"`
	Message string                 `json:"message"`
	Data    BrandsAndTypesResponse `json:"data"`
}

type BrandsAndTypesResponse struct {
	Brands        []string `json:"brands"`
	IncidentTypes []string `json:"incidentTypes"`
}
