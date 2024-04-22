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

func (t TransactionMongoRepository) Upsert(userId string, transactionInput model.TransactionInput, validated bool) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := t.Database

	transaction := model.Transaction{
		UserID:                userId,
		PurchaseDate:          transactionInput.PurchaseDate,
		ProductIdentifier:     transactionInput.ProductIdentifier,
		TransactionIdentifier: transactionInput.TransactionIdentifier,
	}

	// we do it this way to prevent malicious people passing this flag from the input in graphql
	if validated {
		transaction.Validated = &validated
	}

	upsertOptions := options.Update().SetUpsert(true)
	filter := bson.M{"transactionIdentifier": transactionInput.TransactionIdentifier}
	update := bson.M{"$set": transaction}
	_, err := db.Collection(t.CollectionName).UpdateOne(ctx, filter, update, upsertOptions)
	return err
}

func (t TransactionMongoRepository) Validate(transactionId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"transactionIdentifier": transactionId}, bson.M{"$set": bson.M{"validated": true}})
	return err
}
