package database

import (
	"context"
	"dictate-buddy-api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type NoteConnectorMongoRepository[T any] struct {
	Database       *mongo.Database
	CollectionName string
}

func NewNoteConnectorRepository[T any]() NoteConnectorMongoRepository[T] {
	return NoteConnectorMongoRepository[T]{
		Database:       GetDatabase(),
		CollectionName: "NoteConnector",
	}
}

func (n NoteConnectorMongoRepository[T]) GetMany(userId string) ([]model.NoteConnector[T], error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": userId}
	cur, err := n.Database.Collection(n.CollectionName).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var notionConnectors []model.NoteConnector[T]
	err = cur.All(ctx, &notionConnectors)
	if err != nil {
		return nil, err
	}

	return notionConnectors, nil
}

func (n NoteConnectorMongoRepository[T]) Delete(id, userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := n.Database.Collection(n.CollectionName).DeleteOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": userId})
	return err
}

func (n NoteConnectorMongoRepository[T]) DeleteAll(userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := n.Database.Collection(n.CollectionName).DeleteMany(ctx, bson.M{"userId": userId})
	return err
}

func (n NoteConnectorMongoRepository[T]) Get(userId, connectorId string) (*model.NoteConnector[T], error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"userId": userId, "_id": IDToObjectID(connectorId)}

	var notionConnector model.NoteConnector[T]
	err := n.Database.Collection(n.CollectionName).FindOne(ctx, filter).Decode(&notionConnector)
	if err != nil {
		return nil, err
	}

	return &notionConnector, nil
}

func (n NoteConnectorMongoRepository[T]) Create(response model.NoteConnector[T]) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := n.Database.Collection(n.CollectionName).InsertOne(ctx, response)
	return err
}

func (n NoteConnectorMongoRepository[T]) UpdateDefaultDb(id, userId, newDefaultDb string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	filter := bson.M{"userId": userId, "_id": IDToObjectID(id)}
	update := bson.M{
		"$set": bson.M{"defaultDatabase": newDefaultDb},
	}
	_, err := n.Database.Collection(n.CollectionName).UpdateOne(ctx, filter, update)
	return err
}

func (n NoteConnectorMongoRepository[T]) UpdateName(id, userId, name string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	filter := bson.M{"userId": userId, "_id": IDToObjectID(id)}
	update := bson.M{
		"$set": bson.M{"name": name},
	}
	_, err := n.Database.Collection(n.CollectionName).UpdateOne(ctx, filter, update)
	return err
}
