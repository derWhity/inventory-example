package repo

import "github.com/derWhity/inventory-example/internal/models"

type Repo interface {
	// CreateComputer creates a new computer instance
	CreateComputer(newComputerData *models.Computer) error
	// GetComputerByMAC loads the computer having the given MAC address
	GetComputerByMAC(macAddress string) (*models.Computer, error)
	// ListComputers lists the computers in the database, optionally filtered by employee abbreviation
	ListComputers(employeeAbbreviation string) ([]*models.Computer, error)
	// UpdateComputer updates the computer with the given MAC address with data provided
	UpdateComputer(macAddress string, newComputerData *models.Computer) error
	// DeleteComputer removes the computer with the given MAC address from the database
	DeleteComputer(macAddress string) error
	// AssignComputer assigns the computer with the given mac address to the employee identified by its abbreviation
	// Assigning a nil abbreviation removes the employee-computer assignment
	AssignComputer(macAddress string, employeeAbbreviation *string) error
}
