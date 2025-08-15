package repo

import (
	"fmt"

	"github.com/derWhity/inventory-example/internal/models"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ./mock/repo.go --fake-name Repo . Repo
type Repo interface {
	// CreateComputer creates a new computer instance
	CreateComputer(newComputerData *models.Computer) error
	// GetComputerByMAC loads the computer having the given MAC address
	GetComputerByMAC(macAddress models.MacAddress) (*models.Computer, error)
	// ListComputers lists the computers in the database, optionally filtered by employee abbreviation
	//
	// Setting the abbreviation to nil will return all computers. Setting it to any string will only return the
	// computers that are assigned to the employee having the given abbreviation (or unassigned computers for "").
	ListComputers(employeeAbbreviation *string) ([]*models.Computer, error)
	// UpdateComputer updates the computer with the given MAC address with data provided
	UpdateComputer(macAddress models.MacAddress, newComputerData *models.Computer) error
	// DeleteComputer removes the computer with the given MAC address from the database
	DeleteComputer(macAddress models.MacAddress) error
	// AssignComputer assigns the computer with the given mac address to the employee identified by its abbreviation
	// Assigning "" abbreviation removes the employee-computer assignment
	// Returns the number of changed rows to signify if a change has been done
	AssignComputer(macAddress models.MacAddress, employeeAbbreviation string) (int, error)
	// GetNumAssignedComputers returns the number of computers assigned to a given employee abbreviation
	//
	// Using an empty string will return the number of unassigned computers
	GetNumAssignedComputers(employeeAbbreviation string) (uint, error)
}

// ErrNotExist is returned by the repo if the requested entity does not exist on an operation
//
// Any operation that returns the entity or a list of entities will just return nil or an empty list instead
var ErrNotExist = fmt.Errorf("the entity does not exist")
