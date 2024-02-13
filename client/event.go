package client

import (
	"context"
	"dictate-buddy-api/utils/errortracking"
	"github.com/axiomhq/axiom-go/axiom"
	"os"
)

var eventClient *axiom.Client

func init() {
	var err error
	eventClient, err = axiom.NewClient()
	if err != nil {
		errortracking.Tracker.CaptureError(err, nil)
	}
}

func AddTranscriptionEvent(event map[string]any) {
	if os.Getenv("environment") == "local" {
		return
	}

	event["environment"] = os.Getenv("environment")

	_, err := eventClient.IngestEvents(context.Background(), "transcription", []axiom.Event{
		event,
	})

	if err != nil {
		errortracking.Tracker.CaptureError(err, nil)
	}
}

func AddStartTranscriptionEvent(transcriptId string, fileNumber int) {
	AddTranscriptionEvent(map[string]any{"status": "start", "id": transcriptId, "fileNumber": fileNumber})
}

func AddEndTranscriptionEvent(transcriptId string) {
	AddTranscriptionEvent(map[string]any{"status": "end", "id": transcriptId})
}
func AddFailedTranscriptionEvent(transcriptId, fileName string) {
	AddTranscriptionEvent(map[string]any{"status": "failed", "id": transcriptId, "fileName": fileName})
}
