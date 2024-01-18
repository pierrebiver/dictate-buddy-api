package connector

import "dictate-buddy-api/model"

type NotionConnector struct {
	*NoteConnectorBase
}

func NewNotionConnector(id string, defaultDb *string) NotionConnector {
	return NotionConnector{
		&NoteConnectorBase{DefaultDatabase: defaultDb,
			ID:            id,
			ConnectorType: model.NoteConnectorTypeNotion,
		},
	}
}

func (n NotionConnector) DatabaseList() ([]model.DatabaseType, error) {
	//TODO implement me
	panic("implement me")
}

func (n NotionConnector) UpdateDefaultDatabase(userId, newDefaultDatabaseId string) error {
	//TODO implement me
	panic("implement me")
}

func (n NotionConnector) AddNote(transcriptId, databaseId string) error {
	//TODO implement me
	panic("implement me")
}

func (n NotionConnector) CreateNote(title, databaseId string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (n NotionConnector) UpdateNote(noteId, content string) error {
	//TODO implement me
	panic("implement me")
}
