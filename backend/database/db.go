package database

import (
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Open(path string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(path), &gorm.Config{TranslateError: true})
}

// Migrate borrows the application's pool. Closing the SQLite migration
// driver would also close the pool used by GORM.
func Migrate(db *gorm.DB, action string) (version uint, dirty bool, err error) {
	pool, err := db.DB()
	if err != nil {
		return 0, false, err
	}
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return 0, false, err
	}
	defer source.Close()
	driver, err := sqlite3.WithInstance(pool, &sqlite3.Config{})
	if err != nil {
		return 0, false, err
	}
	m, err := migrate.NewWithInstance("iofs", source, "sqlite3", driver)
	if err != nil {
		return 0, false, err
	}

	version, dirty, err = m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		version, err = 0, nil
	}
	if err != nil || action == "version" {
		return
	}
	if dirty {
		return version, true, migrate.ErrDirty{Version: int(version)}
	}

	switch action {
	case "up":
		err = m.Up()
	case "down":
		if version <= 1 {
			return version, false, errors.New("cannot roll back the machines baseline")
		}
		err = m.Steps(-1)
	default:
		return version, false, fmt.Errorf("unknown migration action %q", action)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		v, d, readErr := m.Version()
		return v, d, errors.Join(err, readErr)
	}
	return m.Version()
}
