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
	entitlementID := "test.entitlement.id"
	packageID := "test.package.id"
	s := model.ProductDetails{
		ID:            primitive.NewObjectID(),
		Plan:          &plan,
		Credit:        150,
		EntitlementID: &entitlementID,
		PackageID:     &packageID,
	}
	_, err := productMongoRepository.Database.Collection(productMongoRepository.CollectionName).InsertOne(nil, &s)
	assert.NoError(t, err)

	actualProduct, err := productMongoRepository.GetByEntitlement(*s.EntitlementID)
	assert.NoError(t, err)

	assert.Equal(t, s, *actualProduct)
}

func TestProductMongoRepository_GetByPackage(t *testing.T) {
	productMongoRepository := ProductMongoRepository{
		Database:       db,
		CollectionName: "TestProductMongoRepository_GetByPackage",
	}
	plan := model.SubscriptionPlanPro
	packageID := "test.package.id"
	entitlementID := "test.entitlement.id"
	s := model.ProductDetails{
		ID:            primitive.NewObjectID(),
		Plan:          &plan,
		Credit:        150,
		PackageID:     &packageID,
		EntitlementID: &entitlementID,
	}
	_, err := productMongoRepository.Database.Collection(productMongoRepository.CollectionName).InsertOne(nil, &s)
	assert.NoError(t, err)

	actualProduct, err := productMongoRepository.GetByPackage(*s.PackageID)
	assert.NoError(t, err)

	assert.Equal(t, s, *actualProduct)
}
