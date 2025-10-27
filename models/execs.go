package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Exec struct {
	Id                        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name                      string             `json:"name,omitempty" bson:"name"`
	LastName                  string             `json:"last_name,omitempty" bson:"last_name"`
	Username                  string             `json:"username,omitempty" bson:"username"`
	Email                     string             `json:"email,omitempty" bson:"email"`
	Password                  string             `json:"password,omitempty" bson:"password"`
	PasswordChanged           string             `json:"password_changed,omitempty" bson:"password_changed,omitempty"`
	CreatedAt                 string             `json:"created_at,omitempty" bson:"created_at,omitempty"`
	ChangePasswordToken       string             `json:"change_password_token,omitempty" bson:"change_password_token,omitempty"`
	ChangePasswordTokenExpire string             `json:"change_password_token_expire,omitempty" bson:"change_password_token_expire,omitempty"`
	IsActive                  bool               `json:"is_active,omitempty" bson:"is_active,omitempty"`
}

type ExecView struct {
	Id            primitive.ObjectID     `json:"id,omitempty" bson:"_id,omitempty"`
	Name          string                 `json:"name,omitempty" bson:"name"`
	LastName      string                 `json:"last_name,omitempty" bson:"last_name"`
	Username      string                 `json:"username,omitempty" bson:"username"`
	Email         string                 `json:"email,omitempty" bson:"email"`
}

