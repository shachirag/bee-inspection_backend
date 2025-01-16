package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserEntity struct {
	Id               string      `json:"id" bson:"_id"`
	FirstName        string      `json:"firstName" bson:"firstName"`
	LastName         string      `json:"lastName" bson:"lastName"`
	Email            string      `json:"email" bson:"email"`
	Image            string      `json:"image" bson:"image"`
	Number           string      `json:"number" bson:"number"`
	// Role             string      `json:"role" bson:"role"`
	IsDeleted        bool        `json:"isDeleted" bson:"isDeleted"`
	Password         string      `json:"password" bson:"password"`
	Position         *string     `json:"position,omitempty" bson:"position,omitempty"`
	PostionShortName *string     `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Store            *Store      `json:"store,omitempty" bson:"store,omitempty"`
	ZipCode          *string     `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId            *int64      `json:"tspId,omitempty" bson:"tspId,omitempty"`
	CreatedAt        time.Time   `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt" bson:"updatedAt"`
	Permissions      Permissions `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string    `json:"salesPermissions" bson:"salesPermissions"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}

type OldUserEntity struct {
	Id               string      `json:"id" bson:"_id"`
	FirstName        string      `json:"firstName" bson:"firstName"`
	LastName         string      `json:"lastName" bson:"lastName"`
	Email            string      `json:"email" bson:"email"`
	Image            string      `json:"image" bson:"image"`
	Number           string      `json:"number" bson:"number"`
	Role             string      `json:"role" bson:"role"`
	Password         string      `json:"password" bson:"password"`
	Position         *string     `json:"position,omitempty" bson:"position,omitempty"`
	PostionShortName *string     `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Store            *Store      `json:"store,omitempty" bson:"store,omitempty"`
	ZipCode          *string     `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	TspId            *string     `json:"tspId,omitempty" bson:"tspId,omitempty"`
	CreatedAt        time.Time   `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt" bson:"updatedAt"`
	Permissions      Permissions `json:"permissions,omitempty" bson:"permissions,omitempty"`
	SalesPermissions []string    `json:"salesPermissions" bson:"salesPermissions"`
}
