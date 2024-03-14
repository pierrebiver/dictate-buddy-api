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

type ProductMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewProductRepository() repository.ProductRepository {
	return ProductMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "Product",
	}
}

func (s ProductMongoRepository) Get(productId string) (*model.ProductDetails, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := s.Database

	var productDetails model.ProductDetails
	err := db.Collection(s.CollectionName).FindOne(ctx, bson.M{"entitlementId": productId}).Decode(&productDetails)
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	return &productDetails, nil
}
