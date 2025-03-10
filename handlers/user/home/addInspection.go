package homeHandlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"
	"bee_inspection/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/jung-kurt/gofpdf"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Add inspection
// @Tags home
// @Description Add inspection
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param user formData home.AddInspectionReqDto true "add inspection"
// @Param disseaseAssessmentImage formData file true "disseaseAssessmentImage image"
// @Param hiveKeeperImage formData file true "hiveKeeperImage image"
// @Param generalHivHealthImage formData file true "generalHivHealthImage image"
// @Param additionalImage formData file true "additionalImage image"
// @Param harvestImage formData file true "hiveMaintenanceharvestImage image"
// @Param hiveMaintenanceHarvestImage formData file true "hiveMaintenanceHarvestImage image"
// @Produce json
// @Success 200 {object} home.AddInspectionResDto
// @Router /user/home/add-inspection [post]
func AddInspection(c *fiber.Ctx) error {

	var (
		data           home.AddInspectionReqDto
		inspectionData entity.InspectionEntity
	)

	middlewareData := middleware.GetMiddlewareData(c)

	dataStr := c.FormValue("data")
	dataBytes := []byte(dataStr)

	err := json.Unmarshal(dataBytes, &data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	dateTime, err := time.Parse(time.DateTime, data.HiveKeeperDetails.DateTime)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "Invalid datetime format" + err.Error(),
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	disseaseAssessmentImageFormFiles := form.File["disseaseAssessmentImage"]
	// if len(disseaseAssessmentImageFormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No dissease Assessment Image uploaded",
	// 	})
	// }

	for _, formFile := range disseaseAssessmentImageFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("inspection/%v-photo-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.DiseaseAssessment.Photo = imageURL
	}

	hiveKeeperImageFormFiles := form.File["hiveKeeperImage"]
	if len(hiveKeeperImageFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "No hive Keeper Image uploaded",
		})
	}

	for _, formFile := range hiveKeeperImageFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("inspection/%v-photo-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.HiveKeeperDetails.Photo = imageURL
	}

	generalHealthImageFormFiles := form.File["generalHivHealthImage"]
	if len(generalHealthImageFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "No general hive Health Image uploaded",
		})
	}

	for _, formFile := range generalHealthImageFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("inspection/%v-photo-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.GeneralHiveHealth.Photo = imageURL
	}

	additionalImageFormFiles := form.File["additionalImage"]
	if len(additionalImageFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "No additional Image uploaded",
		})
	}

	for _, formFile := range additionalImageFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("inspection/%v-photo-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.Additional.Photo = imageURL
	}

	harvestImageFormFiles := form.File["harvestImage"]
	if len(harvestImageFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "No harvest Image uploaded",
		})
	}

	for _, formFile := range harvestImageFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("inspection/%v-photo-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.Harvest.Photo = imageURL
	}

	hiveMaintenanceImageFormFiles := form.File["hiveMaintenanceHarvestImage"]
	if len(harvestImageFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "No hive Maintenance Image uploaded",
		})
	}

	for _, formFile := range hiveMaintenanceImageFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("inspection/%v-photo-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.HiveMaintenance.Photo = imageURL
	}

	inspectionId := primitive.NewObjectID()
	inspectionData = entity.InspectionEntity{
		ID:     inspectionId,
		UserID: middlewareData.Id,
		HiveKeeperDetails: entity.HiveKeeperDetails{
			BeekeeperInspector: data.HiveKeeperDetails.BeekeeperInspector,
			RegistrationNumber: data.HiveKeeperDetails.RegistrationNumber,
			ApiaryName:         data.HiveKeeperDetails.ApiaryName,
			HiveIdentifier:     data.HiveKeeperDetails.HiveIdentifier,
			ApiaryPostalCode:   data.HiveKeeperDetails.ApiaryPostalCode,
			Location: entity.Location{
				Coordinates: []float64{data.HiveKeeperDetails.Longitude, data.HiveKeeperDetails.Latitude},
				Add:         data.HiveKeeperDetails.Address,
				Type:        "Point",
			},
			Temperature: data.HiveKeeperDetails.Temperature,
			Weather:     data.HiveKeeperDetails.Weather,
			DateTime:    dateTime,
			Photo:       inspectionData.HiveKeeperDetails.Photo,
		},
		GeneralHiveHealth: entity.GeneralHiveHealth{
			QueenLocation:   data.GeneralHiveHealth.QueenLocation,
			NoOfSupers:      data.GeneralHiveHealth.NoOfSupers,
			Population:      data.GeneralHiveHealth.Population,
			Temperament:     data.GeneralHiveHealth.Temperament,
			BroodPattern:    data.GeneralHiveHealth.BroodPattern,
			BroodAmount:     data.GeneralHiveHealth.BroodAmount,
			FoodStoreHoney:  data.GeneralHiveHealth.FoodStoreHoney,
			FoodStorePollen: data.GeneralHiveHealth.FoodStorePollen,
			Photo:           inspectionData.GeneralHiveHealth.Photo,
		},
		DiseaseAssessment: entity.DiseaseAssessment{
			AmericanFoulBrood: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.AmericanFoulBrood.Color,
				Value: data.DiseaseAssessment.AmericanFoulBrood.Value,
			},
			EuropeanFoulBrood: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.EuropeanFoulBrood.Color,
				Value: data.DiseaseAssessment.EuropeanFoulBrood.Value,
			},
			VarroaMiteDetectionTestConducted: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.VarroaMiteDetectionTestConducted.Color,
				Value: data.DiseaseAssessment.VarroaMiteDetectionTestConducted.Value,
			},
			VarroaMiteDetected: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.VarroaMiteDetected.Color,
				Value: data.DiseaseAssessment.VarroaMiteDetected.Value,
			},
			ChalkBrood: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.ChalkBrood.Color,
				Value: data.DiseaseAssessment.ChalkBrood.Value,
			},
			SacBrood: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.SacBrood.Color,
				Value: data.DiseaseAssessment.SacBrood.Value,
			},
			SmallHiveBeetleLarvae: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.SmallHiveBeetleLarvae.Color,
				Value: data.DiseaseAssessment.SmallHiveBeetleLarvae.Value,
			},
			SmallHiveBeetleAdultMoreThanTen: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Color,
				Value: data.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Value,
			},
			WaxMoth: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.WaxMoth.Color,
				Value: data.DiseaseAssessment.WaxMoth.Value,
			},
			SwarmCells: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.SwarmCells.Color,
				Value: data.DiseaseAssessment.SwarmCells.Value,
			},
			UnusualSmell: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.UnusualSmell.Color,
				Value: data.DiseaseAssessment.UnusualSmell.Value,
			},
			Ants: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.Ants.Color,
				Value: data.DiseaseAssessment.Ants.Value,
			},
			Mould: entity.DiseaseInfo{
				Color: data.DiseaseAssessment.Mould.Color,
				Value: data.DiseaseAssessment.Mould.Value,
			},
			Photo: inspectionData.DiseaseAssessment.Photo,
		},
		Additional: entity.Additional{
			Comment: data.Additional.Comment,
			Photo:   inspectionData.Additional.Photo,
		},
		Harvest: entity.Harvest{
			FrameHarvested: data.Harvest.FrameHarvested,
			Photo:          inspectionData.Harvest.Photo,
		},
		HiveMaintenance: entity.HiveMaintenance{
			BeetleTrapChanged:           data.HiveMaintenance.BeetleTrapChanged,
			DroneUncapping:              data.HiveMaintenance.DroneUncapping,
			BroodFrameCheck:             data.HiveMaintenance.BroodFrameCheck,
			AdditionalFeedingPollen:     data.HiveMaintenance.AdditionalFeedingPollen,
			AdditionalFeedingSugarWater: data.HiveMaintenance.AdditionalFeedingSugarWater,
			Photo:                       inspectionData.HiveMaintenance.Photo,
		},
		IsDeleted: false,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	pdfData, err := generateInspectionPDF(inspectionData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to generate PDF: " + err.Error(),
		})
	}

	fileName := "inspection_" + inspectionId.Hex() + ".pdf"
	pdfURL, err := utils.UploadToS3Pdf(fileName, bytes.NewReader(pdfData))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to upload PDF: " + err.Error(),
		})
	}

	inspectionData.PdfFile = pdfURL

	_, err = database.GetCollection("inspection").InsertOne(ctx, inspectionData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
			Status:  false,
			Message: "Failed to add inspection: " + err.Error(),
		})
	}

	fitnessRes := home.AddDefaultValueResDto{
		Status:  true,
		Message: "Inspection added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}

func generateInspectionPDF(inspection entity.InspectionEntity) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")

	pdf.SetHeaderFunc(func() {
		pdf.Rect(5, 5, 200, 287, "D")
	})

	pdf.SetMargins(10, 10, 10)
	pdf.SetFont("Arial", "B", 20)
	pdf.AddPage()

	// pdf.Rect(5, 5, 200, 287, "D")

	// Title
	pdf.CellFormat(0, 15, "Inspection Report", "0", 1, "C", false, 0, "")
	pdf.Ln(8)

	// Section Header: Hive Keeper Details
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Hive Keeper Details", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	// Reset Font for Details
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Beekeeper Inspector: "+inspection.HiveKeeperDetails.BeekeeperInspector)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Registration Number: "+inspection.HiveKeeperDetails.RegistrationNumber)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Apiary Name: "+inspection.HiveKeeperDetails.ApiaryName)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Hive Identifier: "+inspection.HiveKeeperDetails.HiveIdentifier)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Apiary Postal Code: "+inspection.HiveKeeperDetails.ApiaryPostalCode)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Temperature: "+inspection.HiveKeeperDetails.Temperature)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Weather: "+inspection.HiveKeeperDetails.Weather)
	pdf.Ln(8)

	// Section Header: General Hive Health
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "General Hive Health", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	// Reset Font for Details
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Queen Location: "+inspection.GeneralHiveHealth.QueenLocation)
	pdf.Ln(8)
	pdf.Cell(40, 10, fmt.Sprintf("Number of Supers: %d", inspection.GeneralHiveHealth.NoOfSupers))
	pdf.Ln(8)
	pdf.Cell(40, 10, "Population: "+inspection.GeneralHiveHealth.Population)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Temperament: "+inspection.GeneralHiveHealth.Temperament)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Brood Pattern: "+inspection.GeneralHiveHealth.BroodPattern)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Brood Amount: "+inspection.GeneralHiveHealth.BroodAmount)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Food Store Honey: "+inspection.GeneralHiveHealth.FoodStoreHoney)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Food Store Pollen: "+inspection.GeneralHiveHealth.FoodStorePollen)
	pdf.Ln(8)

	// Section Header: Disease Assessment
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Disease Assessment", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 10, fmt.Sprintf("American Foul Brood: %s (%s)", inspection.DiseaseAssessment.AmericanFoulBrood.Value, inspection.DiseaseAssessment.AmericanFoulBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("European Foul Brood: %s (%s)", inspection.DiseaseAssessment.EuropeanFoulBrood.Value, inspection.DiseaseAssessment.EuropeanFoulBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Varroa Mite Detection Test Conducted: %s (%s)", inspection.DiseaseAssessment.VarroaMiteDetectionTestConducted.Value, inspection.DiseaseAssessment.VarroaMiteDetectionTestConducted.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Varroa Mite Detected: %s (%s)", inspection.DiseaseAssessment.VarroaMiteDetected.Value, inspection.DiseaseAssessment.VarroaMiteDetected.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Chalk Brood: %s (%s)", inspection.DiseaseAssessment.ChalkBrood.Value, inspection.DiseaseAssessment.ChalkBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Sac Brood: %s (%s)", inspection.DiseaseAssessment.SacBrood.Value, inspection.DiseaseAssessment.SacBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Small Hive Beetle Larvae: %s (%s)", inspection.DiseaseAssessment.SmallHiveBeetleLarvae.Value, inspection.DiseaseAssessment.SmallHiveBeetleLarvae.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Small Hive Beetle Adult (>10): %s (%s)", inspection.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Value, inspection.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Wax Moth: %s (%s)", inspection.DiseaseAssessment.WaxMoth.Value, inspection.DiseaseAssessment.WaxMoth.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Swarm Cells: %s (%s)", inspection.DiseaseAssessment.SwarmCells.Value, inspection.DiseaseAssessment.SwarmCells.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Ants: %s (%s)", inspection.DiseaseAssessment.Ants.Value, inspection.DiseaseAssessment.Ants.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Unusual Smell: %s (%s)", inspection.DiseaseAssessment.UnusualSmell.Value, inspection.DiseaseAssessment.UnusualSmell.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Mould: %s (%s)", inspection.DiseaseAssessment.Mould.Value, inspection.DiseaseAssessment.Mould.Color))
	pdf.Ln(8)

	// Section Header: Additional Information
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Additional Information", "0", 1, "C", false, 0, "")
	pdf.Ln(5)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Comment: "+inspection.Additional.Comment)
	pdf.Ln(8)

	// Section Header: Harvest
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Harvest", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Frame Harvested: "+inspection.Harvest.FrameHarvested)
	pdf.Ln(8)

	// Section Header: Hive Maintenance
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Hive Maintenance", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Beetle Trap Changed: "+inspection.HiveMaintenance.BeetleTrapChanged)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Drone Uncapping: "+inspection.HiveMaintenance.DroneUncapping)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Brood Frame Check: "+inspection.HiveMaintenance.BroodFrameCheck)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Additional Feeding Pollen: "+inspection.HiveMaintenance.AdditionalFeedingPollen)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Additional Feeding Sugar Water: "+inspection.HiveMaintenance.AdditionalFeedingSugarWater)
	pdf.Ln(8)

	// Output PDF
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
