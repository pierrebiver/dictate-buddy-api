package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"dictate-buddy-api/utils/errortracking"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type TranscriptMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewTranscriptRepository() repository.TranscriptRepository {
	return TranscriptMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "Transcript",
	}
}

func (t TranscriptMongoRepository) UpdateSummary(summary, userId, id string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": userId}, bson.M{"$set": bson.M{"summary": summary}})
	return err
}

func (t TranscriptMongoRepository) DeleteAll(userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).DeleteMany(ctx, bson.M{"userId": userId})
	return err
}

func (t TranscriptMongoRepository) UpdateFileStatusTranscribed(id, fileName string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filter := bson.M{"_id": IDToObjectID(id)}
	update := bson.M{
		"$set": bson.M{
			"files.$[elem].transcribed": true,
		},
	}
	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"elem.url": fileName},
		},
	}
	updateOptions := options.Update().SetArrayFilters(arrayFilters)

	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, filter, update, updateOptions)
	return err
}

func (t TranscriptMongoRepository) UpdateNoteExporter(id string, exporter model.TranscriptExporter) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	pushNewExporter := bson.D{
		{Key: "$push", Value: bson.D{
			{Key: "exporter", Value: exporter},
		}},
	}
	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"_id": IDToObjectID(id)}, pushNewExporter)
	return err
}

func (t TranscriptMongoRepository) AddFileUrl(id, url string, durationInSeconds int) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	pushNewUrl := bson.E{Key: "$push", Value: bson.D{
		{"files", model.AudioFile{
			Transcribed: false,
			URL:         url,
		}},
	}}
	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"_id": IDToObjectID(id)}, bson.D{
		pushNewUrl,
		bson.E{Key: "$set", Value: bson.M{"durationInSeconds": durationInSeconds}},
	})
	return err
}

func (t TranscriptMongoRepository) UpdateStatus(status model.TranscriptStatus, userId string, id primitive.ObjectID) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"_id": id, "userId": userId}, bson.M{"$set": bson.M{"status": status}})
	return err
}

func (t TranscriptMongoRepository) Create(userId string) (*model.Transcript, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := t.Database

	defaultTitle := "No Title"
	transcript := model.Transcript{
		ID:        primitive.NewObjectID(),
		CreatedAt: time.Now(),
		Status:    model.TranscriptStatusCreated,
		UserID:    userId,
		Title:     &defaultTitle,
	}
	_, err := db.Collection(t.CollectionName).InsertOne(ctx, transcript)
	return &transcript, err
}

func (t TranscriptMongoRepository) Get(id, userId string) (*model.Transcript, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := t.Database

	var transcript model.Transcript
	err := db.Collection(t.CollectionName).FindOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": userId}).Decode(&transcript)
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	return &transcript, nil
}

func (t TranscriptMongoRepository) Delete(id, userId string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).DeleteOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": userId})
	return err
}

func (t TranscriptMongoRepository) GetMany(skip, take int, userId, filter *string) (*model.TranscriptTotalCount, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	filters := bson.M{"userId": *userId, "status": bson.M{"$not": bson.M{"$eq": model.TranscriptStatusCreated}}}
	if filter != nil && *filter != "" {
		filters["title"] = bson.M{
			"$regex":   filter,
			"$options": "i",
		}
	}
	var transcriptWithTotal model.TranscriptTotalCount
	pipeline := pipeline(filters, skip, take)
	cursor, err := t.Database.Collection(t.CollectionName).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	defer cursor.Close(ctx)
	if cursor.Next(ctx) {
		err = cursor.Decode(&transcriptWithTotal)
		if err != nil {
			return nil, errortracking.Tracker.CaptureError(err, nil)
		}
	}

	return &transcriptWithTotal, nil
}

func pipeline(filter interface{}, skip, take int) interface{} {
	return bson.A{
		bson.M{"$sort": bson.M{"createdAt": -1}},
		bson.M{"$match": filter},
		bson.M{"$facet": bson.M{
			"transcripts": bson.A{bson.M{"$skip": skip}, bson.M{"$limit": take}},
			"total":       bson.A{bson.M{"$count": "count"}},
		}},
		bson.M{"$unwind": "$total"}, // Unwind the totalCount array
		bson.M{"$replaceRoot": bson.M{ // Replace the root to promote totalCount to top level
			"newRoot": bson.M{
				"transcripts": "$transcripts",
				"total":       bson.M{"$ifNull": bson.A{"$total.count", 0}}, // Handle null case
			},
		}},
	}
}

func (t TranscriptMongoRepository) UpdateTitle(title, userId, id string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := t.Database.Collection(t.CollectionName).UpdateOne(ctx, bson.M{"_id": IDToObjectID(id), "userId": userId}, bson.M{"$set": bson.M{"title": title}})
	return err
}
