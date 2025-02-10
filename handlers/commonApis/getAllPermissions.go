package commonApis

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch permissions
// @Description Fetch permissions
// @Tags commonApis
// @Accept application/json
// @Param role query string false "role"
// @Produce json
// @Success 200 {object} dealer.GetPermissionsResDto
// @Router /customerAdmin/common/get-permissions [get]
func FetchPermissions(c *fiber.Ctx) error {
	role := c.Query("role", "")

	var permissionsData entity.PermissionsMisc
	miscColl := database.GetCollection("misc")
	err := miscColl.FindOne(ctx, bson.M{"_id": "permissions"}).Decode(&permissionsData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetPermissionsResDto{
			Status:  false,
			Message: "Failed to fetch permissions from MongoDB: " + err.Error(),
		})
	}

	permissions := mapPermissionsToResponse(role, permissionsData)

	return c.Status(fiber.StatusOK).JSON(dealer.GetPermissionsResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data:    permissions,
	})
}

func mapPermissionsToResponse(role string, permissionsData entity.PermissionsMisc) dealer.PermissionsResponse {
	allPermissions := convertPermissions(permissionsData.Permissions)

	var defaultPermissions dealer.AllPermissions
	switch role {
	case "dealer":
		defaultPermissions = convertDefaultPermissions(*permissionsData.DealerDefaultPermissions)
	case "masterAgent":
		defaultPermissions = convertDefaultPermissions(*permissionsData.MasterAgentDefaultPermissions)
	case "districtManager":
		defaultPermissions = convertDefaultPermissions(*permissionsData.DistrictManagerDefaultPermissions)
	case "storeManager":
		defaultPermissions = convertDefaultPermissions(*permissionsData.StoreManagerDefaultPermissions)
	case "storeAssociateManager":
		defaultPermissions = convertDefaultPermissions(*permissionsData.StoreAssociateManagerDefaultPermissions)
	case "storeAssociate":
		defaultPermissions = convertDefaultPermissions(*permissionsData.StoreAssociateDefaultPermissions)
	case "operation":
		defaultPermissions = convertDefaultPermissions(*permissionsData.OperationsDefaultPermissions)
	default:
		defaultPermissions = dealer.AllPermissions{}
	}

	return dealer.PermissionsResponse{
		AllPermissions:     allPermissions,
		DefaultPermissions: defaultPermissions,
	}
}

func convertPermissions(permissions entity.AllPermissions) dealer.AllPermissions {

	var calculatorPermissions []dealer.CalculatorData
	for _, permission := range permissions.Calculator {
		calculatorPermissions = append(calculatorPermissions, dealer.CalculatorData{
			Calculator: permission.Calculator,
			Sheets:     mapSheetsDataDetailRes(permission.Sheets),
		})
	}

	convertedPermissions := dealer.AllPermissions{
		Calculator:     calculatorPermissions,
		IncidentReport: permissions.IncidentReports,
		Sales:          permissions.Sales,
	}

	return convertedPermissions
}

func mapSheetsDataDetailRes(input *[]entity.SheetsData) *[]dealer.SheetsData {
	if input == nil {
		return nil
	}

	result := make([]dealer.SheetsData, len(*input))
	for i, sheet := range *input {
		result[i] = dealer.SheetsData{
			SheetNumber: sheet.SheetNumber,
			SheetId:     sheet.SheetId,
		}
	}
	return &result
}

func convertDefaultPermissions(permissions entity.AllPermissions) dealer.AllPermissions {

	var calculatorPermissions []dealer.CalculatorData
	for _, permission := range permissions.Calculator {
		calculatorPermissions = append(calculatorPermissions, dealer.CalculatorData{
			Calculator: permission.Calculator,
			Sheets:     mapSheetsDataDetailRes(permission.Sheets),
		})
	}

	convertedPermissions := dealer.AllPermissions{
		IncidentReport: permissions.IncidentReports,
		Sales:          permissions.Sales,
		Calculator:     calculatorPermissions,
	}
	return convertedPermissions
}
