package repository

import (
	"fmt"
	"unnamed-app-back/internal/common/config"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func NewDB(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	var driverName string

	switch cfg.Driver {
	case "sqlite", "":
		driverName = "sqlite"
	case "postgres":
		driverName = "pgx"
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driverName)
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
