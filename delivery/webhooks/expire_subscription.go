package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func ExpireSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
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

	credit := 0
	subscriptionSettings := model.UserSubscriptionSettingsInput{
		SubscriptionCredit: &credit,
		Status:             model.SubscriptionStatusExpired,
	}

	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, subscriptionSettings)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
	}

	w.WriteHeader(http.StatusOK)
}
