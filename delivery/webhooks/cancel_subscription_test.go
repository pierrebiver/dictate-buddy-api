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

func TestCancelSubscription(t *testing.T) {
	path := filepath.Join("test_data", "cancel_subscription.json")
	jsonData, err := os.ReadFile(path)
	assert.NoError(t, err)
	req, err := http.NewRequest("POST", "/revenuecat-webhook", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer ded8TMA6xar5pwmyef")
	assert.NoError(t, err)

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(MainWebhookHandler)

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
	user, err := database.NewUserRepository().Get(userId)
	assert.NoError(t, err)

	assert.Equal(t, model.SubscriptionStatusCanceled, user.SubscriptionSettings.Status)
}
