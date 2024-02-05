package connector

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNotionConnector_AddNote(t *testing.T) {
	noteConnector, _ := GetNoteConnector(model.NoteConnectorTypeNotion, testUserId, testNotionConnectorId.Hex())
	databaseId := "475ced31-1009-4d8c-8646-0699602a1286"
	err := noteConnector.AddNote(testTranscriptId.Hex(), databaseId)
	assert.NoErrorf(t, err, "Error adding note Notion")

	transcript, _ := database.NewTranscriptRepository().Get(testTranscriptId.Hex(), testUserId)
	assert.NotNil(t, transcript)
	assert.Equal(t, len(transcript.Exporter), 1)
	assert.Equal(t, transcript.Exporter[0].DatabaseID, databaseId)
}

func TestNotionConnector_DatabaseList(t *testing.T) {
	databaseId := "475ced31-1009-4d8c-8646-0699602a1286"
	noteConnector, _ := GetNoteConnector(model.NoteConnectorTypeNotion, testUserId, testNotionConnectorId.Hex())
	dbList, err := noteConnector.DatabaseList()
	assert.NoError(t, err)
	assert.Equal(t, 1, len(dbList))
	assert.Equal(t, databaseId, dbList[0].ID)
}
