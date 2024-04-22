package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"testing"
)

func TestTransactionMongoRepository_Upsert(t *testing.T) {
	transactionMongoRepository := TransactionMongoRepository{
		Database:       db,
		CollectionName: "TestTransactionMongoRepository_Upsert",
	}

	userId := "testUser"
	transactionInput := model.TransactionInput{
		PurchaseDate:          "2024/10/01",
		ProductIdentifier:     "product123",
		TransactionIdentifier: "txn123",
	}

	err := transactionMongoRepository.Upsert(userId, transactionInput, true)
	assert.NoError(t, err)

	var result model.Transaction
	err = db.Collection(transactionMongoRepository.CollectionName).FindOne(nil, bson.M{"userId": userId}).Decode(&result)

	assert.NoError(t, err)
	assert.Equal(t, userId, result.UserID)
	assert.Equal(t, transactionInput.ProductIdentifier, result.ProductIdentifier)
	assert.Equal(t, transactionInput.TransactionIdentifier, result.TransactionIdentifier)
	assert.Equal(t, true, *result.Validated)

	// Simulate upsert
	upsertTransactionInput := model.TransactionInput{
		TransactionIdentifier: "txn123",
	}

	err = transactionMongoRepository.Upsert(userId, upsertTransactionInput, false)
	assert.NoError(t, err)

	var resultUpsert model.Transaction
	err = db.Collection(transactionMongoRepository.CollectionName).FindOne(nil, bson.M{"userId": userId}).Decode(&resultUpsert)

	assert.NoError(t, err)
	assert.Equal(t, userId, resultUpsert.UserID)
	assert.Equal(t, transactionInput.PurchaseDate, resultUpsert.PurchaseDate)
	assert.Equal(t, transactionInput.ProductIdentifier, resultUpsert.ProductIdentifier)
	assert.Equal(t, transactionInput.TransactionIdentifier, resultUpsert.TransactionIdentifier)
	assert.Equal(t, true, *resultUpsert.Validated)

	documentNumber, err := db.Collection(transactionMongoRepository.CollectionName).CountDocuments(nil, bson.M{"userId": userId})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), documentNumber)
}
