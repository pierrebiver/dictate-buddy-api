package database

import (
	"context"
	"dictate-buddy-api/repository"
	"dictate-buddy-api/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type NotionConnectorMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewNotionConnectorRepository() repository.NotionConnector {
	return NotionConnectorMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "NotionConnector",
	}
}

func (n NotionConnectorMongoRepository) Upsert(response types.NotionTokenResponse) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": response.UserId}
	update := bson.M{
		"$set":   response,
		"$unset": bson.M{"defaultDatabase": ""},
	}
	mongoOptions := options.Update().SetUpsert(true)

	_, err := n.Database.Collection(n.CollectionName).UpdateOne(ctx, filter, update, mongoOptions)
	return err
}
