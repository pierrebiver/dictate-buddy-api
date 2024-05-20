package connector

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
)

func GetAllConnectors(userId string) []NoteConnector {
	var connectors []NoteConnector
	for _, connectorType := range model.AllNoteConnectorType {
		connectors = append(connectors, getConnectorsByType(connectorType, userId)...)
	}
	return connectors
}

func getConnectorsByType(connectorType model.NoteConnectorType, userId string) []NoteConnector {
	switch connectorType {
	case model.NoteConnectorTypeNotion:
		return getNoteConnectors[model.NotionExtraData](userId, connectorType)
	}

	return []NoteConnector{}
}

func getNoteConnectors[T any](userId string, connectorType model.NoteConnectorType) []NoteConnector {
	allConnectors, _ := database.NewNoteConnectorRepository[T]().GetMany(userId)
	var noteConnectors []NoteConnector
	for _, connector := range allConnectors {
		if noteConnector, err := GetNoteConnector(connectorType, userId, connector.ID.Hex()); err == nil {
			noteConnectors = append(noteConnectors, noteConnector)
		}
	}
	return noteConnectors
}

func GetNoteConnector(connectorType model.NoteConnectorType, userId, connectorId string) (NoteConnector, error) {
	switch connectorType {
	case model.NoteConnectorTypeNotion:
		return NewNotionConnector(userId, connectorId)
		//case model.NoteConnectorTypeEvernote:
		//	return NewEvernoteConnector(userId)
	}
	return nil, errortracking.Tracker.CaptureError(fmt.Errorf("Connector type %v not implemented", connectorType), nil)
}
