package database

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
	"time"
)

func TestTranscriptMongoRepository_Create(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_Create",
	}
	userId := "user123"
	transcript, err := transcriptRepository.Create(userId)
	if err != nil {
		t.Errorf("Error creating transcript: %v", err)
	}

	assert.NotNil(t, transcript)
	assert.Equal(t, userId, transcript.UserID)
}

func TestTranscriptMongoRepository_AddFileUrl(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_AddFileUrl",
	}

	transcript := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatus(""),
		Summary:           nil,
		Title:             nil,
		UserID:            "user123",
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript)
	if err != nil {
		t.Errorf("Error adding file URL: %v", err)
	}
	transcriptID := transcript.ID.Hex()
	err = transcriptRepository.AddFileUrl(transcriptID, "https://example.com/audio.mp3", 120)
	if err != nil {
		t.Errorf("Error adding file URL: %v", err)
	}
	transcript, err = transcriptRepository.Get(transcriptID, "user123")
	if err != nil {
		t.Errorf("Error getting transcript: %v", err)
	}
	assert.Equal(t, 1, len(transcript.Files))
	assert.Equal(t, "https://example.com/audio.mp3", transcript.Files[0].URL)
	assert.Equal(t, false, transcript.Files[0].Transcribed)
}

func TestTranscriptMongoRepository_Delete(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_Delete",
	}
	transcript, err := transcriptRepository.Create("user123")
	if err != nil {
		t.Errorf("Error creating transcript: %v", err)
	}

	err = transcriptRepository.Delete(transcript.ID.Hex(), "user123")
	if err != nil {
		t.Errorf("Error deleting transcript: %v", err)
	}

	deletedTranscript, _ := transcriptRepository.Get(transcript.ID.Hex(), "user123")

	assert.Nil(t, deletedTranscript)
}

func TestTranscriptMongoRepository_Get(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_Get",
	}

	transcript, err := transcriptRepository.Create("user123")
	if err != nil {
		t.Errorf("Error creating transcript: %v", err)
	}

	retrievedTranscript, err := transcriptRepository.Get(transcript.ID.Hex(), "user123")
	if err != nil {
		t.Errorf("Error getting transcript: %v", err)
	}

	// just because of some ms difference
	retrievedTranscript.CreatedAt = transcript.CreatedAt
	assert.NotNil(t, retrievedTranscript)
	assert.Equal(t, transcript, retrievedTranscript)
}

func TestTranscriptMongoRepository_GetMany(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_GetMany",
	}

	title := "Test title"
	userId := "user123"
	transcript1 := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusInProgress,
		Summary:           nil,
		Title:             &title,
		UserID:            userId,
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript1)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	transcript2 := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusDone,
		Summary:           nil,
		Title:             nil,
		UserID:            userId,
	}
	_, err = transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript2)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	filter := title
	transcriptsWithFilter, err := transcriptRepository.GetMany(0, 10, &userId, &filter)
	if err != nil {
		t.Errorf("Error getting transcripts: %v", err)
	}

	assert.NotNil(t, transcriptsWithFilter)
	assert.Equal(t, 1, transcriptsWithFilter.Total)
	assert.Equal(t, transcriptsWithFilter.Transcripts[0].ID, transcript1.ID)

	transcriptNoFilter, err := transcriptRepository.GetMany(0, 10, &userId, nil)
	if err != nil {
		t.Errorf("Error getting transcripts: %v", err)
	}

	assert.NotNil(t, transcriptNoFilter)
	assert.Equal(t, 2, transcriptNoFilter.Total)
}

func TestTranscriptMongoRepository_GetMany_Status(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_GetMany_Status",
	}

	userId := "user123"
	transcript1 := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusInProgress,
		Summary:           nil,
		UserID:            userId,
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript1)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	transcript2 := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusDone,
		Summary:           nil,
		Title:             nil,
		UserID:            userId,
	}
	_, err = transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript2)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	transcript3 := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusCreated,
		Summary:           nil,
		Title:             nil,
		UserID:            userId,
	}
	_, err = transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript3)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	transcriptNoFilter, err := transcriptRepository.GetMany(0, 10, &userId, nil)
	if err != nil {
		t.Errorf("Error getting transcripts: %v", err)
	}

	assert.NotNil(t, transcriptNoFilter)
	assert.Equal(t, 2, transcriptNoFilter.Total)
}

func TestTranscriptMongoRepository_UpdateFileStatusTranscribed(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_UpdateFileStatusTranscribed",
	}
	file := model.AudioFile{
		Transcribed: false,
		URL:         "test",
	}
	transcript := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{&file},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusCreated,
		Summary:           nil,
		Title:             nil,
		UserID:            "user123",
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	if err := transcriptRepository.UpdateFileStatusTranscribed(transcript.ID.Hex(), file.URL); err != nil {
		t.Errorf("Error updating status: %v", err)
	}

	retrievedTranscript, _ := transcriptRepository.Get(transcript.ID.Hex(), transcript.UserID)
	assert.True(t, retrievedTranscript.Files[0].Transcribed)
}

func TestTranscriptMongoRepository_UpdateNoteExporter(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_UpdateNoteExporter",
	}
	transcript := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusCreated,
		Summary:           nil,
		Title:             nil,
		UserID:            "user123",
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	exporter := model.TranscriptExporter{
		ConnectorType: model.NoteConnectorTypeNotion,
		DatabaseID:    "db123",
		NoteID:        "note123",
	}

	err = transcriptRepository.UpdateNoteExporter(transcript.ID.Hex(), exporter)
	assert.NoError(t, err)

	retrievedTranscript, _ := transcriptRepository.Get(transcript.ID.Hex(), transcript.UserID)
	assert.Equal(t, exporter, *retrievedTranscript.Exporter[0])
}

func TestTranscriptMongoRepository_UpdateStatus(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_UpdateStatus",
	}
	userId := "user123"
	transcript := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusCreated,
		Summary:           nil,
		Title:             nil,
		UserID:            userId,
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	status := model.TranscriptStatusDone
	transcriptId := transcript.ID

	if err := transcriptRepository.UpdateStatus(status, userId, transcriptId); err != nil {
		t.Errorf("Error updating transcript status: %v", err)
	}

	retrievedTranscript, _ := transcriptRepository.Get(transcriptId.Hex(), userId)
	assert.Equal(t, status, retrievedTranscript.Status)
}

func TestTranscriptMongoRepository_UpdateTitle(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_UpdateTitle",
	}

	transcript := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusCreated,
		Summary:           nil,
		Title:             nil,
		UserID:            "user123",
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	newTitle := "New Title"
	if err := transcriptRepository.UpdateTitle(newTitle, transcript.UserID, transcript.ID.Hex()); err != nil {
		t.Errorf("Error updating transcript title: %v", err)
	}

	retrievedTranscript, _ := transcriptRepository.Get(transcript.ID.Hex(), transcript.UserID)
	assert.Equal(t, newTitle, *retrievedTranscript.Title)
}

func TestTranscriptMongoRepository_UpdateSummary(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_UpdateSummary",
	}

	transcript := &model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Exporter:          []*model.TranscriptExporter{},
		Files:             []*model.AudioFile{},
		ID:                primitive.NewObjectID(),
		Language:          nil,
		Status:            model.TranscriptStatusCreated,
		Summary:           nil,
		Title:             nil,
		UserID:            "user123",
	}
	_, err := transcriptRepository.Database.Collection(transcriptRepository.CollectionName).InsertOne(nil, transcript)
	if err != nil {
		t.Errorf("Error adding transcript: %v", err)
	}

	newSummary := "New summary"
	if err := transcriptRepository.UpdateSummary(newSummary, transcript.UserID, transcript.ID.Hex()); err != nil {
		t.Errorf("Error updating transcript summary: %v", err)
	}

	retrievedTranscript, _ := transcriptRepository.Get(transcript.ID.Hex(), transcript.UserID)
	assert.Equal(t, newSummary, *retrievedTranscript.Summary)
}

func TestTranscriptMongoRepository_DeleteAll(t *testing.T) {
	transcriptRepository := TranscriptMongoRepository{
		Database:       db,
		CollectionName: "TestTranscriptMongoRepository_DeleteAll",
	}

	userIdWillBeDeleted := "userwillbedeleted"
	transcriptToBeDeleted, err := transcriptRepository.Create(userIdWillBeDeleted)
	assert.NoError(t, err)

	transcriptToBeDeleted2, err := transcriptRepository.Create(userIdWillBeDeleted)
	assert.NoError(t, err)

	transcriptToStay, err := transcriptRepository.Create("userwillstay")
	assert.NoError(t, err)

	err = transcriptRepository.DeleteAll(userIdWillBeDeleted)
	assert.NoError(t, err)

	deletedTranscript, _ := transcriptRepository.Get(transcriptToBeDeleted.ID.Hex(), userIdWillBeDeleted)
	assert.Nil(t, deletedTranscript)
	deletedTranscript2, _ := transcriptRepository.Get(transcriptToBeDeleted2.ID.Hex(), userIdWillBeDeleted)
	assert.Nil(t, deletedTranscript2)

	existingTranscript, _ := transcriptRepository.Get(transcriptToStay.ID.Hex(), "userwillstay")
	assert.Equal(t, transcriptToStay.ID.Hex(), existingTranscript.ID.Hex())
}
