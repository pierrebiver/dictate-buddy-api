package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

func NewTransactionRepository() repository.TransactionRepository {
	return TransactionMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "Transaction",
	}
}

type TransactionMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func (t TransactionMongoRepository) Create(userId string, transactionInput model.TransactionInput) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := t.Database

	transaction := model.Transaction{
		ID:                    primitive.NewObjectID(),
		UserID:                userId,
		PurchaseDate:          transactionInput.PurchaseDate,
		ProductIdentifier:     transactionInput.ProductIdentifier,
		TransactionIdentifier: transactionInput.TransactionIdentifier,
	}
	_, err := db.Collection(t.CollectionName).InsertOne(ctx, transaction)
	return err
}

func (t TransactionMongoRepository) Validate(transactionId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"transactionIdentifier": transactionId}, bson.M{"$set": bson.M{"validated": true}})
	return err
}
