package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Attendant struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	Name           string             `bson:"name,omitempty"`
	TakingMedicine bool               `bson:"takingMedicine,omitempty"`
	Team           primitive.ObjectID `bson:"team,omitempty"`
}
