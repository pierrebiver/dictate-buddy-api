package connector

import "dictate-buddy-api/model"

type EverNoteConnector struct {
	ConnectorBase *NoteConnectorBase
	UserId        string
}

func (e EverNoteConnector) Type() model.NoteConnectorType {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) DatabaseList() ([]*model.DatabaseType, error) {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) UpdateDefaultDatabase(newDefaultDatabaseId string) error {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) AddNote(transcriptId, databaseId string) error {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) CreateNote(title, databaseId string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) UpdateNote(noteId, content string) error {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) DefaultDatabase() *string {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) ConnectorID() *string {
	//TODO implement me
	panic("implement me")
}

func (e EverNoteConnector) DeleteConnector() error {
	//TODO implement me
	panic("implement me")
}

func NewEvernoteConnector(userId string) NoteConnector {
	return EverNoteConnector{
		ConnectorBase: nil,
		UserId:        userId,
	}
}
