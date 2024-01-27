package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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

func (n NotionConnectorMongoRepository) GetMany(userId string) ([]model.NotionConnector, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": userId}
	cur, err := n.Database.Collection(n.CollectionName).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var notionConnectors []model.NotionConnector
	err = cur.All(ctx, &notionConnectors)
	if err != nil {
		return nil, err
	}

	return notionConnectors, nil
}

func (n NotionConnectorMongoRepository) Delete(id, userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := n.Database.Collection(n.CollectionName).DeleteOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": userId})
	return err
}

func (n NotionConnectorMongoRepository) Get(userId, connectorId string) (*model.NotionConnector, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": userId, "_id": IDToObjectID(connectorId)}

	var notionConnector model.NotionConnector
	err := n.Database.Collection(n.CollectionName).FindOne(ctx, filter).Decode(&notionConnector)
	if err != nil {
		return nil, err
	}

	return &notionConnector, nil
}

func (n NotionConnectorMongoRepository) Create(response model.NotionConnector) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := n.Database.Collection(n.CollectionName).InsertOne(ctx, response)
	return err
}

func (n NotionConnectorMongoRepository) UpdateDefaultDb(id, userId, newDefaultDb string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	filter := bson.M{"userId": userId, "_id": IDToObjectID(id)}
	update := bson.M{
		"$set": bson.M{"defaultDatabase": newDefaultDb},
	}
	_, err := n.Database.Collection(n.CollectionName).UpdateOne(ctx, filter, update)
	return err
}
