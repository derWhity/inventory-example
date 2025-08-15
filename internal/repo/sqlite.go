package repo

import (
	"database/sql"
	"fmt"

	"github.com/derWhity/inventory-example/internal/models"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

const (
	migrationsTableName = "migrations"

	queryCreateComputer = `INSERT INTO 
    computers (mac_address, name, ip_address, employee_abbreviation, description) 
VALUES (?, ?, ?, ?, ?)`

	queryBaseGetComputer = `SELECT
	mac_address, name, ip_address, employee_abbreviation, description
FROM computers`

	queryUpdateComputer = `UPDATE computers SET
	mac_address = ?, name = ?, ip_address = ?, employee_abbreviation = ?, description = ?
WHERE mac_address = ?`

	queryDeleteComputer = `DELETE FROM computers WHERE mac_address = ?`

	queryAssignEmployee = `UPDATE COMPUTERS SET employee_abbreviation = ? WHERE mac_address = ?`
)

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
	_, err := repo.db.Exec(queryCreateComputer,
		newComputerData.MacAddress,
		newComputerData.Name,
		newComputerData.IPAddress,
		newComputerData.EmployeeAbbreviation,
		newComputerData.Description)
	return err
}

func (repo *SQLiteRepo) GetComputerByMAC(macAddress models.MacAddress) (*models.Computer, error) {
	var result = models.Computer{}
	query := queryBaseGetComputer + " WHERE mac_address=?"
	if err := repo.db.Get(&result, query, macAddress); err != nil {
		return nil, fmt.Errorf("failed to get computer by mac address: %w", err)
	}
	return &result, nil
}

func (repo *SQLiteRepo) ListComputers(employeeAbbreviation *string) ([]*models.Computer, error) {
	query := queryBaseGetComputer
	params := make([]interface{}, 1)
	if employeeAbbreviation != nil {
		params = append(params, *employeeAbbreviation)
		query += "WHERE employee_abbreviation=?"
	}
	var result []*models.Computer
	if err := repo.db.Select(&result, query, params...); err != nil {
		return nil, fmt.Errorf("failed to get computer list: %w", err)
	}
	return result, nil
}

func (repo *SQLiteRepo) UpdateComputer(macAddress models.MacAddress, newComputerData *models.Computer) error {
	result, err := repo.db.Exec(queryUpdateComputer,
		newComputerData.MacAddress,
		newComputerData.Name,
		newComputerData.IPAddress,
		newComputerData.EmployeeAbbreviation,
		newComputerData.Description,
		macAddress)
	if err != nil {
		return fmt.Errorf("failed to update computer with MAC address '%s': %w", macAddress, err)
	}
	return handleUnchangedData(result)
}

func (repo *SQLiteRepo) DeleteComputer(macAddress models.MacAddress) error {
	result, err := repo.db.Exec(queryDeleteComputer, macAddress)
	if err != nil {
		return fmt.Errorf("failed to delete computer: %w", err)
	}
	return handleUnchangedData(result)
}

func (repo *SQLiteRepo) AssignComputer(macAddress models.MacAddress, employeeAbbreviation string) error {
	result, err := repo.db.Exec(queryAssignEmployee, employeeAbbreviation, macAddress)
	if err != nil {
		return fmt.Errorf("failed to assign computer: %w", err)
	}
	return handleUnchangedData(result)
}

func handleUnchangedData(result sql.Result) error {
	if num, err := result.RowsAffected(); err != nil {
		if num == 0 {
			return ErrNotExist
		}
	} else {
		return fmt.Errorf("failed to check for updated rows: %w", err)
	}
	return nil
}
