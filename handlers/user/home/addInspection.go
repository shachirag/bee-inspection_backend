package homeHandlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"bee_inspection/database"
	"bee_inspection/dto/middleware"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"
	"bee_inspection/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/jung-kurt/gofpdf"
	"go.mongodb.org/mongo-driver/bson"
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
// @Param disseaseAssessmentImages formData file true "disseaseAssessmentImage image"
// @Param hiveKeeperImages formData file true "hiveKeeperImage image"
// @Param generalHivHealthImages formData file true "generalHivHealthImage image"
// @Param additionalImages formData file true "additionalImage image"
// @Param harvestImages formData file true "hiveMaintenanceharvestImage image"
// @Param hiveMaintenanceHarvestImages formData file true "hiveMaintenanceHarvestImage image"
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

	if data.HiveKeeperDetails.Latitude == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "latitude is mandatory",
		})
	}

	if data.HiveKeeperDetails.Longitude == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "longitude is mandatory",
		})
	}

	var userData entity.UserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AddInspectionResDto{
			Status:  false,
			Message: "filed to get user" + err.Error(),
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

	disseaseAssessmentImagesFormFiles := form.File["disseaseAssessmentImages"]
	// if len(formFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No images uploaded",
	// 	})
	// }

	hiveKeeperImagesormFiles := form.File["hiveKeeperImages"]
	// if len(hiveKeeperImagesormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No images uploaded",
	// 	})
	// }

	generalHivHealthImagesFormFiles := form.File["generalHivHealthImages"]
	// if len(generalHivHealthImagesFormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No generalHivHealth images uploaded",
	// 	})
	// }

	additionalImagesFormFiles := form.File["additionalImages"]
	// if len(additionalImagesFormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No additional images uploaded",
	// 	})
	// }

	harvestImagesFormFiles := form.File["harvestImages"]
	// if len(harvestImagesFormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No harvestImages uploaded",
	// 	})
	// }

	hiveMaintenanceHarvestImagesFormFiles := form.File["hiveMaintenanceHarvestImages"]
	// if len(hiveMaintenanceHarvestImagesFormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(home.AddInspectionResDto{
	// 		Status:  false,
	// 		Message: "No hiveMaintenanceHarvestImages uploaded",
	// 	})
	// }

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
			Photos:      make([]string, 0),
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
			Photos:          make([]string, 0),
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
			Photos: make([]string, 0),
		},
		Additional: entity.Additional{
			Comment: data.Additional.Comment,
			Photos:  make([]string, 0),
		},
		Harvest: entity.Harvest{
			FrameHarvested: data.Harvest.FrameHarvested,
			Photos:         make([]string, 0),
		},
		HiveMaintenance: entity.HiveMaintenance{
			BeetleTrapChanged:           data.HiveMaintenance.BeetleTrapChanged,
			DroneUncapping:              data.HiveMaintenance.DroneUncapping,
			BroodFrameCheck:             data.HiveMaintenance.BroodFrameCheck,
			AdditionalFeedingPollen:     data.HiveMaintenance.AdditionalFeedingPollen,
			AdditionalFeedingSugarWater: data.HiveMaintenance.AdditionalFeedingSugarWater,
			Photos:                      make([]string, 0),
		},
		IsDeleted: false,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	if data.DiseaseAssessment.VarroaMiteDetected != nil {
		inspectionData.DiseaseAssessment.VarroaMiteDetected = &entity.DiseaseInfo{
			Color: data.DiseaseAssessment.VarroaMiteDetected.Color,
			Value: data.DiseaseAssessment.VarroaMiteDetected.Value,
		}
	}

	for _, formFile := range disseaseAssessmentImagesFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("disseaseAssessment/%v-images-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.DiseaseAssessment.Photos = append(inspectionData.DiseaseAssessment.Photos, imageURL)
	}

	for _, formFile := range harvestImagesFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("harvest/%v-images-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.Harvest.Photos = append(inspectionData.Harvest.Photos, imageURL)
	}

	for _, formFile := range hiveKeeperImagesormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("hiveKeeper/%v-images-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.HiveKeeperDetails.Photos = append(inspectionData.HiveKeeperDetails.Photos, imageURL)
	}

	for _, formFile := range hiveMaintenanceHarvestImagesFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("hiveMaintenanceHarvestImage/%v-images-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.HiveMaintenance.Photos = append(inspectionData.HiveMaintenance.Photos, imageURL)
	}

	for _, formFile := range additionalImagesFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("additional/%v-images-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.Additional.Photos = append(inspectionData.Additional.Photos, imageURL)
	}

	for _, formFile := range generalHivHealthImagesFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("generalHivHealth/%v-images-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		inspectionData.GeneralHiveHealth.Photos = append(inspectionData.GeneralHiveHealth.Photos, imageURL)
	}

	severityColor := determineSeverityColor(inspectionData)

	pdfData, err := generateInspectionPDF(inspectionData, severityColor, userData.Subscription.IsSubscribed)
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

	if !userData.Subscription.IsSubscribed {
		if data.Email == nil || *data.Email == "" {
			return c.Status(400).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "You are not subscribed. Please provide an email to receive the report, or subscribe to skip this requirement.",
			})
		}
		_, err = utils.SendBeeInspectionReport(*data.Email, userData.UserName, pdfURL)
		if err != nil {
			return c.Status(500).JSON(home.AddDefaultValueResDto{
				Status:  false,
				Message: "Internal server error, while sending email: " + err.Error(),
			})
		}
	}

	fitnessRes := home.AddDefaultValueResDto{
		Status:  true,
		Message: "Inspection added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}

func generateInspectionPDF(inspection entity.InspectionEntity, severityColor string, isSubsribedUser bool) ([]byte, error) {

	pdf := gofpdf.New("P", "mm", "A4", "")

	pdf.SetHeaderFunc(func() {
		pdf.Rect(5, 5, 200, 287, "D")
	})

	pdf.SetMargins(10, 10, 10)
	pdf.SetFont("Arial", "B", 20)
	pdf.AddPage()

	logoPath := "private/images/logo.png"
	logoWidth := 30.0
	logoHeight := 30.0
	pageWidth, _ := pdf.GetPageSize()
	logoX := (pageWidth - logoWidth) / 2
	logoY := 10.0

	pdf.ImageOptions(logoPath, logoX, logoY, logoWidth, logoHeight, false, gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}, 0, "")
	pdf.SetY(logoY + logoHeight + 2)
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(0, 10, "Bee Inspections", "", 1, "C", false, 0, "")
	severityX := pageWidth - 20
	severityY := 20.0
	circleRadius := 5.0

	switch severityColor {
	case "Red":
		pdf.SetFillColor(255, 0, 0)
	case "Green":
		pdf.SetFillColor(0, 150, 0)
	case "Yellow":
		pdf.SetFillColor(255, 179, 0)
	default:
		pdf.SetFillColor(255, 0, 0)
	}

	// Draw a filled circle as a severity indicator
	pdf.Circle(severityX, severityY, circleRadius, "F")

	pdf.Ln(5)

	pdf.CellFormat(0, 15, "Inspection Report", "0", 1, "C", false, 0, "")
	pdf.Ln(5)

	// Section Header: Hive Keeper Details
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Hive + Keeper Details", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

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
	pdf.Cell(40, 10, "Date & Time: "+inspection.HiveKeeperDetails.DateTime.Format("2006-01-02 15:04:05"))
	pdf.Ln(8)
	pdf.Cell(40, 10, "Weather: "+inspection.HiveKeeperDetails.Weather)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Temperature: "+inspection.HiveKeeperDetails.Temperature)
	pdf.Ln(12)

	if isSubsribedUser {
		if len(inspection.HiveKeeperDetails.Photos) > 0 {
			imagePath, imageType, err := downloadImageFromURL(inspection.HiveKeeperDetails.Photos[0])
			if err == nil {
				width := 20.0
				height := 20.0
				x := 12.0
				y := pdf.GetY()

				pdf.ImageOptions(imagePath, x, y, width, height, false, gofpdf.ImageOptions{
					ImageType: imageType, ReadDpi: true,
				}, 0, "")

				pdf.Ln(25)
				_ = os.Remove(imagePath)
			} else {
				pdf.Cell(40, 10, "Photo: Failed to load image")
				pdf.Ln(8)
			}
		} else {
			pdf.Cell(40, 10, "Photo: N/A")
			pdf.Ln(8)
		}
	}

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
	pdf.Cell(40, 10, "Brood Amount: "+inspection.GeneralHiveHealth.BroodAmount)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Brood Pattern: "+inspection.GeneralHiveHealth.BroodPattern)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Food Store (Honey): "+inspection.GeneralHiveHealth.FoodStoreHoney)
	pdf.Ln(8)
	pdf.Cell(40, 10, "Food Store (Pollen): "+inspection.GeneralHiveHealth.FoodStorePollen)
	pdf.Ln(10)

	if isSubsribedUser {
		if len(inspection.GeneralHiveHealth.Photos) > 0 {
			imagePath, imageType, err := downloadImageFromURL(inspection.GeneralHiveHealth.Photos[0])
			if err == nil {
				width := 20.0
				height := 20.0
				x := 12.0
				y := pdf.GetY()

				pdf.ImageOptions(imagePath, x, y, width, height, false, gofpdf.ImageOptions{
					ImageType: imageType, ReadDpi: true,
				}, 0, "")

				pdf.Ln(25)
				_ = os.Remove(imagePath)
			} else {
				pdf.Cell(40, 10, "Photo: Failed to load image")
				pdf.Ln(8)
			}
		} else {
			pdf.Cell(40, 10, "Photo: N/A")
			pdf.Ln(8)
		}
	}

	// Section Header: Disease Assessment
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Disease Assessment", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 10, fmt.Sprintf("Varroa Mite Detection Test Conducted: %s (%s)", inspection.DiseaseAssessment.VarroaMiteDetectionTestConducted.Value, inspection.DiseaseAssessment.VarroaMiteDetectionTestConducted.Color))
	pdf.Ln(8)

	if inspection.DiseaseAssessment.VarroaMiteDetected != nil {
		pdf.Cell(40, 10, fmt.Sprintf("Varroa Mite Detected: %s (%s)",
			inspection.DiseaseAssessment.VarroaMiteDetected.Value,
			inspection.DiseaseAssessment.VarroaMiteDetected.Color))
		pdf.Ln(8)
	}

	pdf.Cell(40, 10, fmt.Sprintf("American Foul Brood: %s (%s)", inspection.DiseaseAssessment.AmericanFoulBrood.Value, inspection.DiseaseAssessment.AmericanFoulBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("European Foul Brood: %s (%s)", inspection.DiseaseAssessment.EuropeanFoulBrood.Value, inspection.DiseaseAssessment.EuropeanFoulBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Chalk Brood: %s (%s)", inspection.DiseaseAssessment.ChalkBrood.Value, inspection.DiseaseAssessment.ChalkBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Sac Brood: %s (%s)", inspection.DiseaseAssessment.SacBrood.Value, inspection.DiseaseAssessment.SacBrood.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Small Hive Beetle (Larve): %s (%s)", inspection.DiseaseAssessment.SmallHiveBeetleLarvae.Value, inspection.DiseaseAssessment.SmallHiveBeetleLarvae.Color))
	pdf.Ln(8)

	pdf.Cell(40, 10, fmt.Sprintf("Small Hive Beetle (Adult - more than 10): %s (%s)", inspection.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Value, inspection.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen.Color))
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
	pdf.Ln(10)

	if isSubsribedUser {
		if len(inspection.DiseaseAssessment.Photos) > 0 {
			imagePath, imageType, err := downloadImageFromURL(inspection.DiseaseAssessment.Photos[0])
			if err == nil {
				width := 20.0
				height := 20.0
				x := 12.0
				y := pdf.GetY()

				pdf.ImageOptions(imagePath, x, y, width, height, false, gofpdf.ImageOptions{
					ImageType: imageType, ReadDpi: true,
				}, 0, "")

				pdf.Ln(25)
				_ = os.Remove(imagePath)
			} else {
				pdf.Cell(40, 10, "Photo: Failed to load image")
				pdf.Ln(8)
			}
		} else {
			pdf.Cell(40, 10, "Photo: N/A")
			pdf.Ln(8)
		}
	}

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
	pdf.Ln(10)

	if isSubsribedUser {
		if len(inspection.HiveMaintenance.Photos) > 0 {
			imagePath, imageType, err := downloadImageFromURL(inspection.HiveMaintenance.Photos[0])
			if err == nil {
				width := 20.0
				height := 20.0
				x := 12.0
				y := pdf.GetY()

				pdf.ImageOptions(imagePath, x, y, width, height, false, gofpdf.ImageOptions{
					ImageType: imageType, ReadDpi: true,
				}, 0, "")

				pdf.Ln(25)
				_ = os.Remove(imagePath)
			} else {
				pdf.Cell(40, 10, "Photo: Failed to load image")
				pdf.Ln(8)
			}
		} else {
			pdf.Cell(40, 10, "Photo: N/A")
			pdf.Ln(8)
		}
	}

	// Section Header: Harvest
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Harvest", "0", 1, "C", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Frame Harvested: "+inspection.Harvest.FrameHarvested)
	pdf.Ln(10)

	if isSubsribedUser {
		if len(inspection.Harvest.Photos) > 0 {
			imagePath, imageType, err := downloadImageFromURL(inspection.Harvest.Photos[0])
			if err == nil {
				width := 20.0
				height := 20.0
				x := 12.0
				y := pdf.GetY()

				pdf.ImageOptions(imagePath, x, y, width, height, false, gofpdf.ImageOptions{
					ImageType: imageType, ReadDpi: true,
				}, 0, "")

				pdf.Ln(25)
				_ = os.Remove(imagePath)
			} else {
				pdf.Cell(40, 10, "Photo: Failed to load image")
				pdf.Ln(8)
			}
		} else {
			pdf.Cell(40, 10, "Photo: N/A")
			pdf.Ln(8)
		}
	}

	// Section Header: Additional Information
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 10, "Additional Information", "0", 1, "C", false, 0, "")
	pdf.Ln(5)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Comment: "+inspection.Additional.Comment)
	pdf.Ln(10)
	if isSubsribedUser {
		if len(inspection.Additional.Photos) > 0 {
			imagePath, imageType, err := downloadImageFromURL(inspection.Additional.Photos[0])
			if err == nil {
				width := 20.0
				height := 20.0
				x := 12.0
				y := pdf.GetY()

				pdf.ImageOptions(imagePath, x, y, width, height, false, gofpdf.ImageOptions{
					ImageType: imageType, ReadDpi: true,
				}, 0, "")

				pdf.Ln(25)
				_ = os.Remove(imagePath)
			} else {
				pdf.Cell(40, 10, "Photo: Failed to load image")
				pdf.Ln(8)
			}
		} else {
			pdf.Cell(40, 10, "Photo: N/A")
			pdf.Ln(8)
		}
	}

	if !isSubsribedUser {
		pdf.SetFont("Arial", "I", 12)
		pdf.SetTextColor(0, 0, 0)
		pdf.MultiCell(0, 10, "**Photos are not available for Free account users**", "", "C", false)
		pdf.Ln(15)
	}

	pdf.SetFont("Arial", "I", 12)
	pdf.SetTextColor(100, 100, 100)
	pdf.MultiCell(0, 10, "This report has been generated using Bee Inspections App", "", "C", false)

	pdf.Ln(2)

	pdf.SetTextColor(0, 0, 255)
	pdf.SetFont("Arial", "I", 12)
	link := pdf.AddLink()
	pdf.SetLink(link, 0, 0)
	pdf.CellFormat(0, 10, "www.BeeInspections.com", "", 1, "C", false, 0, "https://www.BeeInspections.com")

	pdf.CellFormat(0, 10, "Hello@BeeInspections.com", "", 1, "C", false, 0, "mailto:Hello@BeeInspections.com")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func downloadImageFromURL(url string) (string, string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("bad status: %s", resp.Status)
	}

	imgBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	format, err := detectImageFormat(bytes.NewReader(imgBytes))
	if err != nil {
		return "", "", err
	}

	ext := format
	if ext == "jpeg" {
		ext = "jpg"
	}

	tmpFile, err := os.CreateTemp("", "img_*.tmp")
	if err != nil {
		return "", "", err
	}

	filename := tmpFile.Name() + "." + ext

	err = os.WriteFile(filename, imgBytes, 0644)
	if err != nil {
		return "", "", err
	}

	return filename, strings.ToUpper(ext), nil
}

func detectImageFormat(r io.Reader) (string, error) {
	_, format, err := image.DecodeConfig(r)
	if err != nil {
		return "", fmt.Errorf("unable to detect image format: %v", err)
	}
	switch format {
	case "jpeg", "png":
		return format, nil
	default:
		return "", fmt.Errorf("unsupported image format: %s", format)
	}
}
