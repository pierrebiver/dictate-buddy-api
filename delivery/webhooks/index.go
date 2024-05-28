package webhooks

import (
	"net/http"
)

func MainWebhookHandler(w http.ResponseWriter, r *http.Request) {
	payload, err := getEvent(w, r)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	switch payload.Event.Type {
	case "RENEWAL":
		err = RenewUnCancelSubscription(payload)
		break
	case "UNCANCELLATION":
		err = RenewUnCancelSubscription(payload)
		break
	case "INITIAL_PURCHASE":
		err = RenewUnCancelSubscription(payload)
		break
	case "CANCELLATION":
		err = CancelSubscription(payload)
		break
	case "EXPIRATION":
		err = ExpireSubscription(payload)
		break
	case "NON_RENEWING_PURCHASE":
		err = SinglePurchase(payload)
		break
	default:
		println("not found")
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
