package client

import (
	"cloud.google.com/go/pubsub"
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/utils/errortracking"
	"encoding/json"
	"fmt"
	_ "github.com/joho/godotenv/autoload"
	"os"
	"strconv"
)

var SpeechToProcessTopic *pubsub.Topic
var TranscriptionSubscription *pubsub.Subscription
var PubsubClient *pubsub.Client

func init() {
	var err error
	PubsubClient, err = pubsub.NewClient(context.Background(), os.Getenv("GOOGLE_CLOUD_PROJECT_ID"))
	if err != nil {
		errortracking.Tracker.CaptureError(fmt.Errorf("pub sub new client: %+v", err), nil)
	}
	SpeechToProcessTopic = PubsubClient.Topic(os.Getenv("GOOGLE_PUBSUB_TOPIC_ID"))
	TranscriptionSubscription = PubsubClient.Subscription(os.Getenv("GOOGLE_PUBSUB_SUBSCRIPTION_ID"))
	maxMessage, _ := strconv.Atoi(os.Getenv("MAX_MESSAGE_PUBSUB"))
	TranscriptionSubscription.ReceiveSettings.MaxOutstandingMessages = maxMessage
}

func PublishTranscriptMessage(transcript model.Transcript, connectors []*model.ConnectorInput) error {
	var fileUrls []string
	for _, file := range transcript.Files {
		fileUrls = append(fileUrls, file.URL)
	}

	t := model.TranscriptionMessage{
		FileNames:         fileUrls,
		TranscriptionID:   transcript.ID.Hex(),
		UserID:            transcript.UserID,
		Connectors:        connectors,
		DurationInSeconds: *transcript.DurationInSeconds,
	}

	b, err := json.Marshal(t)
	if err != nil {
		return errortracking.Tracker.CaptureError(fmt.Errorf("error marshal transcript msg: %+v", err), map[string]string{"transcription_id": transcript.ID.Hex()})
	}

	result := SpeechToProcessTopic.Publish(context.Background(), &pubsub.Message{
		Data: b,
	})
	_, err = result.Get(context.Background())
	if err != nil {
		return errortracking.Tracker.CaptureError(fmt.Errorf("publish message to topic : %+v", err), map[string]string{"transcription_id": transcript.ID.Hex()})
	}

	return nil
}
