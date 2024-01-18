package connector

import "dictate-buddy-api/model"

type NoteConnector interface {
	DatabaseList() ([]model.DatabaseType, error)
	UpdateDefaultDatabase(userId, newDefaultDatabaseId string) error
	AddNote(transcriptId, databaseId string) error
	CreateNote(title, databaseId string) (string, error)
	UpdateNote(noteId, content string) error
}

type NoteConnectorBase struct {
	DefaultDatabase *string
	ID              string
	ConnectorType   model.NoteConnectorType
}
