package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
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
	subscriptionDetails, err := database.NewSubscriptionRepository().Get(payload.Event.ProductID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot find product ID %v", payload.Event.ProductID), http.StatusBadRequest)
	}

	renewalDate := time.UnixMilli(payload.Event.ExpirationAtMs)
	userSubscriptionSettings := model.UserSubscriptionSettingsInput{
		RenewalDate: &renewalDate,
		Status:      model.SubscriptionStatusActive, Plan: &subscriptionDetails.Plan,
	}

	if payload.Event.Type != "UNCANCELLATION" {
		userSubscriptionSettings.SubscriptionCredit = &subscriptionDetails.Credit
	}

	if payload.Event.Type == "INITIAL_PURCHASE" {
		subscribedAt := time.UnixMilli(payload.Event.PurchasedAtMs)
		userSubscriptionSettings.SubscribedAt = &subscribedAt
	}

	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, userSubscriptionSettings)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
	}

	w.WriteHeader(http.StatusOK)
}
