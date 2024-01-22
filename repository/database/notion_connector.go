package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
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

func (n NotionConnectorMongoRepository) Delete(id, userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := n.Database.Collection(n.CollectionName).DeleteOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": IDToObjectID(userId)})
	return err
}

func (n NotionConnectorMongoRepository) Get(userId string) (*model.NotionConnector, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": IDToObjectID(userId)}

	var notionConnector model.NotionConnector
	err := n.Database.Collection(n.CollectionName).FindOne(ctx, filter).Decode(&notionConnector)
	if err != nil {
		return nil, err
	}

	return &notionConnector, nil
}

func (n NotionConnectorMongoRepository) Upsert(response model.NotionConnector) error {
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

func (n NotionConnectorMongoRepository) UpdateDefaultDb(userId, newDefaultDb string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": IDToObjectID(userId)}
	update := bson.M{
		"$set": bson.M{"defaultDatabase": newDefaultDb},
	}
	_, err := n.Database.Collection(n.CollectionName).UpdateOne(ctx, filter, update)
	return err
}
