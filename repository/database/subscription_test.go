package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestSubscriptionMongoRepository_Get(t *testing.T) {
	subscriptionRepository := SubscriptionMongoRepository{
		Database:       db,
		CollectionName: "TestSubscriptionMongoRepository_Get",
	}
	s := model.SubscriptionDetails{
		ID:        primitive.NewObjectID(),
		Plan:      model.SubscriptionPlanPro,
		Credit:    150,
		ProductID: "test.product.id",
	}
	_, err := subscriptionRepository.Database.Collection(subscriptionRepository.CollectionName).InsertOne(nil, &s)
	assert.NoError(t, err)

	actualSubscription, err := subscriptionRepository.Get(s.ProductID)
	assert.NoError(t, err)

	assert.Equal(t, s, *actualSubscription)
}
