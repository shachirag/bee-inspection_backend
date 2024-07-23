package websiteUsersHandlers

import (
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary add permissions
// @Description add permissions
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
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

	userObjId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: "failed to covert object Id",
		})
	}

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddPermissionResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": userObjId}

	permissionData := entity.Permissions{
		IncidentExport: data.IncidentExport,
		Calculator: entity.Calculator{
			Calculator:  data.Calculator,
			SheetNumber: data.SheetNumber,
		},
	}

	update := bson.M{
		"$set": permissionData,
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
