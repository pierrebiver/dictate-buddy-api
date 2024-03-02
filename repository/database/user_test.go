package database

import (
	"dictate-buddy-api/model"
	"fmt"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"testing"
	"time"
)

func TestUserMongoRepository_Create(t *testing.T) {
	userRepository := UserMongoRepository{
		Database:       db,
		CollectionName: "TestUserMongoRepository_Create",
	}

	email := "testEmail.com"
	name := "Pierre"
	lastName := "lelouche"
	userId := "user_id"
	err := userRepository.Create(email, name, lastName, userId)
	assert.NoError(t, err)

	user, err := userRepository.Get(userId)

	assert.NoError(t, err)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, name, user.FirstName)
	assert.Equal(t, lastName, user.LastName)
}

func TestUserMongoRepository_Delete(t *testing.T) {
	userRepository := UserMongoRepository{
		Database:       db,
		CollectionName: "TestUserMongoRepository_Delete",
	}

	email := "testEmail.com"
	name := "Pierre"
	lastName := "lelouche"
	userId := "user_id"
	err := userRepository.Create(email, name, lastName, userId)
	assert.NoError(t, err)

	user, err := userRepository.Get(userId)
	assert.NoError(t, err)
	assert.Equal(t, userId, user.ID)

	err = userRepository.Delete(userId)
	assert.NoError(t, err)

	count, err := userRepository.Database.Collection(userRepository.CollectionName).CountDocuments(nil, bson.M{"_id": userId})
	assert.NoError(t, err)

	assert.Equal(t, int64(0), count)
}

func TestUserMongoRepository_UpdateSubscription(t *testing.T) {
	userRepository := UserMongoRepository{
		Database:       db,
		CollectionName: "TestUserMongoRepository_UpdateSubscription",
	}

	email := "testEmail.com"
	name := "Pierre"
	lastName := "lelouche"
	userId := "user_id"
	err := userRepository.Create(email, name, lastName, userId)
	assert.NoError(t, err)

	user, err := userRepository.Get(userId)
	assert.NoError(t, err)
	assert.Equal(t, model.SubscriptionStatusNotSubscribed, user.SubscriptionSettings.Status)

	now := time.Now().UTC()
	subscriptionCredit := 150
	extraCredit := 300
	subscriptionPlan := model.SubscriptionPlanPro
	store := model.StoreAppStore
	activeSubscription := model.UserSubscriptionSettingsInput{
		SubscribedAt:       &now,
		RenewalDate:        &now,
		SubscriptionCredit: &subscriptionCredit,
		ExtraCredit:        &extraCredit,
		Plan:               &subscriptionPlan,
		Store:              &store,
		Status:             model.SubscriptionStatusActive,
	}
	err = userRepository.UpdateSubscription(user.ID, activeSubscription)
	assert.NoError(t, err)

	user, err = userRepository.Get(userId)
	assert.NoError(t, err)
	assert.Equal(t, now.Unix(), user.SubscriptionSettings.SubscribedAt.Unix())
	assert.Equal(t, now.Unix(), user.SubscriptionSettings.RenewalDate.Unix())
	assert.Equal(t, subscriptionCredit, user.SubscriptionSettings.SubscriptionCredit)
	assert.Equal(t, extraCredit, user.SubscriptionSettings.ExtraCredit)
	assert.Equal(t, subscriptionPlan, *user.SubscriptionSettings.Plan)
	assert.Equal(t, store, *user.SubscriptionSettings.Store)
	assert.Equal(t, model.SubscriptionStatusActive, user.SubscriptionSettings.Status)

	cancelSubscription := model.UserSubscriptionSettingsInput{
		Status: model.SubscriptionStatusCanceled,
	}
	err = userRepository.UpdateSubscription(user.ID, cancelSubscription)
	assert.NoError(t, err)

	user, err = userRepository.Get(userId)
	assert.NoError(t, err)
	fmt.Println(user.SubscriptionSettings)
	assert.Equal(t, now.Unix(), user.SubscriptionSettings.SubscribedAt.Unix())
	assert.Equal(t, now.Unix(), user.SubscriptionSettings.RenewalDate.Unix())
	assert.Equal(t, subscriptionCredit, user.SubscriptionSettings.SubscriptionCredit)
	assert.Equal(t, extraCredit, user.SubscriptionSettings.ExtraCredit)
	assert.Equal(t, subscriptionPlan, *user.SubscriptionSettings.Plan)
	assert.Equal(t, store, *user.SubscriptionSettings.Store)
	assert.Equal(t, model.SubscriptionStatusCanceled, user.SubscriptionSettings.Status)
}
