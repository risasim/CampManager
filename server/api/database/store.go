package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Store struct {
	Client     *mongo.Client
	Users      *mongo.Collection
	Camps      *mongo.Collection
	Teams      *mongo.Collection
	Attendants *mongo.Collection
	Games      *mongo.Collection
}

func NewStore(uri string, dbName string) *Store {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}

	db := client.Database(dbName)

	return &Store{
		Client:     client,
		Users:      db.Collection("users"),
		Camps:      db.Collection("camps"),
		Teams:      db.Collection("teams"),
		Attendants: db.Collection("attendants"),
		Games:      db.Collection("games"),
	}
}
