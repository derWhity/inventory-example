package repo

import (
	"fmt"

	"github.com/derWhity/inventory-example/internal/models"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

const migrationsTableName = "migrations"

type SQLiteRepo struct {
	db *sqlx.DB
}

// NewSQLiteRepo creates a new repository instance based on a SQLite database.
// It automatically performs a database migration when a migration source is passed.
func NewSQLiteRepo(connectionString, migrationSource string) (*SQLiteRepo, error) {
	db, err := sqlx.Connect("sqlite3", connectionString)
	if err != nil {
		return nil, err
	}
	if err = performMigration(db.DB, migrationSource); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}
	return &SQLiteRepo{db: db}, nil
}

func (repo *SQLiteRepo) CreateComputer(newComputerData *models.Computer) error {
	return fmt.Errorf("not yet implemented")
}

func (repo *SQLiteRepo) GetComputerByMAC(macAddress string) (*models.Computer, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (repo *SQLiteRepo) ListComputers(employeeAbbreviation string) ([]*models.Computer, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (repo *SQLiteRepo) UpdateComputer(macAddress string, newComputerData *models.Computer) error {
	return fmt.Errorf("not yet implemented")
}

func (repo *SQLiteRepo) DeleteComputer(macAddress string) error {
	return fmt.Errorf("not yet implemented")
}

func (repo *SQLiteRepo) AssignComputer(macAddress string, employeeAbbreviation *string) error {
	return fmt.Errorf("not yet implemented")
}
