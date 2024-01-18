package database

import (
	"context"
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
			return nil
		}
		client = newInstance
	}

	return client
}

func Close(client *mongo.Client, cursor *mongo.Cursor) {
	var ctx, _ = context.WithTimeout(context.Background(), 5*time.Second)

	var err error
	if cursor != nil { //cursor is optional
		err = cursor.Close(ctx)
		if err != nil {
			//helper.LogError(err)
		}
	}
	err = client.Disconnect(ctx)
	if err != nil {
		//helper.LogError(err)
	}
}
