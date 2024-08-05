package websiteUsersHandlers

import (
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary add permissions
// @Description add permissions
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
// @Param userId query string false "user id"
// @Param customer body websiteUsers.AddPermissionReqDto true "add permissions"
// @Produce json
// @Success 200 {object} websiteUsers.AddPermissionResDto
// @Router /admin/websiteUsers/add-permissions [post]
func AddPermission(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("user")
		data         websiteUsers.AddPermissionReqDto
	)

	userId := c.Query("userId", "")
	if userId == "" {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "userId is mandatory",
		})
	}

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": userId}

	update := bson.M{
		"$set": bson.M{
			"permissions.incidentExport":         data.IncidentExport,
			"permissions.calculator.calculator":  data.Calculator,
			"permissions.calculator.sheetNumber": data.SheetNumber,
		},
	}
	
	if data.SheetNumber != "" {
		update["$set"].(bson.M)["permissions.calculator.sheetIds"] = data.SheetIds
	} else {
		update["$unset"] = bson.M{"permissions.calculator.sheetIds": ""}
	}

	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "Failed to update permissions data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "customer not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(websiteUsers.AddPermissionResDto{
		Status:  true,
		Message: "Permissions added successfully",
	})
}
