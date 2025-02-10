package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserEntity struct {
	Id        primitive.ObjectID `json:"id" bson:"_id"`
	UserName  string             `json:"userName" bson:"userName"`
	Image     string             `json:"image" bson:"image"`
	Password  string             `json:"password" bson:"password"`
	IsDeleted bool               `json:"isDeleted" bson:"isDeleted"`
	Email     string             `json:"email" bson:"email"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
}
