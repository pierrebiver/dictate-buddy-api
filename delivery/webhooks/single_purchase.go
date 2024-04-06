package webhooks

import (
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"net/http"
)

func SinglePurchaseWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		return
	}

	err = database.NewTransactionRepository().Validate(payload.Event.TransactionID)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"transactionId": payload.Event.TransactionID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot find transaction ID %v", payload.Event.TransactionID), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
