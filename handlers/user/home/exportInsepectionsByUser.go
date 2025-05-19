package homeHandlers

import (
	"bee_inspection/database"
	"bee_inspection/dto/user/home"
	"bee_inspection/entity"
	"bee_inspection/utils"
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary export inspections
// @Description export inspections
// @Tags home
// @Accept multipart/form-data
// @Param user body home.ExportInspectionsReqDto true "export inspection"
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} home.ExportInspectionResDto
// @Router /user/home/export-inspections [post]
func ExportinspectionsByUser(c *fiber.Ctx) error {
	filter := bson.M{
		"isDeleted": false,
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := database.GetCollection("user").Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(home.GetInspectionPaginationRes{
				Status:  false,
				Message: "No users found",
				Data:    []home.GetInspectionRes{},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
			Status:  false,
			Message: "Failed to fetch users: " + err.Error(),
			Data:    []home.GetInspectionRes{},
		})
	}
	defer cursor.Close(ctx)

	var users []entity.UserEntity
	for cursor.Next(ctx) {
		var user entity.UserEntity
		if err := cursor.Decode(&user); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(home.GetInspectionPaginationRes{
				Status:  false,
				Message: "Failed to decode inspection: " + err.Error(),
				Data:    []home.GetInspectionRes{},
			})
		}
		users = append(users, user)
	}

	// Now, call ExportAllInspectionsToExcel with the map
	fileBuffer, err := createExcelFile(users)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to export inspections to Excel" + err.Error(),
		})
	}

	// Generate a file name for S3
	fileName := fmt.Sprintf("exportFile/inspections-%s.xlsx", time.Now().Format("20060102_150405"))

	// Temporarily save the file to disk
	tmpPath := "temp_export.xlsx"
	if err := os.WriteFile(tmpPath, fileBuffer.Bytes(), 0644); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to save exported file",
		})
	}

	// Open the file and upload to S3
	file, err := os.Open(tmpPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to upload file to S3",
		})
	}
	defer file.Close()

	// Upload to S3 and get the URL
	url, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.ExportInspectionResDto{
			Status:  false,
			Message: "Failed to upload file to S3",
		})
	}

	// Return the result
	return c.Status(fiber.StatusOK).JSON(home.ExportInspectionResDto{
		Status:        true,
		Message:       "Inspections Exported Successfully",
		ExportedFiles: []string{url},
	})
}
func createExcelFile(users []entity.UserEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Inspections"
	f.SetSheetName("Sheet1", sheetName)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})

	mainHeaderStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})

	// Define sub-headers
	diseaseHeaders := []string{
		"Varroa Mite Detection Test Conducted (Color)", "Varroa Mite Detection Test Conducted (Value)",
		"Varroa Mite Detected (Color)", "Varroa Mite Detected (Value)",
		"American Foul Brood (Color)", "American Foul Brood (Value)",
		"European Foul Brood (Color)", "European Foul Brood (Value)",
		"Chalk Brood (Color)", "Chalk Brood (Value)",
		"Sac Brood (Color)", "Sac Brood (Value)",
		"Small Hive Beetle Larvae (Color)", "Small Hive Beetle Larvae (Value)",
		"Small Hive Beetle Adult More Than Ten (Color)", "Small Hive Beetle Adult More Than Ten (Value)",
		"Wax Moth (Color)", "Wax Moth (Value)",
		"Swarm Cells (Color)", "Swarm Cells (Value)",
		"Ants (Color)", "Ants (Value)",
		"Unusual Smell (Color)", "Unusual Smell (Value)",
		"Mould (Color)", "Mould (Value)",
	}

	headers := []string{
		"User Name", "Email",
		"Premium Subscription", "Report Rank",
		"Beekeeper/Inspector", "Registration Number", "Apiary Name", "Hive Identifier", "Apiary Postal Code (GPS COORDINATES)", "Date Time", "Weather", "Temperature", // HiveKeeper Details
		"Queen Location", "No. of Supers", "Population", "Temperament", "Brood Amount", "Brood Pattern", "Food Store Honey", "Food Store Pollen", // General Hive Health
	}
	headers = append(headers, diseaseHeaders...)
	headers = append(headers,
		"Hive beetle trap changed", "Drone Uncapping", "Brood Frame Check",
		"Additional Feeding Pollen", "Additional Feeding Sugar Water",
		"Frames Harvested",
		"Comments",
	)

	mainHeaders := []struct {
		Title string
		Span  int
	}{
		{"", 2},
		{"", 1},
		{"", 1},
		{"Hive + Keeper Details", 8},
		{"General Hive Health", 8},
		{"Disease Assessment", len(diseaseHeaders)},
		{"Hive Maintenance", 5},
		{"Harvest", 1},
		{"Additional", 1},
	}

	colIndex := 1
	for _, section := range mainHeaders {
		if section.Span == 1 {
			cell, _ := excelize.CoordinatesToCellName(colIndex, 1)
			f.SetCellValue(sheetName, cell, section.Title)
			f.SetCellStyle(sheetName, cell, cell, mainHeaderStyle)
		} else {
			startCell, _ := excelize.CoordinatesToCellName(colIndex, 1)
			endCell, _ := excelize.CoordinatesToCellName(colIndex+section.Span-1, 1)
			f.MergeCell(sheetName, startCell, endCell)
			f.SetCellValue(sheetName, startCell, section.Title)
			f.SetCellStyle(sheetName, startCell, endCell, mainHeaderStyle)
		}
		colIndex += section.Span
	}

	columnMaxLen := make(map[int]int)

	for colIndex, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIndex+1, 2)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
		columnMaxLen[colIndex] = len(header)
	}

	row := 3
	for _, user := range users {
		filter := bson.M{"isDeleted": false, "userId": user.Id}
		findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
		cursor, err := database.GetCollection("inspection").Find(ctx, filter, findOptions)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				continue
			}
			return nil, err
		}
		defer cursor.Close(ctx)

		var inspections []entity.InspectionEntity
		for cursor.Next(ctx) {
			var inspection entity.InspectionEntity
			if err := cursor.Decode(&inspection); err != nil {
				return nil, err
			}
			inspections = append(inspections, inspection)
		}

		for _, inspection := range inspections {
			hive := inspection.HiveKeeperDetails
			ghh := inspection.GeneralHiveHealth
			hiveMaintenance := inspection.HiveMaintenance
			harvest := inspection.Harvest

			diseaseTypes := []struct {
				Field func(entity.DiseaseAssessment) entity.DiseaseInfo
			}{
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.VarroaMiteDetectionTestConducted }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return safeDereference(d.VarroaMiteDetected) }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.AmericanFoulBrood }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.EuropeanFoulBrood }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.ChalkBrood }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SacBrood }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SmallHiveBeetleLarvae }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SmallHiveBeetleAdultMoreThanTen }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.WaxMoth }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SwarmCells }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.Ants }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.UnusualSmell }},
				{func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.Mould }},
			}

			diseaseValues := []any{}
			for _, disease := range diseaseTypes {
				info := disease.Field(inspection.DiseaseAssessment)
				diseaseValues = append(diseaseValues, info.Color, info.Value)
			}

			subscriptionValue := ""
			if user.Subscription.IsSubscribed {
				subscriptionValue = "Yes"
			} else {
				subscriptionValue = "No"
			}

			severityColor := determineSeverityColor(inspection)

			rowData := []any{
				user.UserName,
				user.Email,
				subscriptionValue,
				severityColor,
				hive.BeekeeperInspector,
				hive.RegistrationNumber,
				hive.ApiaryName,
				hive.HiveIdentifier,
				fmt.Sprintf("%s (%.6f, %.6f)", hive.ApiaryPostalCode, hive.Location.Coordinates[0], hive.Location.Coordinates[1]),
				hive.DateTime.Format("02/01/2006 03:04PM"),
				hive.Weather,
				hive.Temperature,
				ghh.QueenLocation,
				ghh.NoOfSupers,
				ghh.Population,
				ghh.Temperament,
				ghh.BroodAmount,
				ghh.BroodPattern,
				ghh.FoodStoreHoney,
				ghh.FoodStorePollen,
			}

			rowData = append(rowData, diseaseValues...)

			additionalCommentValue := ""
			if inspection.Additional.Comment == "" {
				additionalCommentValue = "N/A"
			} else {
				additionalCommentValue = inspection.Additional.Comment
			}

			rowData = append(rowData,
				hiveMaintenance.BeetleTrapChanged,
				hiveMaintenance.DroneUncapping,
				hiveMaintenance.BroodFrameCheck,
				hiveMaintenance.AdditionalFeedingPollen,
				hiveMaintenance.AdditionalFeedingSugarWater,
				harvest.FrameHarvested,
				additionalCommentValue,
			)

			for colIndex, value := range rowData {
				colName, _ := excelize.ColumnNumberToName(colIndex + 1)
				cell := fmt.Sprintf("%s%d", colName, row)
				f.SetCellValue(sheetName, cell, value)

				strVal := fmt.Sprintf("%v", value)
				if len(strVal) > columnMaxLen[colIndex] {
					columnMaxLen[colIndex] = len(strVal)
				}
			}
			row++
		}
	}

	for colIndex, maxLen := range columnMaxLen {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		width := float64(maxLen) + 5
		f.SetColWidth(sheetName, colName, colName, width)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func safeDereference(d *entity.DiseaseInfo) entity.DiseaseInfo {
	if d == nil {
		return entity.DiseaseInfo{
			Color: "N/A",
			Value: "N/A",
		}
	}

	// Create a copy and sanitize fields
	info := *d

	if strings.TrimSpace(info.Color) == "" {
		info.Color = "N/A"
	}
	if strings.TrimSpace(info.Value) == "" {
		info.Value = "N/A"
	}

	return info
}
