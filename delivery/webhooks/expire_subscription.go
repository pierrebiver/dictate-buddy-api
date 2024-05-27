package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
)

func ExpireSubscription(payload *model.WebhookPayload) error {

	credit := 0
	expired := model.SubscriptionStatusExpired
	subscriptionSettings := model.UserSubscriptionSettingsInput{
		SubscriptionCredit: &credit,
		Status:             &expired,
	}

	err := database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, subscriptionSettings)
	if err != nil {
		return errortracking.Tracker.CaptureError(err, map[string]string{"productId": payload.Event.ProductID, "userId": payload.Event.AppUserID})
	}

	return nil
}
