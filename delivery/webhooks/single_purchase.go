package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
)

func SinglePurchase(payload *model.WebhookPayload) error {
	transactionInput := model.TransactionInput{
		TransactionIdentifier: payload.Event.TransactionID,
	}
	err := database.NewTransactionRepository().Upsert(payload.Event.AppUserID, transactionInput, true)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"transactionId": payload.Event.TransactionID, "userId": payload.Event.AppUserID})
		return errortracking.Tracker.CaptureError(err, map[string]string{"transactionId": payload.Event.TransactionID, "userId": payload.Event.AppUserID})
	}

	return nil
}
