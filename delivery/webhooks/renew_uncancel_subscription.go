package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"time"
)

func RenewUnCancelSubscription(payload *model.WebhookPayload) error {
	entitlementId := payload.Event.EntitlementIDs[0]
	fmt.Printf("renew uncancel hello world")
	subscriptionDetails, err := database.NewProductRepository().GetByEntitlement(entitlementId)
	if err != nil {
		return errortracking.Tracker.CaptureError(err, map[string]string{"entitlementID": entitlementId, "userId": payload.Event.AppUserID})
	}

	transactionInput := model.TransactionInput{
		TransactionIdentifier: payload.Event.TransactionID,
	}
	err = database.NewTransactionRepository().Upsert(payload.Event.AppUserID, transactionInput, true)
	if err != nil {
		return errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID, "transactionId": payload.Event.TransactionID})
	}

	renewalDate := time.UnixMilli(payload.Event.ExpirationAtMs)
	active := model.SubscriptionStatusActive
	userSubscriptionSettings := model.UserSubscriptionSettingsInput{
		RenewalDate: &renewalDate,
		Status:      &active,
		Plan:        subscriptionDetails.Plan,
	}

	shouldRenewCredit := payload.Event.Type != "UNCANCELLATION" && payload.Event.Type != "INITIAL_PURCHASE"
	if shouldRenewCredit {
		userSubscriptionSettings.SubscriptionCredit = &subscriptionDetails.Credit
	}
	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, userSubscriptionSettings)
	if err != nil {
		return errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
	}

	return nil
}
