package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Admin struct {
    ID       primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Username string             `bson:"username" json:"username"`
    Password string             `bson:"password" json:"-"`
}

type LoginInput struct {
    Username string `json:"username"`
    Password string `json:"password"`
}