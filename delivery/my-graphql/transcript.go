package my_graphql

import (
	"context"
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils"
	"dictate-buddy-api/utils/errortracking"
	"errors"
	"fmt"
	"net/http"
	"os"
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

func (r *mutationResolver) TriggerTranscription(ctx context.Context, connectors []*model.ConnectorInput, transcriptID string) (model.CreditCheckStatus, error) {
	userId := c.GetUserIdFromContext(ctx)

	sendWakeUpRequestWorker()

	transcript, _ := transcriptRepository.Get(transcriptID, userId)
	user, _ := userRepository.Get(userId)

	if utils.HasNotEnoughCredits(*user.SubscriptionSettings, *transcript.DurationInSeconds) {
		creditCheckStatus := model.CreditCheckStatusFreePlanNotEnoughCredit
		if utils.IsUserSubscribed(*user.SubscriptionSettings) {
			creditCheckStatus = model.CreditCheckStatusSubscribedNotEnoughCredit
		}
		return creditCheckStatus, nil
	}

	if err := c.PublishTranscriptMessage(*transcript, connectors); err != nil {
		return model.CreditCheckStatusFailed, err
	}

	input := utils.DeductCredits(*user.SubscriptionSettings, *transcript.DurationInSeconds)
	err := userRepository.UpdateSubscription(userId, input)
	if err != nil {
		return model.CreditCheckStatusFailed, err
	}

	if err := transcriptRepository.UpdateStatus(model.TranscriptStatusInProgress, userId, transcript.ID); err != nil {
		return model.CreditCheckStatusFailed, err
	}

	return model.CreditCheckStatusSuccess, nil
}

func sendWakeUpRequestWorker() {
	_, err := http.Get(fmt.Sprintf("%v/wake-up", os.Getenv("WORKER_URI")))
	if err != nil {
		errortracking.Tracker.CaptureError(errors.New(fmt.Sprintf("Failed to send wake-up request: %v", err)), nil)
	}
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
