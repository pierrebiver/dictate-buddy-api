package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
	"time"
)

func TestTranscriptSegmentMongoRepository_Create(t *testing.T) {
	transcriptSegmentRepository := TranscriptSegmentMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptSegmentMongoRepository_Create",
	}
	transcriptionSegment := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is a test transcript segment",
		TranscriptID: primitive.NewObjectID(),
	}
	err := transcriptSegmentRepository.Create(transcriptionSegment)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}
	count := transcriptSegmentRepository.Count(transcriptionSegment.TranscriptID.Hex())
	assert.Equal(t, int64(1), count)
}

func TestTranscriptSegmentMongoRepository_Get(t *testing.T) {
	transcriptSegmentRepository := TranscriptSegmentMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptSegmentMongoRepository_Get",
	}
	transcriptionSegment := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is a test transcript segment",
		TranscriptID: primitive.NewObjectID(),
	}
	err := transcriptSegmentRepository.Create(transcriptionSegment)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}
	segment, err := transcriptSegmentRepository.Get(transcriptionSegment.FileName)
	if err != nil {
		t.Errorf("Error getting transcript segment: %v", err)
	}
	assert.Equal(t, transcriptionSegment.ID, segment.ID)
}

func TestTranscriptSegmentMongoRepository_Exist(t *testing.T) {
	transcriptSegmentRepository := TranscriptSegmentMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptSegmentMongoRepository_Exist",
	}

	transcriptId := primitive.NewObjectID()
	transcriptionSegment := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is a test transcript segment",
		TranscriptID: transcriptId,
	}
	err := transcriptSegmentRepository.Create(transcriptionSegment)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}

	exist := transcriptSegmentRepository.Exist("test.txt", transcriptId.Hex())
	assert.True(t, exist)
}

func TestTranscriptSegmentMongoRepository_GetMany(t *testing.T) {
	transcriptSegmentRepository := TranscriptSegmentMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptSegmentMongoRepository_GetMany",
	}

	transcriptId := primitive.NewObjectID()
	transcriptionSegment := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is a test transcript segment",
		TranscriptID: transcriptId,
	}
	err := transcriptSegmentRepository.Create(transcriptionSegment)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}

	transcriptionSegment2 := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test2.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is another test transcript segment",
		TranscriptID: transcriptId,
	}
	err = transcriptSegmentRepository.Create(transcriptionSegment2)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}

	skip := 0
	take := 10
	segments, err := transcriptSegmentRepository.GetMany(skip, take, transcriptionSegment.TranscriptID.Hex())
	if err != nil {
		t.Errorf("Error getting transcript segments: %v", err)
	}
	assert.Equal(t, 2, len(segments.TranscriptSegments))
	assert.Equal(t, 2, segments.Total)
}

func TestTranscriptSegmentMongoRepository_DeleteAll(t *testing.T) {
	transcriptSegmentRepository := TranscriptSegmentMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptSegmentMongoRepository_DeleteAll",
	}

	userIdWillBeDeleted := "userIdWillBeDeleted"
	transcriptId := primitive.NewObjectID()
	transcriptionSegmentWillBeDeleted := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is a test transcript segment",
		TranscriptID: transcriptId,
		UserID:       userIdWillBeDeleted,
	}
	err := transcriptSegmentRepository.Create(transcriptionSegmentWillBeDeleted)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}

	transcriptionSegmentNotDeleted := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test2.txt",
		ID:           primitive.NewObjectID(),
		Text:         "This is another test transcript segment",
		TranscriptID: transcriptId,
		UserID:       "userId1",
	}
	err = transcriptSegmentRepository.Create(transcriptionSegmentNotDeleted)
	if err != nil {
		t.Errorf("Error creating transcript segment: %v", err)
	}

	err = transcriptSegmentRepository.DeleteAll(userIdWillBeDeleted)
	assert.NoError(t, err)

	count := transcriptSegmentRepository.Count(transcriptId.Hex())
	assert.Equal(t, int64(1), count)
}
