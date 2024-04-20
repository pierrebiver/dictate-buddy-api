package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"dictate-buddy-api/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type UserMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewUserRepository() repository.UserRepository {
	return UserMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "User",
	}
}

func (u UserMongoRepository) Get(id string) (*model.User, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := u.Database

	var user model.User
	err := db.Collection(u.CollectionName).FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u UserMongoRepository) Create(email, firstName, lastName, id string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := u.Database

	subscriptionSettings := model.UserSubscriptionSettings{
		SubscribedAt:       nil,
		RenewalDate:        nil,
		FreeCredit:         utils.DefaultFreeCreditInSeconds,
		SubscriptionCredit: 0,
		ExtraCredit:        0,
		Plan:               nil,
		Status:             model.SubscriptionStatusNotSubscribed,
	}

	user := model.User{
		CreatedAt:            time.Now(),
		Email:                email,
		FirstName:            firstName,
		ID:                   id,
		LastName:             lastName,
		SubscriptionSettings: &subscriptionSettings,
	}
	_, err := db.Collection(u.CollectionName).InsertOne(ctx, user)
	return err
}

func (u UserMongoRepository) Delete(id string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := u.Database.Collection(u.CollectionName).DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (u UserMongoRepository) UpdateSubscription(id string, subscription model.UserSubscriptionSettingsInput) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	updateFields := bson.M{}
	if subscription.SubscribedAt != nil {
		updateFields["subscriptionSettings.subscribedAt"] = subscription.SubscribedAt
	}
	if subscription.RenewalDate != nil {
		updateFields["subscriptionSettings.renewalDate"] = subscription.RenewalDate
	}
	if subscription.FreeCredit != nil {
		updateFields["subscriptionSettings.freeCredit"] = subscription.FreeCredit
	}
	if subscription.SubscriptionCredit != nil {
		updateFields["subscriptionSettings.subscriptionCredit"] = subscription.SubscriptionCredit
	}
	if subscription.ExtraCredit != nil {
		updateFields["subscriptionSettings.extraCredit"] = subscription.ExtraCredit
	}
	if subscription.Plan != nil {
		updateFields["subscriptionSettings.plan"] = subscription.Plan
	}
	if subscription.Store != nil {
		updateFields["subscriptionSettings.store"] = subscription.Store
	}

	if subscription.Status != nil {
		updateFields["subscriptionSettings.status"] = subscription.Status
	}

	update := bson.M{"$set": updateFields}

	filter := bson.M{"_id": id}
	_, err := u.Database.Collection(u.CollectionName).UpdateOne(ctx, filter, update)
	return err
}
