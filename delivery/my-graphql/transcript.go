package my_graphql

import (
	"context"
	"dictate-buddy-api/model"
)

// CreateTranscript is the resolver for the createTranscript field.
func (r *mutationResolver) CreateTranscript(ctx context.Context) (*model.Transcript, error) {
	panic("not implemented")
}

// DeleteTranscript is the resolver for the deleteTranscript field.
func (r *mutationResolver) DeleteTranscript(ctx context.Context, transcriptID string) (bool, error) {
	panic("not implemented")
}

// TriggerTranscription is the resolver for the triggerTranscription field.
func (r *mutationResolver) TriggerTranscription(ctx context.Context, connectors []*model.ConnectorInput, transcriptID string) (bool, error) {
	panic("not implemented")
}

// UpdateTranscriptTitle is the resolver for the updateTranscriptTitle field.
func (r *mutationResolver) UpdateTranscriptTitle(ctx context.Context, title string, transcriptionID string) (bool, error) {
	panic("not implemented")
}

// GetTranscript is the resolver for the getTranscript field.
func (r *queryResolver) GetTranscript(ctx context.Context, id string) (*model.Transcript, error) {
	panic("not implemented")
}

// TranscriptSegments is the resolver for the transcriptSegments field.
func (r *queryResolver) TranscriptSegments(ctx context.Context, skip int, take int, transcriptID string) (*model.TranscriptSegmentTotalCount, error) {
	panic("not implemented")
}

// Transcripts is the resolver for the transcripts field.
func (r *queryResolver) Transcripts(ctx context.Context, filter *string, skip int, take int) (*model.TranscriptTotalCount, error) {
	panic("not implemented")
}
