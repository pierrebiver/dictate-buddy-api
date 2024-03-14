package webhooks

import (
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
)

func RevenueCatWebhooksRouter(r chi.Router) {
	sentryHandler := sentryhttp.New(sentryhttp.Options{})

	r.Post("/validate_start_subscription", sentryHandler.HandleFunc(ValidateStartSubscriptionWebhookHandler))
	r.Post("/renew_uncancel_subscription", sentryHandler.HandleFunc(RenewUnCancelSubscriptionWebhookHandler))
	r.Post("/cancel_subscription", sentryHandler.HandleFunc(CancelSubscriptionWebhookHandler))
	r.Post("/expire_subscription", sentryHandler.HandleFunc(ExpireSubscriptionWebhookHandler))
	r.Post("/single_purchase", sentryHandler.HandleFunc(SinglePurchaseWebhookHandler))
}
