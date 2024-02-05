package database

import (
	"go.mongodb.org/mongo-driver/mongo"
	"os"
	"testing"
)

var db *mongo.Database
var dbName = "__test__dictate_buddy_database"
var exitCode int

func TestMain(m *testing.M) {
	defer func() {
		if r := recover(); r != nil {

		}
		_ = db.Drop(nil)

		_ = client.Disconnect(nil)
		os.Exit(exitCode)
	}()
	os.Setenv("DATABASE_URL", "mongodb://localhost:27017")
	client := GetClient()

	db = client.Database(dbName)
	db.Drop(nil)
	exitCode = m.Run()
}
