package models

import (
	"net"
)

type Computer struct {
	// Mac address of the computer, doubling as unique identifier
	MacAddress           MacAddress `json:"macAddress" db:"mac_address" binding:"required"`
	Name                 string     `json:"name" db:"name" binding:"required"`
	IPAddress            net.IP     `json:"ipAddress" db:"ip_address" binding:"required" validate:"ip"`
	EmployeeAbbreviation string     `json:"employeeAbbreviation" db:"employee_abbreviation" validate:"alpha,len=3|len=0"`
	Description          string     `json:"description" db:"description"`
}
