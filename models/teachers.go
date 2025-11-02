package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"

)

type Teacher struct {
	Id            primitive.ObjectID    `json:"id,omitempty" bson:"_id,omitempty"`
	Name          string `json:"name,omitempty" bson:"name,omitempty"`
	LastName      string `json:"last_name,omitempty" bson:"last_name,omitempty"`
	Students []Student `json:"students,omitempty" bson:"students,omitempty"`
}