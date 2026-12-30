// Package testutil supplies isolated, real SQLite databases for integration tests.
package testutil

import (
	"path/filepath"
	"testing"

	"github.com/CBYeuler/automation-backend/backend/database"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Database(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "machines.db")), &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, _, err := database.Migrate(db, "up"); err != nil {
		t.Fatal(err)
	}
	return db
}
