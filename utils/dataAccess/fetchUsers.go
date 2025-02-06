package dataAccess

import (
	"context"
	"tbvAssistant/database"
	"tbvAssistant/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func FetchUserDetails(userIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.VeryUserEntity, error) {
	userDetails := make(map[primitive.ObjectID]entity.VeryUserEntity)
	if len(userIDs) > 0 {
		userFilter := bson.M{"_id": bson.M{"$in": userIDs}}
		userCur, err := database.GetCollection("user").Find(ctx, userFilter)
		if err != nil {
			return nil, err
		}
		defer userCur.Close(ctx)

		for userCur.Next(ctx) {
			var user entity.VeryUserEntity
			err := userCur.Decode(&user)
			if err != nil {
				return nil, err
			}
			userDetails[user.Id] = user
		}
	}

	return userDetails, nil
}
