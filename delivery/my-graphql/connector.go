package my_graphql

import (
	"context"
	"dictate-buddy-api/model"
)

// DeleteConnector is the resolver for the deleteConnector field.
func (r *mutationResolver) DeleteConnector(ctx context.Context, connectorID string) (bool, error) {
	panic("not implemented")
}

// UpdateDefaultDatabase is the resolver for the updateDefaultDatabase field.
func (r *mutationResolver) UpdateDefaultDatabase(ctx context.Context, connectorType model.NoteConnectorType, newDefaultDatabaseID string) (bool, error) {
	panic("not implemented")
}

// Connectors is the resolver for the connectors field.
func (r *queryResolver) Connectors(ctx context.Context) ([]*model.ConnectorOutput, error) {
	panic("not implemented")
}

// GetConnector is the resolver for the getConnector field.
func (r *queryResolver) GetConnector(ctx context.Context, connectorType model.NoteConnectorType) (*model.ConnectorOutput, error) {
	panic("not implemented")
}
