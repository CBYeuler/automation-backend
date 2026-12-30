package database_test

import (
	"path/filepath"
	"testing"

	"github.com/CBYeuler/automation-backend/backend/database"
	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/golang-migrate/migrate/v4"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func openDB(t *testing.T, path string) *gorm.DB {
	t.Helper()
	db, err := database.Open(path)
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	return db
}

func check(t *testing.T, db *gorm.DB, action string, want uint) {
	t.Helper()
	version, dirty, err := database.Migrate(db, action)
	require.NoError(t, err)
	require.False(t, dirty)
	require.Equal(t, want, version)
}

func TestFreshDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.db")
	db := openDB(t, path)
	check(t, db, "version", 0)
	check(t, db, "up", 2)
	require.NoError(t, db.Create(&models.Machine{Name: "Press"}).Error)
	reopened := openDB(t, path)
	check(t, reopened, "version", 2)
	check(t, reopened, "up", 2)
	require.ErrorIs(t, reopened.Create(&models.Machine{Name: "Press"}).Error, gorm.ErrDuplicatedKey)
}

func TestLegacyUpgradeAndRollback(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), "legacy.db"))
	require.NoError(t, db.Exec(`
 CREATE TABLE machines (
 id INTEGER PRIMARY KEY AUTOINCREMENT, created_at DATETIME, updated_at DATETIME,
 deleted_at DATETIME, name TEXT UNIQUE, last_simulated DATETIME, simulated_runs INTEGER,
 status TEXT DEFAULT 'Offline', config_json JSON);
 INSERT INTO machines(id,name,status,config_json,simulated_runs) VALUES(42,'Press','Idle','{}',17);
 INSERT INTO machines(id,name,deleted_at) VALUES(43,'Retired','2025-01-01');`).Error)
	var before []models.Machine
	require.NoError(t, db.Unscoped().Order("id").Find(&before).Error)
	require.Len(t, before, 2)
	for _, step := range []struct {
		action  string
		version uint
	}{{"up", 2}, {"down", 1}, {"up", 2}} {
		check(t, db, step.action, step.version)
		require.Equal(t, step.version == 2, db.Migrator().HasIndex(&models.Machine{}, "idx_machines_active_status"))
		if step.version == 1 {
			_, _, err := database.Migrate(db, "down")
			require.ErrorContains(t, err, "baseline")
			check(t, db, "version", 1)
		}
		var after []models.Machine
		require.NoError(t, db.Unscoped().Order("id").Find(&after).Error)
		require.Equal(t, before, after)
	}
}

func TestFailedMigrationBlocksRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "failed.db")
	db := openDB(t, path)
	require.NoError(t, db.Exec("CREATE TABLE machines(id INTEGER PRIMARY KEY); INSERT INTO machines VALUES (42)").Error)
	version, dirty, err := database.Migrate(db, "up")
	require.Error(t, err)
	require.True(t, dirty)
	require.Equal(t, uint(1), version)
	reopened := openDB(t, path)
	version, dirty, err = database.Migrate(reopened, "version")
	require.NoError(t, err)
	require.True(t, dirty)
	require.Equal(t, uint(1), version)
	for _, action := range []string{"up", "down"} {
		_, _, err = database.Migrate(reopened, action)
		require.ErrorIs(t, err, migrate.ErrDirty{Version: 1})
	}
	var id int
	require.NoError(t, reopened.Raw("SELECT id FROM machines").Scan(&id).Error)
	require.Equal(t, 42, id)
}
