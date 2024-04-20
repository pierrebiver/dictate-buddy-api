package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"net/http"
)

func ExpireSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		return
	}

	credit := 0
	expired := model.SubscriptionStatusExpired
	subscriptionSettings := model.UserSubscriptionSettingsInput{
		SubscriptionCredit: &credit,
		Status:             &expired,
	}

	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, subscriptionSettings)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
