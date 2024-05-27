package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
)

func CancelSubscription(payload *model.WebhookPayload) error {

	canceled := model.SubscriptionStatusCanceled
	subscriptionSettings := model.UserSubscriptionSettingsInput{
		Status: &canceled,
	}

	err := database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, subscriptionSettings)
	if err != nil {
		return errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
	}

	return nil
}
