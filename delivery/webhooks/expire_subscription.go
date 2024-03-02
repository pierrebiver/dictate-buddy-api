package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"fmt"
	"net/http"
)

func ExpireSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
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
