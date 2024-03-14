package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"net/http"
	"time"
)

func StartSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		return
	}

	subscriptionDetails, err := database.NewProductRepository().Get(payload.Event.ProductID)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot find product ID %v", payload.Event.ProductID), http.StatusBadRequest)
		return
	}

	renewalDate := time.UnixMilli(payload.Event.ExpirationAtMs)
	userSubscriptionSettings := model.UserSubscriptionSettingsInput{
		RenewalDate: &renewalDate,
		Status:      model.SubscriptionStatusActive, Plan: subscriptionDetails.Plan,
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
		errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
