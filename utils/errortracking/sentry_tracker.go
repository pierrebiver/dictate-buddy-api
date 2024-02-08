package errortracking

import (
	"fmt"
	"github.com/getsentry/sentry-go"
	"os"
)

type SentryTracker struct{}

func (s *SentryTracker) CaptureError(err error, tags map[string]string) error {
	if os.Getenv("ENVIRONMENT") == "local" {
		fmt.Println(err)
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
