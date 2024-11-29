package salesEntry

import (
	"strings"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// SwapSerialNumber swaps the serial numbers of two sales entries
// @Summary swap serial number
// @Description swap serial number
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param salesEntryIds query string true "Comma-separated IDs of two sales entries"
// @Produce json
// @Success 200 {object} salesentry.SwapSerialNumberRes
// @Router /admin/salesEntry/swap-serialNumber [post]
func SwapSerialNumber(c *fiber.Ctx) error {
	salesEntryIds := c.Query("salesEntryIds", "")

	salesEntryIdsStrs := strings.Split(salesEntryIds, ",")
	if len(salesEntryIdsStrs) != 2 {
		return c.Status(fiber.StatusBadRequest).JSON(salesentry.SwapSerialNumberRes{
			Status:  false,
			Message: "Please provide exactly two sales entry IDs",
		})
	}

	var salesEntryObjIDs []primitive.ObjectID
	for _, salesEntryIdStr := range salesEntryIdsStrs {
		salesEntryObjID, err := primitive.ObjectIDFromHex(salesEntryIdStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(salesentry.SwapSerialNumberRes{
				Status:  false,
				Message: "Invalid sales entry ID: " + salesEntryIdStr,
			})
		}
		salesEntryObjIDs = append(salesEntryObjIDs, salesEntryObjID)
	}

	salesEntryColl := database.GetCollection("salesEntry")

	// Fetch the sales entries by their ObjectIDs
	var salesEntries []bson.M
	filter := bson.M{"_id": bson.M{"$in": salesEntryObjIDs}}
	cursor, err := salesEntryColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.SwapSerialNumberRes{
			Status:  false,
			Message: "Failed to fetch sales entries: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &salesEntries); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.SwapSerialNumberRes{
			Status:  false,
			Message: "Failed to decode sales entries: " + err.Error(),
		})
	}

	if len(salesEntries) != 2 {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.SwapSerialNumberRes{
			Status:  false,
			Message: "Exactly two sales entries must exist for the given IDs",
		})
	}

	// Extract the serial numbers
	serialNumber1 := salesEntries[0]["serialNumber"].(int32)
	id1 := salesEntries[0]["_id"].(primitive.ObjectID)
	serialNumber2 := salesEntries[1]["serialNumber"].(int32)
	id2 := salesEntries[1]["_id"].(primitive.ObjectID)
	// fmt.Println(serialNumber1)
	// fmt.Println(serialNumber2)
	// fmt.Println(salesEntryObjIDs[0])
	// fmt.Println(salesEntryObjIDs[1])
	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		_, err = salesEntryColl.UpdateOne(sessCtx, bson.M{"_id": id1}, bson.M{
			"$set": bson.M{"serialNumber": serialNumber2},
		})
		if err != nil {
			return nil, err
		}

		_, err = salesEntryColl.UpdateOne(sessCtx, bson.M{"_id": id2}, bson.M{
			"$set": bson.M{"serialNumber": serialNumber1},
		})
		if err != nil {
			return nil, err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.SwapSerialNumberRes{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.SwapSerialNumberRes{
		Status:  true,
		Message: "Serial numbers swapped successfully",
	})
}
