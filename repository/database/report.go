package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type ReportMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewReportRepository() repository.ReportRepository {
	return ReportMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "Report",
	}
}

func (r ReportMongoRepository) Create(userId, description string, reportType model.ReportType) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := r.Database

	report := model.Report{
		ID:          primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		ReportType:  reportType,
		Description: description,
		UserID:      userId,
	}

	_, err := db.Collection(r.CollectionName).InsertOne(ctx, report)
	return err
}
