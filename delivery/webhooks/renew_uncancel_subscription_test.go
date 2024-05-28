package webhooks

import (
	"bytes"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRenewSubscription(t *testing.T) {
	path := filepath.Join("test_data", "renew_subscription.json")
	jsonData, err := os.ReadFile(path)
	assert.NoError(t, err)
	req, err := http.NewRequest("POST", "/revenuecat-webhook", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer ded8TMA6xar5pwmyef")
	assert.NoError(t, err)

	// reset user
	database.NewUserRepository().Delete(userId)
	createUser()

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(MainWebhookHandler)

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)

	user, err := database.NewUserRepository().Get(userId)
	assert.NoError(t, err)
	assert.Equal(t, model.SubscriptionStatusActive, user.SubscriptionSettings.Status)

	subscriptionDetails, err := database.NewProductRepository().GetByEntitlement(entitlementId)
	assert.NoError(t, err)
	assert.Equal(t, subscriptionDetails.Plan, user.SubscriptionSettings.Plan)
	assert.Equal(t, subscriptionDetails.Credit, user.SubscriptionSettings.SubscriptionCredit)
}

func TestUnCancelSubscription(t *testing.T) {
	path := filepath.Join("test_data", "uncancel_subscription.json")
	jsonData, err := os.ReadFile(path)
	assert.NoError(t, err)
	req, err := http.NewRequest("POST", "/revenuecat-webhook", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer ded8TMA6xar5pwmyef")
	assert.NoError(t, err)

	// reset user
	database.NewUserRepository().Delete(userId)
	createUser()

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(MainWebhookHandler)

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)

	user, err := database.NewUserRepository().Get(userId)
	assert.NoError(t, err)
	assert.Equal(t, model.SubscriptionStatusActive, user.SubscriptionSettings.Status)

	subscriptionDetails, err := database.NewProductRepository().GetByEntitlement(entitlementId)
	assert.NoError(t, err)
	assert.Equal(t, subscriptionDetails.Plan, user.SubscriptionSettings.Plan)
	assert.Equal(t, 0, user.SubscriptionSettings.SubscriptionCredit)
}

func TestStartPurchaseSubscription(t *testing.T) {
	path := filepath.Join("test_data", "start_subscription.json")
	jsonData, err := os.ReadFile(path)
	assert.NoError(t, err)
	req, err := http.NewRequest("POST", "/revenuecat-webhook", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer ded8TMA6xar5pwmyef")
	assert.NoError(t, err)

	// reset user
	database.NewUserRepository().Delete(userId)
	createUser()

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(MainWebhookHandler)

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
	user, err := database.NewUserRepository().Get(userId)
	assert.NoError(t, err)
	assert.Equal(t, model.SubscriptionStatusActive, user.SubscriptionSettings.Status)

	subscriptionDetails, err := database.NewProductRepository().GetByEntitlement(entitlementId)
	assert.NoError(t, err)
	assert.Equal(t, subscriptionDetails.Plan, user.SubscriptionSettings.Plan)
	assert.Equal(t, 0, user.SubscriptionSettings.SubscriptionCredit)
}
