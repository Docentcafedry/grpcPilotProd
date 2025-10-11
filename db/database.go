package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"

)

func ConnectToMongoDB(uri string) *mongo.Client {
	clientOption := options.Client().ApplyURI(uri)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 10)

	defer cancel()

	client, err := mongo.Connect(ctx, clientOption)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB %v", err)
	}

	err = client.Ping(ctx, nil)

	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}

	log.Printf("Connected to MongoDB!")
	return client
}