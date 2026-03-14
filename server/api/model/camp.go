package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Camp struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title      string             `bson:"title" json:"title"`
	CreatorID  primitive.ObjectID `bson:"creator_id" json:"creator_id"`
	InviteCode string             `bson:"invite_code" json:"invite_code"`
}

type Team struct {
	ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name  string             `bson:"name,omitempty" json:"name"`
	Camp  primitive.ObjectID `bson:"camp,omitempty" json:"camp_id"`
	Score int                `bson:"score,omitempty" json:"score"`
}
