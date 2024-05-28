package webhooks

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils"
	"encoding/json"
	"go.mongodb.org/mongo-driver/mongo"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var db *mongo.Database
var dbName = "__test__dictate_buddy_database_webhook"
var exitCode int
var client *mongo.Client
var userId = "user_2YkaPN235bW4n4uxh0Pm6ujIN8N"
var entitlementId = "pro"

func TestMain(m *testing.M) {
	defer func() {
		if r := recover(); r != nil {

		}
		client.Disconnect(nil)
		_ = db.Drop(nil)
		os.Exit(exitCode)
	}()
	os.Setenv("DATABASE_URL", "mongodb://localhost:27017")
	os.Setenv("DATABASE_NAME", dbName)
	os.Setenv("REVENUECAT_BEARER_TOKEN", "ded8TMA6xar5pwmyef")

	client = database.GetClient()

	db = client.Database(dbName)
	db.Drop(nil)

	insertProducts()
	createUser()
	exitCode = m.Run()
}

func insertProducts() {
	var products []model.ProductDetails
	path := filepath.Join("test_data", "product.json")
	jsonFile, _ := os.ReadFile(path)
	err := json.Unmarshal(jsonFile, &products)
	if err != nil {
		log.Fatalf("Failed to unmarshal product: %v", err)
	}

	collection := db.Collection("Product")
	for _, product := range products {
		_, err := collection.InsertOne(context.TODO(), product)
		if err != nil {
			log.Fatalf("Failed to insert document: %v", err)
		}
	}
}

func createUser() {
	subscriptionSettings := model.UserSubscriptionSettings{
		SubscribedAt:       nil,
		RenewalDate:        nil,
		FreeCredit:         utils.DefaultFreeCreditInSeconds,
		SubscriptionCredit: 0,
		ExtraCredit:        0,
		Plan:               nil,
		Status:             model.SubscriptionStatusNotSubscribed,
	}

	user := model.User{
		ID:                   userId,
		CreatedAt:            time.Now(),
		SubscriptionSettings: &subscriptionSettings,
	}

	_, err := db.Collection("User").InsertOne(context.TODO(), user)
	if err != nil {
		log.Fatalf("Failed to insert document: %v", err)
	}
}
