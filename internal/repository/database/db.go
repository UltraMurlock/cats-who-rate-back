package database

import (
	"fmt"
	"slices"
	"unnamed-app-back/internal/common/config"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func NewDB(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	var driverName string

	switch cfg.Driver {
	case "sqlite", "":
		driverName = "sqlite"
	case "postgres":
		driverName = "pgx"
	}

	db, err := sqlx.Open(driverName, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return db, nil
}

func validateConfig(c config.DatabaseConfig) error {
	if !slices.Contains([]string{"", "sqlite", "postgres"}, c.Driver) {
		return fmt.Errorf("config: unsupported database driver")
	}

	return nil
}
