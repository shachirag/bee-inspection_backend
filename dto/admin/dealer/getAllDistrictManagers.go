package dealer

type DistrictManagerRes struct {
	Id             string `json:"id" bson:"id"`
	FirstName      string `json:"firstName" bson:"firstName"`
	LastName       string `json:"lastName" bson:"lastName"`
	Email          string `json:"email" bson:"email"`
	Number         string `json:"number" bson:"number"`
	FirstStoreName string `json:"firstStoreName" bson:"firstStoreName"`
	NumbOfStores   int64  `json:"numbOfStores" bson:"numbOfStores"`
}

type GetDistrictManagerRes struct {
	Status  bool                 `json:"status"`
	Message string               `json:"message"`
	DataRes []DistrictManagerRes `json:"data"`
}
