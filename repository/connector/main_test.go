package connector

import (
	"dictate-buddy-api/repository/database"
	"os"
	"testing"
)

var exitCode int
var dbName = "__test__dictate_buddy_connector"

func TestMain(m *testing.M) {
	defer func() {
		if r := recover(); r != nil {

		}
		_ = database.GetClient().Database(dbName).Drop(nil)

		database.Close()
		os.Exit(exitCode)
	}()
	os.Setenv("DATABASE_URL", "mongodb://localhost:27017")
	os.Setenv("DATABASE_NAME", "__test__dictate_buddy_connector")

	_ = database.GetClient().Database(dbName).Drop(nil)

	exitCode = m.Run()
}

func setup() {

}
