package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID      primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Sub     string               `bson:"sub" json:"-"` // Unique ID from Google/Apple
	Email   string               `bson:"email" json:"email"`
	MyCamps []primitive.ObjectID `bson:"my_camps" json:"my_camps"` // Camps they joined
}
