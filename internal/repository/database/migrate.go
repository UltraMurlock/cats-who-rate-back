package database

import (
	"embed"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

//go:embed migrations/sqlite/*.sql
var sqliteMigrationsFS embed.FS

//go:embed migrations/postgres/*.sql
var postgresMigrationsFS embed.FS

func Migrate(db *sqlx.DB, driverType string) error {
	var (
		sourceFS embed.FS
		path     string
		driver   database.Driver
		dbName   string
		err      error
	)

	switch driverType {
	case "sqlite", "":
		sourceFS = sqliteMigrationsFS
		path = "migrations/sqlite"
		dbName = "sqlite"
		driver, err = sqlite.WithInstance(db.DB, &sqlite.Config{})
	case "postgres":
		sourceFS = postgresMigrationsFS
		path = "migrations/postgres"
		dbName = "postgres"
		driver, err = postgres.WithInstance(db.DB, &postgres.Config{})
	default:
		return fmt.Errorf("unsupported database driver: %s", driverType)
	}

	if err != nil {
		return fmt.Errorf("create database driver: %w", err)
	}

	source, err := iofs.New(sourceFS, path)
	if err != nil {
		return fmt.Errorf("create iofs source: %w", err)
	}

	migrator, err := migrate.NewWithInstance("iofs", source, dbName, driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}
