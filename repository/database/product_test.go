package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestProductMongoRepository_GetByEntitlement(t *testing.T) {
	productMongoRepository := ProductMongoRepository{
		Database:       db,
		CollectionName: "TestProductMongoRepository_GetByEntitlement",
	}
	plan := model.SubscriptionPlanPro
	s := model.ProductDetails{
		ID:            primitive.NewObjectID(),
		Plan:          &plan,
		Credit:        150,
		EntitlementID: "test.entitlement.id",
		PackageID:     "test.package.id",
	}
	_, err := productMongoRepository.Database.Collection(productMongoRepository.CollectionName).InsertOne(nil, &s)
	assert.NoError(t, err)

	actualProduct, err := productMongoRepository.GetByEntitlement(s.EntitlementID)
	assert.NoError(t, err)

	assert.Equal(t, s, *actualProduct)
}

func TestProductMongoRepository_GetByPackage(t *testing.T) {
	productMongoRepository := ProductMongoRepository{
		Database:       db,
		CollectionName: "TestProductMongoRepository_GetByPackage",
	}
	plan := model.SubscriptionPlanPro
	s := model.ProductDetails{
		ID:            primitive.NewObjectID(),
		Plan:          &plan,
		Credit:        150,
		PackageID:     "test.package.id",
		EntitlementID: "test.entitlement.id",
	}
	_, err := productMongoRepository.Database.Collection(productMongoRepository.CollectionName).InsertOne(nil, &s)
	assert.NoError(t, err)

	actualProduct, err := productMongoRepository.GetByPackage(s.PackageID)
	assert.NoError(t, err)

	assert.Equal(t, s, *actualProduct)
}
