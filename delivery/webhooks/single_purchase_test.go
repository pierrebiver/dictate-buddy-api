package webhooks

import (
	"bytes"
	"dictate-buddy-api/repository/database"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSinglePurchase(t *testing.T) {
	path := filepath.Join("test_data", "single_purchase_event.json")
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
}
