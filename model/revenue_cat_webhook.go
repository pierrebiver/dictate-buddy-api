package model

type SubscriberAttribute struct {
	Value       string `json:"value"`
	UpdatedAtMs int64  `json:"updated_at_ms"`
}

type WebhookEvent struct {
	EventTimestampMs         int64                          `json:"event_timestamp_ms"`
	ProductID                string                         `json:"product_id"`
	PeriodType               string                         `json:"period_type"`
	PurchasedAtMs            int64                          `json:"purchased_at_ms"`
	ExpirationAtMs           int64                          `json:"expiration_at_ms"`
	Environment              string                         `json:"environment"`
	EntitlementID            *string                        `json:"entitlement_id"` // Optional because it might not be present in all events
	EntitlementIDs           []string                       `json:"entitlement_ids"`
	PresentedOfferingID      *string                        `json:"presented_offering_id"` // Optional because it might not be present in all events
	TransactionID            string                         `json:"transaction_id"`
	OriginalTransactionID    string                         `json:"original_transaction_id"`
	IsFamilyShare            bool                           `json:"is_family_share"`
	CountryCode              string                         `json:"country_code"`
	AppUserID                string                         `json:"app_user_id"`
	Aliases                  []string                       `json:"aliases"`
	OriginalAppUserID        string                         `json:"original_app_user_id"`
	Currency                 string                         `json:"currency"`
	IsTrialConversion        bool                           `json:"is_trial_conversion"`
	Price                    float64                        `json:"price"`
	PriceInPurchasedCurrency float64                        `json:"price_in_purchased_currency"`
	SubscriberAttributes     map[string]SubscriberAttribute `json:"subscriber_attributes"`
	Store                    string                         `json:"store"`
	TakehomePercentage       float64                        `json:"takehome_percentage"`
	OfferCode                *string                        `json:"offer_code"` // Optional because it might not be present in all events
	Type                     string                         `json:"type"`
	ID                       string                         `json:"id"`
	AppID                    string                         `json:"app_id"`
	CancelReason             *string                        `json:"cancel_reason,omitempty"` // Optional, only present in cancellation events
}

type WebhookPayload struct {
	Event      WebhookEvent `json:"event"`
	APIVersion string       `json:"api_version"`
}
