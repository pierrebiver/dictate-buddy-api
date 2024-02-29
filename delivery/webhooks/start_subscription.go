package webhooks

import (
	"dictate-buddy-api/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func StartSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader != fmt.Sprintf("Bearer %s", os.Getenv("REVENUECAT_BEARER_TOKEN")) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var payload model.WebhookPayload
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Error parsing JSON body", http.StatusBadRequest)
		return
	}

	// update user by setting credit, renewal date, plan type

	w.WriteHeader(http.StatusOK)
}
