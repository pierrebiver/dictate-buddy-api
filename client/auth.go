package client

import (
	"context"
	"dictate-buddy-api/utils/errortracking"
	"os"
)
import "github.com/clerkinc/clerk-sdk-go/clerk"

var AuthClient clerk.Client

func init() {
	var err error
	AuthClient, err = clerk.NewClient(os.Getenv("CLERK_SECRET_KEY"))
	if err != nil {
		errortracking.Tracker.CaptureError(err, nil)
	}
}

func GetUserIdFromContext(ctx context.Context) string {
	session, _ := clerk.SessionFromContext(ctx)
	return session.Claims.Subject
}
