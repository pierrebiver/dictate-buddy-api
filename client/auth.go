package client

import "os"
import "github.com/clerkinc/clerk-sdk-go/clerk"

var AuthClient clerk.Client

func init() {
	var err error
	AuthClient, err = clerk.NewClient(os.Getenv("CLERK_SECRET_KEY"))
	if err != nil {
		// handle error
	}
}
