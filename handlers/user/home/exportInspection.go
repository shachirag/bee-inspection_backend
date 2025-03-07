package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"
	"bee_inspection/utils"
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary export inspections
// @Description export inspections
// @Tags home
// @Accept multipart/form-data
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} home.ExportInspectionResDto
// @Router /user/home/export-inspections [get]
func Exportinspections(c *fiber.Ctx) error {
	inspectionColl := database.GetCollection("inspection")
	// middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		// "userId":    middlewareData.Id,
		"isDeleted": false,
	}

	var inspections []entity.InspectionEntity
	cursor, err := inspectionColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "failed to get inspections",
		})
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var inspectionData entity.InspectionEntity
		if err := cursor.Decode(&inspectionData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
				Status:  false,
				Message: "failed to decode inspections",
			})
		}
		inspections = append(inspections, inspectionData)
	}

	fileBuffer, err := createExcelFile(inspections)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "failed to create excel file: " + err.Error(),
		})
	}

	fileName := "excelFile.xlsx"
	if err := os.WriteFile(fileName, fileBuffer.Bytes(), 0644); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to save Excel file",
		})
	}

	file, err := os.Open(fileName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to open excel file",
		})
	}
	defer file.Close()

	exportTime := time.Now().UTC()
	id := primitive.NewObjectID()
	fileName = fmt.Sprintf("exportFile/%v-inspections-%s.xlsx", id.Hex(), exportTime)

	csvPath, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to upload to S3",
		})
	}

	return c.Status(fiber.StatusOK).JSON(home.ExportInspectionResDto{
		Status:       true,
		Message:      "Inspections Exported Successfully",
		ExportedFile: csvPath,
	})
}
func createExcelFile(inspections []entity.InspectionEntity) (*bytes.Buffer, error) {
	file := excelize.NewFile()
	sheetName := "Inspections"
	file.SetSheetName("Sheet1", sheetName)

	sections := []struct {
		Title    string
		Fields   []string
		GetValue func(inspection entity.InspectionEntity) []interface{}
	}{
		{"Hive Keeper Details",
			[]string{"Beekeeper Inspector", "Registration Number", "Apiary Name", "Hive Identifier", "Apiary Postal Code", "Location", "DateTime", "Temperature", "Weather", "Photo"},
			func(inspection entity.InspectionEntity) []interface{} {
				return []interface{}{
					inspection.HiveKeeperDetails.BeekeeperInspector,
					inspection.HiveKeeperDetails.RegistrationNumber,
					inspection.HiveKeeperDetails.ApiaryName,
					inspection.HiveKeeperDetails.HiveIdentifier,
					inspection.HiveKeeperDetails.ApiaryPostalCode,
					inspection.HiveKeeperDetails.Location,
					inspection.HiveKeeperDetails.DateTime.Format("2006-01-02 15:04:05"),
					inspection.HiveKeeperDetails.Temperature,
					inspection.HiveKeeperDetails.Weather,
					inspection.HiveKeeperDetails.Photo,
				}
			},
		},
		{"General Hive Health",
			[]string{"Queen Location", "No of Supers", "Population", "Temperament", "Brood Pattern", "Brood Amount", "Food Store Honey", "Food Store Pollen", "Photo"},
			func(inspection entity.InspectionEntity) []interface{} {
				return []interface{}{
					inspection.GeneralHiveHealth.QueenLocation,
					inspection.GeneralHiveHealth.NoOfSupers,
					inspection.GeneralHiveHealth.Population,
					inspection.GeneralHiveHealth.Temperament,
					inspection.GeneralHiveHealth.BroodPattern,
					inspection.GeneralHiveHealth.BroodAmount,
					inspection.GeneralHiveHealth.FoodStoreHoney,
					inspection.GeneralHiveHealth.FoodStorePollen,
					inspection.GeneralHiveHealth.Photo,
				}
			},
		},
		{"Disease Assessment",
			[]string{"American Foul Brood", "European Foul Brood", "Varroa Mite Detection Test Conducted", "Varroa Mite Detected", "Chalk Brood", "Sac Brood", "Small Hive Beetle Larvae", "Small Hive Beetle Adult >10", "Wax Moth", "Swarm Cells", "Ants", "Unusual Smell", "Mould", "Photo"},
			func(inspection entity.InspectionEntity) []interface{} {
				return []interface{}{
					inspection.DiseaseAssessment.AmericanFoulBrood,
					inspection.DiseaseAssessment.EuropeanFoulBrood,
					inspection.DiseaseAssessment.VarroaMiteDetectionTestConducted,
					inspection.DiseaseAssessment.VarroaMiteDetected,
					inspection.DiseaseAssessment.ChalkBrood,
					inspection.DiseaseAssessment.SacBrood,
					inspection.DiseaseAssessment.SmallHiveBeetleLarvae,
					inspection.DiseaseAssessment.SmallHiveBeetleAdultMoreThanTen,
					inspection.DiseaseAssessment.WaxMoth,
					inspection.DiseaseAssessment.SwarmCells,
					inspection.DiseaseAssessment.Ants,
					inspection.DiseaseAssessment.UnusualSmell,
					inspection.DiseaseAssessment.Mould,
					inspection.DiseaseAssessment.Photo,
				}
			},
		},
		{"Additional",
			[]string{"Comment", "Photo"},
			func(inspection entity.InspectionEntity) []interface{} {
				return []interface{}{
					inspection.Additional.Comment, inspection.Additional.Photo,
				}
			},
		},
		{"Harvest", []string{"Frame Harvested", "Photo"},
			func(inspection entity.InspectionEntity) []interface{} {
				return []interface{}{
					inspection.Harvest.FrameHarvested, inspection.Harvest.Photo,
				}
			},
		},
		{"Hive Maintenance", []string{"Beetle Trap Changed", "Drone Uncapping", "Brood Frame Check", "Additional Feeding Pollen", "Additional Feeding Sugar Water", "Photo"},
			func(inspection entity.InspectionEntity) []interface{} {
				return []interface{}{
					inspection.HiveMaintenance.BeetleTrapChanged,
					inspection.HiveMaintenance.DroneUncapping,
					inspection.HiveMaintenance.BroodFrameCheck,
					inspection.HiveMaintenance.AdditionalFeedingPollen,
					inspection.HiveMaintenance.AdditionalFeedingSugarWater,
					inspection.HiveMaintenance.Photo,
				}
			},
		},
	}

	rowIndex := 1
	for _, inspection := range inspections {
		for _, section := range sections {
			file.SetCellValue(sheetName, fmt.Sprintf("A%d", rowIndex), section.Title)
			rowIndex++
			for i, field := range section.Fields {
				file.SetCellValue(sheetName, fmt.Sprintf("A%d", rowIndex), field)
				file.SetCellValue(sheetName, fmt.Sprintf("B%d", rowIndex), section.GetValue(inspection)[i])
				rowIndex++
			}
			rowIndex++
		}
	}

	buf, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	return buf, nil
}
