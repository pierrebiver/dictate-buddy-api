package client

import (
	"cloud.google.com/go/pubsub"
	"context"
	"dictate-buddy-api/model"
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
		fmt.Printf("pub sub new client: %w", err)
	}
	SpeechToProcessTopic = PubsubClient.Topic("speechToProcess")
	TranscriptionSubscription = PubsubClient.Subscription("transcriptionSubscription")
	maxMessage, _ := strconv.Atoi(os.Getenv("MAX_MESSAGE_PUBSUB"))
	TranscriptionSubscription.ReceiveSettings.MaxOutstandingMessages = maxMessage
}

func PublishTranscriptMessage(transcript model.Transcript, connectors []*model.ConnectorInput) error {
	var fileUrls []string
	for _, file := range transcript.Files {
		fileUrls = append(fileUrls, file.URL)
	}

	t := model.TranscriptionMessage{
		FileNames:       fileUrls,
		TranscriptionID: transcript.ID.Hex(),
		UserID:          transcript.UserID.Hex(),
		Connectors:      connectors,
	}

	b, err := json.Marshal(t)
	if err != nil {
		return err
	}

	SpeechToProcessTopic.Publish(context.Background(), &pubsub.Message{
		Data: b,
	})
	return nil
}
