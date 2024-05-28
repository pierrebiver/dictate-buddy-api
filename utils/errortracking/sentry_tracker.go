package errortracking

import (
	"fmt"
	"github.com/getsentry/sentry-go"
	"log"
	"os"
	"runtime/debug"
)

type SentryTracker struct{}

func (s *SentryTracker) CaptureError(err error, tags map[string]string) error {
	if os.Getenv("ENVIRONMENT") == "local" || os.Getenv("ENVIRONMENT") == "" {
		fmt.Println(err)
		debug.PrintStack()
		return err
	}

	sentry.WithScope(func(scope *sentry.Scope) {
		for key, value := range tags {
			scope.SetTag(key, value)
		}
		sentry.CaptureException(err)
	})

	return err
}

func NewSentryTracker() TrackerDefinition {
	return &SentryTracker{}
}

func InitSentry(serverName string) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         "https://56da5a8b0d5ed71985314c511020b98a@o4506706928795648.ingest.sentry.io/4506706930892800",
		Environment: os.Getenv("ENVIRONMENT"),
		ServerName:  serverName,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
}
