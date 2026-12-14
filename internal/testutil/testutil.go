// Package testutil holds helpers for tests only. Production code must not
// import it: keeping it out of internal/db means the "testing" package is
// no longer compiled into the app binary.
package testutil

import (
	"testing"
	"world-builder/internal/db"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// SetupTestDB returns a fresh in-memory SQLite database with every table migrated.
// Each call gets its own database, so tests never see each other's data.
func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	if err := database.AutoMigrate(db.AllModels()...); err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}
	return database
}
