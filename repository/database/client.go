package database

import (
	"context"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os"
	"sync"
	"time"
)

var client *mongo.Client

func GetDatabase() *mongo.Database {
	tmpClient := GetClient()

	return tmpClient.Database(os.Getenv("DATABASE_NAME"))
}

func GetClient() *mongo.Client {
	var mutex sync.Mutex
	mutex.Lock()
	defer mutex.Unlock()

	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	if client == nil {
		newInstance, err := mongo.Connect(ctx, options.Client().ApplyURI(os.Getenv("DATABASE_URL")))
		if err != nil {
			errortracking.Tracker.CaptureError(fmt.Errorf("error connect mongo client: %+v", err), nil)
			return nil
		}
		client = newInstance
	}

	return client
}

func Close() {
	var ctx, _ = context.WithTimeout(context.Background(), 5*time.Second)

	err := client.Disconnect(ctx)
	if err != nil {
		errortracking.Tracker.CaptureError(fmt.Errorf("Error closing client: %+v", err), nil)
	}
}

func IDToObjectID(id string) primitive.ObjectID {
	objectID, _ := primitive.ObjectIDFromHex(id)
	return objectID
}
