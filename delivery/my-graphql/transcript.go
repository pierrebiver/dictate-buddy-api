package my_graphql

import (
	"context"
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"fmt"
)

var transcriptRepository = database.NewTranscriptRepository()
var transcriptSegmentRepository = database.NewTranscriptSegmentRepository()

func (r *mutationResolver) CreateTranscript(ctx context.Context) (*model.Transcript, error) {
	userId := c.GetUserIdFromContext(ctx)

	return transcriptRepository.Create(userId)
}

func (r *mutationResolver) DeleteTranscript(ctx context.Context, transcriptID string) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)

	err := transcriptRepository.Delete(transcriptID, userId)
	return true, err
}

func (r *mutationResolver) TriggerTranscription(ctx context.Context, connectors []*model.ConnectorInput, transcriptID string) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)
	fmt.Printf(transcriptID)
	transcript, _ := transcriptRepository.Get(transcriptID, userId)
	if err := c.PublishTranscriptMessage(*transcript, connectors); err != nil {
		return false, err
	}

	if err := transcriptRepository.UpdateStatus(model.TranscriptStatusInProgress, userId, transcript.ID); err != nil {
		return false, err
	}

	return true, nil
}

func (r *mutationResolver) UpdateTranscriptTitle(ctx context.Context, title string, transcriptionID string) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)
	err := transcriptRepository.UpdateTitle(title, userId, transcriptionID)
	return true, err
}

func (r *queryResolver) GetTranscript(ctx context.Context, id string) (*model.Transcript, error) {
	userId := c.GetUserIdFromContext(ctx)
	return transcriptRepository.Get(id, userId)
}

func (r *queryResolver) TranscriptSegments(ctx context.Context, skip int, take int, transcriptID string) (*model.TranscriptSegmentTotalCount, error) {
	return transcriptSegmentRepository.GetMany(skip, take, transcriptID)
}

func (r *queryResolver) Transcripts(ctx context.Context, filter *string, skip int, take int) (*model.TranscriptTotalCount, error) {
	userId := c.GetUserIdFromContext(ctx)
	return transcriptRepository.GetMany(skip, take, &userId, filter)
}
