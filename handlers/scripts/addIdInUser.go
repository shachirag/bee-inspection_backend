package scripts

import (
	"context"
	"log"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func UpdateStoreWithUserIds(c *fiber.Ctx) error {
	// Step 1: Fetch users from the newUsers collection where role is "dealer"
	usersCollection := database.GetCollection("user") // Assuming db is your MongoDB instance
	filter := bson.M{"role": "masterAgent"}                    // Filter based on the dealer role

	// Fetch all dealers
	cursor, err := usersCollection.Find(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Failed to fetch users",
		})
	}
	defer cursor.Close(context.Background())

	// Loop through all the users (dealers)
	for cursor.Next(context.Background()) {
		var user entity.VeryUserEntity
		if err := cursor.Decode(&user); err != nil {
			log.Fatal(err)
			continue
		}

		// Step 2: Search for stores where dealer.firstName matches the dealer's firstName
		storeCollection := database.GetCollection("store") // Assuming db is your MongoDB instance

		// Search for stores where dealer.firstName matches the user's firstName
		storeFilter := bson.M{
			"masterAgent.firstName": user.MasterAgent.FirstName, // Match dealer first name
		}

		update := bson.M{
			"$set": bson.M{
				"masterAgent.id": user.Id,
			},
		}

		// Execute the update query for matching stores
		_, err := storeCollection.UpdateMany(context.Background(), storeFilter, update)
		if err != nil {
			log.Fatal(err)
			return c.Status(500).JSON(dealer.SendEmailDealerResDto{
				Status:  false,
				Message: "Failed to update store",
			})
		}
	}

	// Step 3: Respond with a success message
	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully updated store with dealer IDs",
	})
}
