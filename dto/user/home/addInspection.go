package home

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddInspectionReqDto struct {
	Email             *string           `json:"email" form:"email"`
	HiveKeeperDetails HiveKeeperDetails `json:"hiveKeeperDetails" form:"hiveKeeperDetails"`
	GeneralHiveHealth GeneralHiveHealth `json:"generalHiveHealth" form:"generalHiveHealth"`
	DiseaseAssessment DiseaseAssessment `json:"diseaseAssessment" form:"diseaseAssessment"`
	Additional        Additional        `json:"additional" form:"additional"`
	Harvest           Harvest           `json:"harvest" form:"harvest"`
	HiveMaintenance   HiveMaintenance   `json:"hiveMaintenance" form:"hiveMaintenance"`
}

type HiveKeeperDetails struct {
	BeekeeperInspector string  `json:"beekeeperInspector" form:"beekeeperInspector"`
	ApiaryPostalCode   string  `json:"apairyPostalCode" bson:"apairyPostalCode"`
	RegistrationNumber string  `json:"registrationNumber" form:"registrationNumber"`
	Latitude           float64 `json:"latitude" form:"latitude" bson:"latitude"`
	Longitude          float64 `json:"longitude" form:"longitude" bson:"longitude"`
	Address            string  `json:"address" form:"address" bson:"address"`
	ApiaryName         string  `json:"apairyName" form:"apairyName"`
	HiveIdentifier     string  `json:"hiveIdentifier" form:"hiveIdentifier"`
	DateTime           string  `json:"dateTime" form:"dateTime"`
	Temperature        string  `json:"temperature" form:"temperature"`
	Weather            string  `json:"weather" form:"weather"`
}

type GeneralHiveHealth struct {
	QueenLocation   string `json:"queenLocation" form:"queenLocation"`
	NoOfSupers      int64  `json:"noOfSupers" form:"noOfSupers"`
	Population      string `json:"population" form:"population"`
	Temperament     string `json:"temperament" form:"temperament"`
	BroodPattern    string `json:"broodPattern" form:"broodPattern"`
	BroodAmount     string `json:"broodAmmount" form:"broodAmmount"`
	FoodStoreHoney  string `json:"foodStoreHoney" form:"foodStoreHoney"`
	FoodStorePollen string `json:"foodStoryPollen" form:"foodStoryPollen"`
}

type DiseaseAssessment struct {
	VarroaMiteDetectionTestConducted DiseaseInfo  `json:"varroaMiteDetectionTestConducted" bson:"varroaMiteDetectionTestConducted"`
	AmericanFoulBrood                DiseaseInfo  `json:"americanForlBrood" form:"americanForlBrood"`
	EuropeanFoulBrood                DiseaseInfo  `json:"europeanForlBrood" form:"europeanForlBrood"`
	VarroaMiteDetected               *DiseaseInfo `json:"varroaMiteDetected" form:"varroaMiteDetected"`
	ChalkBrood                       DiseaseInfo  `json:"chalkBrood" form:"chalkBrood"`
	SacBrood                         DiseaseInfo  `json:"sacBrood" form:"sacBrood"`
	SmallHiveBeetleLarvae            DiseaseInfo  `json:"smallHiveBeetleLarve" form:"smallHiveBeetleLarve"`
	SmallHiveBeetleAdultMoreThanTen  DiseaseInfo  `json:"smallHiveBeetleAdultMoreThanTen" form:"smallHiveBeetleAdultMoreThanTen"`
	WaxMoth                          DiseaseInfo  `json:"waxMoth" form:"waxMoth"`
	SwarmCells                       DiseaseInfo  `json:"swarmCells" form:"swarmCells"`
	Ants                             DiseaseInfo  `json:"ants" form:"ants"`
	UnusualSmell                     DiseaseInfo  `json:"unusualSmell" form:"unusualSmell"`
	Mould                            DiseaseInfo  `json:"mould" form:"mould"`
}

type DiseaseInfo struct {
	Color string `json:"color" form:"color"`
	Value string `json:"value" form:"value"`
}

type Additional struct {
	Comment string `json:"comment" form:"comment"`
}

type Harvest struct {
	FrameHarvested string `json:"frameHarvested" form:"frameHarvested"`
}

type HiveMaintenance struct {
	BeetleTrapChanged           string `json:"haveBeeltleTrapChanged" form:"haveBeeltleTrapChanged"`
	DroneUncapping              string `json:"droneUncapping" form:"droneUncapping"`
	BroodFrameCheck             string `json:"broodFameCheck" form:"broodFameCheck"`
	AdditionalFeedingPollen     string `json:"additionalFeedingPollen" form:"additionalFeedingPollen"`
	AdditionalFeedingSugarWater string `json:"additionalFeedingSugerWater" form:"additionalFeedingSugerWater"`
}

type AddInspectionResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteInspectionReqDto struct {
	InspectionIds []primitive.ObjectID `json:"InspectionIds"`
}

type DeleteInspectionResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
