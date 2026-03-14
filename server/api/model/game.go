package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GameType string

const (
	Match GameType = "match"
	Rank  GameType = "rank"
)

// TeamResult tracks how a specific team performed in a game
type TeamResult struct {
	TeamID primitive.ObjectID `bson:"team_id" json:"team_id"`
	Points int                `bson:"points" json:"points"`
	Rank   int                `bson:"rank,omitempty" json:"rank,omitempty"`
}

type Game struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Type     GameType           `bson:"type" json:"type"`
	Location string             `bson:"location,omitempty" json:"location"`

	// This slice holds the results for all teams involved in this game
	Results []TeamResult `bson:"results,omitempty" json:"results,omitempty"`
}
