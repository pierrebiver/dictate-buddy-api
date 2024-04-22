package webhooks

import (
	"dictate-buddy-api/model"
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

	transactionInput := model.TransactionInput{
		TransactionIdentifier: payload.Event.TransactionID,
	}
	err = database.NewTransactionRepository().Upsert(payload.Event.AppUserID, transactionInput, true)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"transactionId": payload.Event.TransactionID, "userId": payload.Event.AppUserID})
		http.Error(w, fmt.Sprintf("Cannot find transaction ID %v", payload.Event.TransactionID), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
