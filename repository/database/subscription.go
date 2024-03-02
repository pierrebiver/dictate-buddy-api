package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"dictate-buddy-api/utils/errortracking"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type SubscriptionMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewSubscriptionRepository() repository.SubscriptionRepository {
	return SubscriptionMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "Subscription",
	}
}

func (s SubscriptionMongoRepository) Get(productId string) (*model.SubscriptionDetails, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := s.Database

	var subscription model.SubscriptionDetails
	err := db.Collection(s.CollectionName).FindOne(ctx, bson.M{"productId": productId}).Decode(&subscription)
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	return &subscription, nil
}
