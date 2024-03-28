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

func (s ProductMongoRepository) GetByEntitlement(entitlementId string) (*model.ProductDetails, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := s.Database

	var productDetails model.ProductDetails
	err := db.Collection(s.CollectionName).FindOne(ctx, bson.M{"entitlementId": entitlementId}).Decode(&productDetails)
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	return &productDetails, nil
}

func (s ProductMongoRepository) GetByPackage(packageId string) (*model.ProductDetails, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := s.Database

	var productDetails model.ProductDetails
	err := db.Collection(s.CollectionName).FindOne(ctx, bson.M{"packageId": packageId}).Decode(&productDetails)
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	return &productDetails, nil
}

func (s ProductMongoRepository) GetAll() ([]*model.ProductDetails, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := s.Database

	cur, err := db.Collection(s.CollectionName).Find(ctx, bson.D{})
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	defer cur.Close(context.Background())
	var results []*model.ProductDetails
	for cur.Next(context.Background()) {
		var elem model.ProductDetails
		err := cur.Decode(&elem)
		if err != nil {
			return nil, errortracking.Tracker.CaptureError(err, nil)
		}
		results = append(results, &elem)
	}

	if err := cur.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
