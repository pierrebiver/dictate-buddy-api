package connector

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
)

type NoteConnector interface {
	DatabaseList() ([]*model.DatabaseType, error)
	UpdateDefaultDatabase(newDefaultDatabaseId string) error
	AddNote(transcriptId, databaseId string) error
	CreateNote(title, databaseId string) (string, error)
	UpdateNote(noteId, content string) error
	DefaultDatabase() *string
	ConnectorID() *string
	DeleteConnector() error
	Type() model.NoteConnectorType
}

type NoteConnectorBase struct {
	DefaultDatabase *string
	ID              string
	ConnectorType   model.NoteConnectorType
	UserId          string
}

func AddNote(nc NoteConnector, transcriptId, databaseId, userId string, connectorType model.NoteConnectorType) error {
	transcriptRepository := database.NewTranscriptRepository()
	transcriptSegmentRepository := database.NewTranscriptSegmentRepository()
	transcript, _ := transcriptRepository.Get(transcriptId, userId)

	noteId, err := nc.CreateNote(*transcript.Title, databaseId)
	if err != nil {
		return err
	}

	count := transcriptSegmentRepository.Count(transcriptId)
	for i := int64(0); i < count; i++ {
		segmentTotal, _ := transcriptSegmentRepository.GetMany(int(i), 1, transcriptId)
		if len(segmentTotal.TranscriptSegments) > 0 {
			segment := segmentTotal.TranscriptSegments[0]
			if err := nc.UpdateNote(noteId, segment.Text); err != nil {
				return err
			}
		}
	}
	transcriptRepository.UpdateNoteExporter(transcriptId, model.TranscriptExporter{
		ConnectorType: connectorType,
		DatabaseID:    databaseId,
		NoteID:        noteId,
	})
	return err
}
