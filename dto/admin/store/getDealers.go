package store

type DealersRes struct {
	Id   string `json:"id" bson:"id"`
	Name string `json:"name" bson:"name"`
}

type GetDealersRes struct {
	Status     bool         `json:"status"`
	Message    string       `json:"message"`
	DealersRes []DealersRes `json:"data"`
}
