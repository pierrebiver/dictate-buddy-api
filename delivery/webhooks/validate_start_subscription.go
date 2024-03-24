package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"net/http"
	"time"
)

// We use a webhook to validate that user indeed made a purchase through revenuecat to prevent fraud
func ValidateStartSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		return
	}

	renewalDate := time.UnixMilli(payload.Event.ExpirationAtMs)
	userSubscriptionSettings := model.UserSubscriptionSettingsInput{
		RenewalDate: &renewalDate,
		Status:      model.SubscriptionStatusActive,
	}

	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, userSubscriptionSettings)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
