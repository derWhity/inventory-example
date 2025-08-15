package models

import "net"

type Computer struct {
	// Mac address of the computer, doubling as unique identifier
	MacAddress           string `json:"macAddress"`
	Name                 string `json:"name"`
	IPAddress            net.IP `json:"ipAddress"`
	EmployeeAbbreviation string `json:"employeeAbbreviation"`
	Description          string `json:"description"`
}
