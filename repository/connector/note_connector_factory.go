package connector

import "dictate-buddy-api/model"

func GetNoteConnector(connectorType model.NoteConnectorType, userId string) NoteConnector {
	switch connectorType {
	case model.NoteConnectorTypeNotion:
		return NewNotionConnector(userId)
		//case model.NoteConnectorTypeEvernote:
		//	return NewEvernoteConnector(userId)
	}
	panic("Connector type not implemented")
}

func GetAllConnectors(userId string) []NoteConnector {
	var connectors []NoteConnector
	for _, connectorType := range model.AllNoteConnectorType {
		connectors = append(connectors, GetNoteConnector(connectorType, userId))
	}
	return connectors
}
