package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestTransactionMongoRepository_Create(t *testing.T) {
	transactionMongoRepository := TransactionMongoRepository{
		Database:       db,
		CollectionName: "TestTransactionMongoRepository_Create",
	}

	// Prepare test data
	userId := "testUser"
	transactionInput := model.TransactionInput{
		PurchaseDate:          "2024/10/01",
		ProductIdentifier:     "product123",
		TransactionIdentifier: "txn123",
	}

	err := transactionMongoRepository.Create(userId, transactionInput)
	assert.NoError(t, err)

	var result model.Transaction
	err = db.Collection(transactionMongoRepository.CollectionName).FindOne(nil, bson.M{"userId": userId}).Decode(&result)

	assert.NoError(t, err)
	assert.Equal(t, userId, result.UserID)
	assert.Equal(t, transactionInput.ProductIdentifier, result.ProductIdentifier)
	assert.Equal(t, transactionInput.TransactionIdentifier, result.TransactionIdentifier)
}

func TestTransactionMongoRepository_Validate(t *testing.T) {
	transactionMongoRepository := TransactionMongoRepository{
		Database:       db,
		CollectionName: "TestTransactionMongoRepository_Validate",
	}

	transactionIdentifier := "txn123"
	testTransaction := model.Transaction{
		ID:                    primitive.NewObjectID(),
		UserID:                "testUser",
		PurchaseDate:          "",
		ProductIdentifier:     "product123",
		TransactionIdentifier: transactionIdentifier,
	}
	_, err := db.Collection(transactionMongoRepository.CollectionName).InsertOne(nil, testTransaction)
	assert.NoError(t, err)

	err = transactionMongoRepository.Validate(transactionIdentifier)
	assert.NoError(t, err)

	var result model.Transaction
	err = db.Collection(transactionMongoRepository.CollectionName).FindOne(nil, bson.M{"_id": testTransaction.ID}).Decode(&result)
	assert.NoError(t, err)
	assert.NotNil(t, result.Validated)
	assert.True(t, *result.Validated)
}
