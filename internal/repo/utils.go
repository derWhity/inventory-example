package repo

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migratedb "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/sirupsen/logrus"
)

const migrationsTableName = "migrations"

// performMigration is a helper function to migrate the database up to its most recent version
func performMigration(db *sql.DB, source string) error {
	if source == "" {
		logrus.Info("Skipping database migrations")
		return nil
	}
	logrus.Info("Running database migrations...")
	drv, err := migratedb.WithInstance(
		db,
		&migratedb.Config{
			MigrationsTable: migrationsTableName,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create migration driver instance: %w", err)
	}
	migrator, err := migrate.NewWithDatabaseInstance(
		source,
		"sqlite3", drv,
	)
	if err != nil {
		return fmt.Errorf("failed to create database migrator: %w", err)
	}
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	logrus.Info("Migrations done")
	return nil
}
