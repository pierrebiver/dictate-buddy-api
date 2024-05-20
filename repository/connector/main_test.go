package connector

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"testing"
	"time"
)

var exitCode int
var dbName = "__test__dictate_buddy_connector"
var testNotionConnectorId primitive.ObjectID
var testUserId string
var testTranscriptId primitive.ObjectID

func TestMain(m *testing.M) {
	defer func() {
		if r := recover(); r != nil {

		}
		_ = database.GetClient().Database(dbName).Drop(nil)

		database.Close()
		os.Exit(exitCode)
	}()
	os.Setenv("DATABASE_URL", "mongodb://localhost:27017")
	os.Setenv("DATABASE_NAME", "__test__dictate_buddy_connector")

	_ = database.GetClient().Database(dbName).Drop(nil)
	setup()

	exitCode = m.Run()
}

func setup() {
	setupConnector()
	setupTranscript()
}

func setupConnector() {
	testNotionConnectorId = primitive.NewObjectID()
	testUserId = "userTest"
	noteConnector := model.NoteConnector[model.NotionExtraData]{
		ID:          &testNotionConnectorId,
		Name:        "Test",
		UserId:      testUserId,
		Type:        model.NoteConnectorTypeNotion,
		AccessToken: "secret_3ECZREBHnihXfULCZcshL3QD8udZ463Ta0rz9ObTBNh",
		ExtraData:   model.NotionExtraData{},
	}
	_ = database.NewNoteConnectorRepository[model.NotionExtraData]().Create(noteConnector)

}

func setupTranscript() {
	title := "This is an integration test"
	summary := "This is an integration test"
	testTranscriptId = primitive.NewObjectID()
	transcript := model.Transcript{
		CreatedAt:         time.Now(),
		DurationInSeconds: nil,
		Files:             nil,
		ID:                testTranscriptId,
		Language:          nil,
		Status:            model.TranscriptStatusDone,
		Title:             &title,
		UserID:            testUserId,
		Summary:           &summary,
	}
	database.GetDatabase().Collection("Transcript").InsertOne(nil, transcript)

	transcriptSegment := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     "test",
		ID:           primitive.NewObjectID(),
		Text:         "Test integration ",
		TranscriptID: transcript.ID,
	}
	database.GetDatabase().Collection("TranscriptionSegment").InsertOne(nil, transcriptSegment)

}
