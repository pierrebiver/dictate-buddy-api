package errortracking

type TrackerDefinition interface {
	CaptureError(err error, tags map[string]string) error
}

var Tracker = NewSentryTracker()
