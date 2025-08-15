package models

type AssignmentRequest struct {
	EmployeeAbbreviation string `json:"employee" binding:"omitempty,len=3,alpha"`
}
