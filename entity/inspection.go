package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InspectionEntity struct {
	ID                primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	IsDeleted         bool               `json:"isDeleted" bson:"isDeleted"`
	CreatedAt         time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt" bson:"updatedAt"`
	UserID            primitive.ObjectID `json:"userId" bson:"userId"`
	PdfFile           string             `json:"pdfFile" bson:"pdfFile"`
	HiveKeeperDetails HiveKeeperDetails  `json:"hiveKeeperDetails" bson:"hiveKeeperDetails"`
	GeneralHiveHealth GeneralHiveHealth  `json:"generalHiveHealth" bson:"generalHiveHealth"`
	DiseaseAssessment DiseaseAssessment  `json:"diseaseAssessment" bson:"diseaseAssessment"`
	Additional        Additional         `json:"additional" bson:"additional"`
	Harvest           Harvest            `json:"harvest" bson:"harvest"`
	HiveMaintenance   HiveMaintenance    `json:"hiveMaintenance" bson:"hiveMaintenance"`
}

type HiveKeeperDetails struct {
	BeekeeperInspector string    `json:"beekeeperInspector" bson:"beekeeperInspector"`
	RegistrationNumber string    `json:"registrationNumber" bson:"registrationNumber"`
	ApiaryName         string    `json:"apairyName" bson:"apairyName"`
	HiveIdentifier     string    `json:"hiveIdentifier" bson:"hiveIdentifier"`
	ApiaryPostalCode   string    `json:"apairyPostalCode" bson:"apairyPostalCode"`
	Location           Location  `json:"location" bson:"location"`
	DateTime           time.Time `json:"dateTime" bson:"dateTime"`
	Temperature        string    `json:"temperature" bson:"temperature"`
	Weather            string    `json:"weather" bson:"weather"`
	Photos             []string  `json:"photos" bson:"photos"`
}

type Location struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Add         string    `json:"add" bson:"add"`
}

type GeneralHiveHealth struct {
	QueenLocation   string   `json:"queenLocation" bson:"queenLocation"`
	NoOfSupers      int64    `json:"noOfSupers" bson:"noOfSupers"`
	Population      string   `json:"population" bson:"population"`
	Temperament     string   `json:"temperament" bson:"temperament"`
	BroodPattern    string   `json:"broodPattern" bson:"broodPattern"`
	BroodAmount     string   `json:"broodAmmount" bson:"broodAmmount"`
	FoodStoreHoney  string   `json:"foodStoreHoney" bson:"foodStoreHoney"`
	FoodStorePollen string   `json:"foodStoryPollen" bson:"foodStoryPollen"`
	Photos          []string `json:"photos" bson:"photos"`
}

type DiseaseAssessment struct {
	VarroaMiteDetectionTestConducted DiseaseInfo  `json:"varroaMiteDetectionTestConducted" bson:"varroaMiteDetectionTestConducted"`
	VarroaMiteDetected               *DiseaseInfo `json:"varroaMiteDetected,omitempty" bson:"varroaMiteDetected,omitempty"`
	AmericanFoulBrood                DiseaseInfo  `json:"americanForlBrood" bson:"americanForlBrood"`
	EuropeanFoulBrood                DiseaseInfo  `json:"europeanForlBrood" bson:"europeanForlBrood"`
	ChalkBrood                       DiseaseInfo  `json:"chalkBrood" bson:"chalkBrood"`
	SacBrood                         DiseaseInfo  `json:"sacBrood" bson:"sacBrood"`
	SmallHiveBeetleLarvae            DiseaseInfo  `json:"smallHiveBeetleLarve" bson:"smallHiveBeetleLarve"`
	SmallHiveBeetleAdultMoreThanTen  DiseaseInfo  `json:"smallHiveBeetleAdultMoreThanTen" bson:"smallHiveBeetleAdultMoreThanTen"`
	WaxMoth                          DiseaseInfo  `json:"waxMoth" bson:"waxMoth"`
	SwarmCells                       DiseaseInfo  `json:"swarmCells" bson:"swarmCells"`
	Ants                             DiseaseInfo  `json:"ants" bson:"ants"`
	UnusualSmell                     DiseaseInfo  `json:"unusualSmell" bson:"unusualSmell"`
	Mould                            DiseaseInfo  `json:"mould" bson:"mould"`
	Photos                           []string     `json:"photos" bson:"photos"`
}

type DiseaseInfo struct {
	Color string `json:"color" bson:"color"`
	Value string `json:"value" bson:"value"`
}

type Additional struct {
	Comment string   `json:"comment" bson:"comment"`
	Photos  []string `json:"photos" bson:"photos"`
}

type Harvest struct {
	FrameHarvested string   `json:"frameHarvested" bson:"frameHarvested"`
	Photos         []string `json:"photos" bson:"photos"`
}

type HiveMaintenance struct {
	BeetleTrapChanged           string   `json:"haveBeeltleTrapChanged" bson:"haveBeeltleTrapChanged"`
	DroneUncapping              string   `json:"droneUncapping" bson:"droneUncapping"`
	BroodFrameCheck             string   `json:"broodFameCheck" bson:"broodFameCheck"`
	AdditionalFeedingPollen     string   `json:"additionalFeedingPollen" bson:"additionalFeedingPollen"`
	AdditionalFeedingSugarWater string   `json:"additionalFeedingSugerWater" bson:"additionalFeedingSugerWater"`
	Photos                      []string `json:"photos" bson:"photos"`
}
