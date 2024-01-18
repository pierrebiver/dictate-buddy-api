package client

import (
	"cloud.google.com/go/pubsub"
	"context"
	"os"
	"strconv"
)

var SpeechToProcessTopic *pubsub.Topic
var TranscriptionSubscription *pubsub.Subscription
var pubsubClient *pubsub.Client

func init() {
	pubsubClient, _ = pubsub.NewClient(context.Background(), os.Getenv("GOOGLE_CLOUD_PROJECT_ID"))
	SpeechToProcessTopic = pubsubClient.Topic("speechToProcess")
	TranscriptionSubscription = pubsubClient.Subscription("TranscriptionSubscription")
	maxMessage, _ := strconv.Atoi(os.Getenv("MAX_MESSAGE_PUBSUB"))
	TranscriptionSubscription.ReceiveSettings.MaxOutstandingMessages = maxMessage
}
