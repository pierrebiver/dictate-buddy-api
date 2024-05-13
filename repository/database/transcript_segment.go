package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type TranscriptSegmentMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewTranscriptSegmentRepository() repository.TranscriptSegmentRepository {
	return TranscriptSegmentMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "TranscriptionSegment",
	}
}

func (t TranscriptSegmentMongoRepository) DeleteAll(userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).DeleteMany(ctx, bson.M{"userId": userId})
	return err
}

func (t TranscriptSegmentMongoRepository) Exist(fileName, transcriptId string) bool {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := t.Database

	result, _ := db.Collection(t.CollectionName).CountDocuments(ctx, bson.M{"fileName": fileName, "transcriptId": IDToObjectID(transcriptId)})
	return result == 1
}

func (t TranscriptSegmentMongoRepository) Get(fileName string) (*model.TranscriptionSegment, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := t.Database

	var transcriptSegment model.TranscriptionSegment
	err := db.Collection(t.CollectionName).FindOne(ctx, bson.M{"fileName": fileName}).Decode(&transcriptSegment)
	if err != nil {
		return nil, err
	}

	return &transcriptSegment, nil
}

func (t TranscriptSegmentMongoRepository) Create(input model.TranscriptionSegment) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).InsertOne(ctx, input)
	return err
}

func (t TranscriptSegmentMongoRepository) GetMany(skip, take int, transcriptId string) (*model.TranscriptSegmentTotalCount, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filters := bson.M{"transcriptId": IDToObjectID(transcriptId)}
	var transcriptSegmentWithTotal model.TranscriptSegmentTotalCount
	pipeline := pipelineTranscriptSegment(filters, skip, take)
	cursor, err := t.Database.Collection(t.CollectionName).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)
	if cursor.Next(ctx) {
		err = cursor.Decode(&transcriptSegmentWithTotal)
		if err != nil {
			return nil, err
		}
	}

	return &transcriptSegmentWithTotal, nil
}

func pipelineTranscriptSegment(filter interface{}, skip, take int) interface{} {
	return bson.A{
		bson.M{"$sort": bson.M{"createdAt": -1}},
		bson.M{"$match": filter},
		bson.M{"$facet": bson.M{
			"transcriptSegments": bson.A{bson.M{"$skip": skip}, bson.M{"$limit": take}},
			"total":              bson.A{bson.M{"$count": "count"}},
		}},
		bson.M{"$unwind": "$total"},
		bson.M{"$replaceRoot": bson.M{
			"newRoot": bson.M{
				"transcriptSegments": "$transcriptSegments",
				"total":              bson.M{"$ifNull": bson.A{"$total.count", 0}},
			},
		}},
	}
}

func (t TranscriptSegmentMongoRepository) Count(transcriptId string) int64 {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	count, _ := t.Database.Collection(t.CollectionName).CountDocuments(ctx, bson.M{"transcriptId": IDToObjectID(transcriptId)})
	return count
}
