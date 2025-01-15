package store

type MasterAgentsRes struct {
	Id   string `json:"id" bson:"id"`
	Name string `json:"name" bson:"name"`
}

type GetMasterAgentsRes struct {
	Status          bool              `json:"status"`
	Message         string            `json:"message"`
	MasterAgentsRes []MasterAgentsRes `json:"data"`
}
