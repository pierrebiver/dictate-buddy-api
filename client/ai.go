package client

import (
	"github.com/nlpcloud/nlpcloud-go"
	"net/http"
	"os"
)

var whisperClient *nlpcloud.Client
var summarizeClient *nlpcloud.Client

func init() {
	whisperClient = nlpcloud.NewClient(&http.Client{}, nlpcloud.ClientParams{Model: "whisper", Token: os.Getenv("NLP_API_KEY"),
		GPU: true, Lang: "", Async: false})

	summarizeClient = nlpcloud.NewClient(&http.Client{}, nlpcloud.ClientParams{Model: "t5-base-en-generate-headline", Token: os.Getenv("NLP_API_KEY"),
		GPU: false, Lang: "", Async: false})
}

func GenerateTitle(text string) string {
	if text == "" {
		return "No Title"
	}
	summary, _ := summarizeClient.Summarization(nlpcloud.SummarizationParams{
		Text: text,
	})

	return summary.SummaryText
}

func Transcribe(url string) string {
	result, _ := whisperClient.ASR(nlpcloud.ASRParams{
		URL: &url,
	})
	return result.Text
}
