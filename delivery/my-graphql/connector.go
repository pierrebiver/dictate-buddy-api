package my_graphql

import (
	"context"
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/connector"
)

func (r *mutationResolver) DeleteConnector(ctx context.Context, connectorID string, connectorType model.NoteConnectorType) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)
	noteConnector, err := connector.GetNoteConnector(connectorType, userId, connectorID)
	if err != nil {
		return false, err
	}

	err = noteConnector.DeleteConnector()
	return true, err
}

func (r *mutationResolver) UpdateDefaultDatabase(ctx context.Context, connectorType model.NoteConnectorType, connectorID string, newDefaultDatabaseID string) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)
	noteConnector, err := connector.GetNoteConnector(connectorType, userId, connectorID)
	if err != nil {
		return false, err
	}
	err = noteConnector.UpdateDefaultDatabase(newDefaultDatabaseID)
	return true, err
}

func (r *queryResolver) Connectors(ctx context.Context) ([]*model.ConnectorOutput, error) {
	userId := c.GetUserIdFromContext(ctx)
	connectors := connector.GetAllConnectors(userId)
	var connectorsOutput []*model.ConnectorOutput
	for _, noteConnector := range connectors {
		connectorsOutput = append(connectorsOutput, createConnectorOutput(noteConnector))
	}
	return connectorsOutput, nil
}

func (r *queryResolver) GetConnector(ctx context.Context, connectorType model.NoteConnectorType, connectorID string) (*model.ConnectorOutput, error) {
	userId := c.GetUserIdFromContext(ctx)

	noteConnector, err := connector.GetNoteConnector(connectorType, userId, connectorID)
	if err != nil {
		return nil, err
	}
	return createConnectorOutput(noteConnector), nil
}

func createConnectorOutput(noteConnector connector.NoteConnector) *model.ConnectorOutput {
	dblist, _ := noteConnector.DatabaseList()
	return &model.ConnectorOutput{
		DatabaseList:    dblist,
		DefaultDatabase: noteConnector.DefaultDatabase(),
		ID:              noteConnector.ConnectorID(),
		Type:            noteConnector.Type(),
	}
}
