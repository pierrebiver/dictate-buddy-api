package connector

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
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
		return getNotionConnectors(userId)
	}
	panic(fmt.Sprintf("Connector type %v not implemented", connectorType))
}

func getNotionConnectors(userId string) []NoteConnector {
	notionConnectors, _ := database.NewNotionConnectorRepository().GetMany(userId)
	var noteConnectors []NoteConnector
	for _, connector := range notionConnectors {
		noteConnectors = append(noteConnectors, GetNoteConnector(model.NoteConnectorTypeNotion, userId, connector.ID.Hex()))
	}
	return noteConnectors
}

func GetNoteConnector(connectorType model.NoteConnectorType, userId, connectorId string) NoteConnector {
	switch connectorType {
	case model.NoteConnectorTypeNotion:
		return NewNotionConnector(userId, connectorId)
		//case model.NoteConnectorTypeEvernote:
		//	return NewEvernoteConnector(userId)
	}
	panic(fmt.Sprintf("Connector type %v not implemented", connectorType))
}
