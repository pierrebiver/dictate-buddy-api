package client

import (
	"github.com/cenkalti/backoff/v4"
	"github.com/nlpcloud/nlpcloud-go"
	"net/http"
	"os"
)

var whisperClient *nlpcloud.Client
var headlineClient *nlpcloud.Client
var summarizeClient *nlpcloud.Client

func init() {
	whisperClient = nlpcloud.NewClient(&http.Client{}, nlpcloud.ClientParams{Model: "whisper", Token: os.Getenv("NLP_API_KEY"),
		GPU: true, Lang: "", Async: false})

	headlineClient = nlpcloud.NewClient(&http.Client{}, nlpcloud.ClientParams{Model: "t5-base-en-generate-headline", Token: os.Getenv("NLP_API_KEY"),
		GPU: false, Lang: "", Async: false})

	summarizeClient = nlpcloud.NewClient(&http.Client{}, nlpcloud.ClientParams{Model: "finetuned-llama-3-70b", Token: os.Getenv("NLP_API_KEY"),
		GPU: true, Lang: "", Async: false})
}

func GenerateSummary(text string) string {
	if text == "" {
		return ""
	}
	operation := func() (nlpcloud.Summarization, error) {
		result, err := summarizeClient.Summarization(nlpcloud.SummarizationParams{
			Text: text,
		})
		if err != nil {
			return nlpcloud.Summarization{}, err
		}
		return *result, err
	}
	summary, _ := backoff.RetryWithData[nlpcloud.Summarization](operation, backoff.NewExponentialBackOff())

	return summary.SummaryText
}

func GenerateTitle(text string) string {
	if text == "" {
		return "No Title"
	}
	operation := func() (nlpcloud.Summarization, error) {
		result, err := headlineClient.Summarization(nlpcloud.SummarizationParams{
			Text: text,
		})
		if err != nil {
			return nlpcloud.Summarization{}, err
		}
		return *result, err
	}
	headline, _ := backoff.RetryWithData[nlpcloud.Summarization](operation, backoff.NewExponentialBackOff())

	return headline.SummaryText
}

func Transcribe(fileName, id string) (string, error) {
	operation := func() (nlpcloud.ASR, error) {
		uri := GetAudioTranscriptBucketFileURI(fileName)
		result, err := whisperClient.ASR(nlpcloud.ASRParams{
			URL: &uri,
		})
		if err != nil {
			AddFailedTranscriptionEvent(id, fileName)
			return nlpcloud.ASR{}, err
		}
		return *result, err
	}
	result, err := backoff.RetryWithData[nlpcloud.ASR](operation, backoff.NewExponentialBackOff())
	return result.Text, err
}
