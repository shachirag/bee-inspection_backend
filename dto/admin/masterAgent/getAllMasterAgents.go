package masterAgent

type GetMasterAgentsPaginationRes struct {
	Status  bool                           `json:"status"`
	Message string                         `json:"message"`
	Data    MasterAgentsPaginationResponse `json:"data"`
}

type MasterAgentsPaginationResponse struct {
	Total           int                  `json:"total"`
	PerPage         int                  `json:"perPage"`
	CurrentPage     int                  `json:"currentPage"`
	TotalPages      int                  `json:"totalPages"`
	MasterAgentsRes []GetMasterAgentsRes `json:"masterAgentsRes"`
}

type GetMasterAgentsRes struct {
	Id           string `json:"id" bson:"id"`
	FirstName    string `json:"firstName" bson:"firstName"`
	LastName     string `json:"lastName" bson:"lastName"`
	Email        string `json:"email" bson:"email"`
	Number       string `json:"number" bson:"number"`
	NoOfStores   int64  `json:"noOfStores" bson:"noOfStores"`
	IsRegistered bool   `json:"isRegistered" bson:"isRegistered"`
}
