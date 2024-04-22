package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"net/http"
	"time"
)

func ValidateStartSubscriptionWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		return
	}

	renewalDate := time.UnixMilli(payload.Event.ExpirationAtMs)
	active := model.SubscriptionStatusActive
	userSubscriptionSettings := model.UserSubscriptionSettingsInput{
		RenewalDate: &renewalDate,
		Status:      &active,
	}

	transactionInput := model.TransactionInput{
		TransactionIdentifier: payload.Event.TransactionID,
	}
	err = database.NewTransactionRepository().Upsert(payload.Event.AppUserID, transactionInput, true)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID, "transactionId": payload.Event.TransactionID})
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
		return
	}

	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, userSubscriptionSettings)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
