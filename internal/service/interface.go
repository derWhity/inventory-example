package service

import "github.com/derWhity/inventory-example/internal/models"

//go:generate go tool counterfeiter -generate

// Computer defines the computer service that performs the business logic for all operations that have to do with
// computers in this application.
//
//counterfeiter:generate -o ./mock/computer.go --fake-name Computer . Computer
type Computer interface {
	// Create creates a new computer instance
	Create(newComputerData *models.Computer) error
	// GetByMAC loads the computer having the given MAC address
	GetByMAC(macAddress models.MacAddress) (*models.Computer, error)
	// List lists the computers in the database, optionally filtered by employee abbreviation
	//
	// Setting the abbreviation to nil will return all computers. Setting it to any string will only return the
	// computers that are assigned to the employee having the given abbreviation (or unassigned computers for "").
	List(employeeAbbreviation *string) ([]*models.Computer, error)
	// Update updates the computer with the given MAC address with data provided
	Update(macAddress models.MacAddress, newComputerData *models.Computer) error
	// Delete removes the computer with the given MAC address from the database
	Delete(macAddress models.MacAddress) error
	// AssignToEmployee assigns the computer with the given mac address to the employee identified by its abbreviation
	// Assigning "" abbreviation removes the employee-computer assignment
	AssignToEmployee(macAddress models.MacAddress, employeeAbbreviation string) error
}

// The Notification service is used to send notifications to administrators
//
//counterfeiter:generate -o ./mock/notification.go --fake-name Notification . Notification
type Notification interface {
	// Send sends out a notification broadcast message to all administrators
	Send(level, employeeAbbreviation, message string) error
}
