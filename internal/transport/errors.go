package transport

import "github.com/gin-gonic/gin"

const (
	// TypeNotFound is the error type signalling that a searched entity was not available and thus not found
	TypeNotFound = "ENTITY_NOT_FOUND"
	// TypeOperationFailed is the error type for service operations going wrong
	TypeOperationFailed = "OPERATION_FAILED"
	// TypeConflict is the error type for trying to create an already existing entity
	TypeConflict = "CONFLICT"
	// TypeValidationFailed is the error type for invalid input data
	TypeValidationFailed = "VALIDATION_FAILED"
)

type ErrorResponse struct {
	Message string                 `json:"error"`
	Type    string                 `json:"type,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// newErrorResponse is a shortcut for creating an error response based on an error object
func newErrorResponse(errorType, message string, err error) *ErrorResponse {
	res := &ErrorResponse{
		Type:    errorType,
		Message: message,
	}
	if err != nil {
		res.Details = gin.H{
			"error": err.Error(),
		}
	}
	return res
}
