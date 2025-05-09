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

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14},
	})
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12},
	})

	row := 1
	for _, user := range users {
		// Write user details
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "User Details")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
		row++

		userHeaders := []string{"User Name", "Email"}
		for colIndex := range userHeaders {
			colName, _ := excelize.ColumnNumberToName(colIndex + 1)
			f.SetColWidth(sheetName, colName, colName, 20)
		}

		userData := []any{
			user.UserName,
			user.Email,
		}

		for colIndex, header := range userHeaders {
			cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for colIndex, value := range userData {
			colName, _ := excelize.ColumnNumberToName(colIndex + 1)
			cell := fmt.Sprintf("%s%d", colName, row)
			f.SetCellValue(sheetName, cell, value)
		}

		row += 2 

		filter := bson.M{
			"isDeleted": false,
			"userId":    user.Id,
		}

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

		// Write inspections for this user
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Inspections")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
		row++

		inspectionHeaders := []string{"Beekeeper Inspector", "Registration Number", "Apiary Name", "Hive Identifier", "Apiary Postal Code", "Date Time", "Weather", "Temperature", "Photo"}
		for colIndex := range inspectionHeaders {
			colName, _ := excelize.ColumnNumberToName(colIndex + 1)
			f.SetColWidth(sheetName, colName, colName, 20)
		}

		for colIndex, header := range inspectionHeaders {
			cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for _, inspection := range inspections {
			hiveDetails := inspection.HiveKeeperDetails
			data := []any{
				hiveDetails.BeekeeperInspector,
				hiveDetails.RegistrationNumber,
				hiveDetails.ApiaryName,
				hiveDetails.HiveIdentifier,
				hiveDetails.ApiaryPostalCode,
				hiveDetails.DateTime.Format("2006-01-02 15:04:05"),
				hiveDetails.Weather,
				hiveDetails.Temperature,
			}

			for colIndex, value := range data {
				colName, _ := excelize.ColumnNumberToName(colIndex + 1)
				cell := fmt.Sprintf("%s%d", colName, row)
				f.SetCellValue(sheetName, cell, value)
			}

			if len(hiveDetails.Photos) > 0 {
				photoColName, _ := excelize.ColumnNumberToName(len(data) + 1)
				photoCell := fmt.Sprintf("%s%d", photoColName, row)

				f.SetCellHyperLink(sheetName, photoCell, hiveDetails.Photos[0], "External")
				f.SetCellValue(sheetName, photoCell, "View Image")
			}

			row++

			row = writeGeneralHiveHealthDetails(f, sheetName, inspection, row, titleStyle, headerStyle)
			row++
			row = writeDiseaseAssessmentDetails(f, sheetName, inspection, row, titleStyle, headerStyle)
			row++
			row = writeHiveMaintenanceDetails(f, sheetName, inspection, row, titleStyle, headerStyle)
			row++
			row = writeHarvestDetails(f, sheetName, inspection, row, titleStyle, headerStyle)
			row++
			writeAdditionalDetails(f, sheetName, inspection, row, titleStyle, headerStyle)
			row++
		}

		row += 2
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func writeHarvestDetails(f *excelize.File, sheetName string, inspection entity.InspectionEntity, row int, titleStyle, headerStyle int) int {
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Harvest")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
	row++

	harvestHeaders := []string{"Frame Harvested", "Photo"}

	for colIndex := range harvestHeaders {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		f.SetColWidth(sheetName, colName, colName, 20)
	}

	for colIndex, header := range harvestHeaders {
		cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}
	row++

	harvest := inspection.Harvest
	data := []any{
		harvest.FrameHarvested,
	}

	for colIndex, value := range data {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		cell := fmt.Sprintf("%s%d", colName, row)
		f.SetCellValue(sheetName, cell, value)
	}

	if len(harvest.Photos) > 0 {
		photoColName, _ := excelize.ColumnNumberToName(len(data) + 1)
		photoCell := fmt.Sprintf("%s%d", photoColName, row)

		f.SetCellHyperLink(sheetName, photoCell, harvest.Photos[0], "External")

		f.SetCellValue(sheetName, photoCell, "View Image")
	}
	row++

	return row
}

func writeHiveMaintenanceDetails(f *excelize.File, sheetName string, inspection entity.InspectionEntity, row int, titleStyle, headerStyle int) int {
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Hive Maintenance")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
	row++

	hiveMaintenanceHeaders := []string{
		"Beetle Trap Changed", "Drone Uncapping", "Brood Frame Check",
		"Additional Feeding Pollen", "Additional Feeding Sugar Water", "Photo",
	}

	for colIndex := range hiveMaintenanceHeaders {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		f.SetColWidth(sheetName, colName, colName, 20)
	}

	for colIndex, header := range hiveMaintenanceHeaders {
		cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}
	row++

	hiveMaintenance := inspection.HiveMaintenance
	data := []any{
		hiveMaintenance.BeetleTrapChanged,
		hiveMaintenance.DroneUncapping,
		hiveMaintenance.BroodFrameCheck,
		hiveMaintenance.AdditionalFeedingPollen,
		hiveMaintenance.AdditionalFeedingSugarWater,
	}

	for colIndex, value := range data {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		cell := fmt.Sprintf("%s%d", colName, row)
		f.SetCellValue(sheetName, cell, value)
	}

	if len(hiveMaintenance.Photos) > 0 {
		photoColName, _ := excelize.ColumnNumberToName(len(data) + 1)
		photoCell := fmt.Sprintf("%s%d", photoColName, row)
		f.SetCellHyperLink(sheetName, photoCell, hiveMaintenance.Photos[0], "External")
		f.SetCellValue(sheetName, photoCell, "View Image")
	}
	row++

	return row
}

func writeDiseaseAssessmentDetails(f *excelize.File, sheetName string, inspection entity.InspectionEntity, row int, titleStyle, headerStyle int) int {
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Disease Assessment")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
	row++

	diseaseHeaders := []string{"Disease Type", "Color", "Value"}
	for colIndex, header := range diseaseHeaders {
		cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}
	row++

	diseaseTypes := []struct {
		Name  string
		Field func(entity.DiseaseAssessment) entity.DiseaseInfo
	}{
		{"Varroa Mite Detection Test Conducted", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.VarroaMiteDetectionTestConducted }},
		{"Varroa Mite Detected", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return safeDereference(d.VarroaMiteDetected) }},
		{"American Foul Brood", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.AmericanFoulBrood }},
		{"European Foul Brood", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.EuropeanFoulBrood }},
		{"Chalk Brood", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.ChalkBrood }},
		{"Sac Brood", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SacBrood }},
		{"Small Hive Beetle Larvae", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SmallHiveBeetleLarvae }},
		{"Small Hive Beetle Adult More Than Ten", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SmallHiveBeetleAdultMoreThanTen }},
		{"Wax Moth", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.WaxMoth }},
		{"Swarm Cells", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.SwarmCells }},
		{"Ants", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.Ants }},
		{"Unusual Smell", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.UnusualSmell }},
		{"Mould", func(d entity.DiseaseAssessment) entity.DiseaseInfo { return d.Mould }},
	}

	diseaseAssessment := inspection.DiseaseAssessment
	for _, disease := range diseaseTypes {
		info := disease.Field(diseaseAssessment)
		data := []any{disease.Name, info.Color, info.Value}
		for colIndex, value := range data {
			colName, _ := excelize.ColumnNumberToName(colIndex + 1)
			cell := fmt.Sprintf("%s%d", colName, row)
			f.SetCellValue(sheetName, cell, value)
		}
		row++
	}

	return row
}

func writeGeneralHiveHealthDetails(f *excelize.File, sheetName string, inspection entity.InspectionEntity, row int, titleStyle, headerStyle int) int {
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "General Hive Health")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
	row++

	ghhHeaders := []string{"Queen Location", "No. of Supers", "Population", "Temperament", "Brood Amount", "Brood Pattern", "Food Store Honey", "Food Store Pollen", "Photo"}

	for colIndex := range ghhHeaders {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		f.SetColWidth(sheetName, colName, colName, 20)
	}

	for colIndex, header := range ghhHeaders {
		cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}
	row++

	ghh := inspection.GeneralHiveHealth
	data := []any{
		ghh.QueenLocation,
		ghh.NoOfSupers,
		ghh.Population,
		ghh.Temperament,
		ghh.BroodAmount,
		ghh.BroodPattern,
		ghh.FoodStoreHoney,
		ghh.FoodStorePollen,
	}

	for colIndex, value := range data {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		cell := fmt.Sprintf("%s%d", colName, row)
		f.SetCellValue(sheetName, cell, value)
	}

	if len(ghh.Photos) > 0 {
		photoColName, _ := excelize.ColumnNumberToName(len(data) + 1)
		photoCell := fmt.Sprintf("%s%d", photoColName, row)

		f.SetCellHyperLink(sheetName, photoCell, ghh.Photos[0], "External")

		f.SetCellValue(sheetName, photoCell, "View Image")
	}
	row++

	return row
}

func writeAdditionalDetails(f *excelize.File, sheetName string, inspection entity.InspectionEntity, row int, titleStyle, headerStyle int) int {
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Additional")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), titleStyle)
	row++

	additionalHeaders := []string{"Comment", "Photo"}

	for colIndex := range additionalHeaders {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		f.SetColWidth(sheetName, colName, colName, 20)
	}

	for colIndex, header := range additionalHeaders {
		cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}
	row++

	data := []any{
		inspection.Additional.Comment,
	}

	for colIndex, value := range data {
		colName, _ := excelize.ColumnNumberToName(colIndex + 1)
		cell := fmt.Sprintf("%s%d", colName, row)
		f.SetCellValue(sheetName, cell, value)
	}

	if len(inspection.Additional.Photos) > 0 {
		photoColName, _ := excelize.ColumnNumberToName(len(data) + 1)
		photoCell := fmt.Sprintf("%s%d", photoColName, row)

		f.SetCellHyperLink(sheetName, photoCell, inspection.Additional.Photos[0], "External")

		f.SetCellValue(sheetName, photoCell, "View Image")
	}
	row++

	return row
}

func safeDereference(d *entity.DiseaseInfo) entity.DiseaseInfo {
	if d != nil {
		return *d
	}
	return entity.DiseaseInfo{}
}
