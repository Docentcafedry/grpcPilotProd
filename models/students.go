package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Student struct {
	Id            primitive.ObjectID    `json:"id,omitempty" bson:"_id,omitempty"`
	Name          string `json:"name,omitempty" bson:"name,omitempty"`
	LastName      string `json:"last_name,omitempty" bson:"last_name,omitempty"`
}

type CreateStudent struct {
	Name          string `json:"name,omitempty" bson:"name,omitempty"`
	LastName      string `json:"last_name,omitempty" bson:"last_name,omitempty"`
}

type StudentEmbedded struct {
	StundentId            string    `json:"id,omitempty" bson:"_id,omitempty"`
	Name          string `json:"name,omitempty" bson:"name,omitempty"`
	LastName      string `json:"last_name,omitempty" bson:"last_name,omitempty"`
}
