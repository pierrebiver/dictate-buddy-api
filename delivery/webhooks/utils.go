package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/utils/errortracking"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

func getEvent(w http.ResponseWriter, r *http.Request) (*model.WebhookPayload, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader != fmt.Sprintf("Bearer %s", os.Getenv("REVENUECAT_BEARER_TOKEN")) {
		err := errors.New("unauthorized")
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	var payload model.WebhookPayload
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}
	defer r.Body.Close()

	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Error parsing JSON body", http.StatusBadRequest)
		return nil, errortracking.Tracker.CaptureError(err, nil)
	}

	return &payload, nil
}
