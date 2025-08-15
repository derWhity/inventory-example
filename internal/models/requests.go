package models

type AssignmentRequest struct {
	EmployeeAbbreviation string `json:"employee" binding:"required,alpha,len=3|len=0"`
}
