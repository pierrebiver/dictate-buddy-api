package webhooks

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"fmt"
	"net/http"
)

func SinglePurchaseWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		return
	}

	productDetails, err := database.NewProductRepository().Get(payload.Event.ProductID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot find product ID %v", payload.Event.ProductID), http.StatusBadRequest)
	}

	userSubscriptionSettings := model.UserSubscriptionSettingsInput{
		ExtraCredit: &productDetails.Credit,
	}

	err = database.NewUserRepository().UpdateSubscription(payload.Event.AppUserID, userSubscriptionSettings)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot update subscription with product ID %v and user ID: %v", payload.Event.ProductID, payload.Event.AppUserID), http.StatusBadRequest)
	}

	w.WriteHeader(http.StatusOK)
}
