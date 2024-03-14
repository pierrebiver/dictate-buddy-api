package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestProductMongoRepository_Get(t *testing.T) {
	productMongoRepository := ProductMongoRepository{
		Database:       db,
		CollectionName: "TestProductMongoRepository_Get",
	}
	plan := model.SubscriptionPlanPro
	s := model.ProductDetails{
		ID:            primitive.NewObjectID(),
		Plan:          &plan,
		Credit:        150,
		EntitlementID: "test.entitlement.id",
	}
	_, err := productMongoRepository.Database.Collection(productMongoRepository.CollectionName).InsertOne(nil, &s)
	assert.NoError(t, err)

	actualProduct, err := productMongoRepository.Get(s.EntitlementID)
	assert.NoError(t, err)

	assert.Equal(t, s, *actualProduct)
}
