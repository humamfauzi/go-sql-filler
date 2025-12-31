package errors

import (
	"fmt"
)

// ErrorType represents different categories of errors
type ErrorType string

const (
	ErrorTypeConnection    ErrorType = "CONNECTION_ERROR"
	ErrorTypeSchema        ErrorType = "SCHEMA_ERROR"
	ErrorTypeValidation    ErrorType = "VALIDATION_ERROR"
	ErrorTypeGeneration    ErrorType = "GENERATION_ERROR"
	ErrorTypeConstraint    ErrorType = "CONSTRAINT_ERROR"
	ErrorTypeTransaction   ErrorType = "TRANSACTION_ERROR"
	ErrorTypeConfiguration ErrorType = "CONFIGURATION_ERROR"
	ErrorTypeFileSystem    ErrorType = "FILESYSTEM_ERROR"
)

// FillerError is a custom error type with additional context
type FillerError struct {
	Type    ErrorType
	Message string
	Cause   error
	Context map[string]interface{}
}

// Error implements the error interface
func (e *FillerError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Type, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

// Unwrap returns the underlying error
func (e *FillerError) Unwrap() error {
	return e.Cause
}

// AddContext adds context information to the error
func (e *FillerError) AddContext(key string, value interface{}) *FillerError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// NewError creates a new FillerError
func NewError(errType ErrorType, message string, cause error) *FillerError {
	return &FillerError{
		Type:    errType,
		Message: message,
		Cause:   cause,
		Context: make(map[string]interface{}),
	}
}

// Connection errors
func NewConnectionError(message string, cause error) *FillerError {
	return NewError(ErrorTypeConnection, message, cause)
}

// Schema errors
func NewSchemaError(message string, cause error) *FillerError {
	return NewError(ErrorTypeSchema, message, cause)
}

// Validation errors
func NewValidationError(message string, cause error) *FillerError {
	return NewError(ErrorTypeValidation, message, cause)
}

// Generation errors
func NewGenerationError(message string, cause error) *FillerError {
	return NewError(ErrorTypeGeneration, message, cause)
}

// Constraint errors
func NewConstraintError(message string, cause error) *FillerError {
	return NewError(ErrorTypeConstraint, message, cause)
}

// Transaction errors
func NewTransactionError(message string, cause error) *FillerError {
	return NewError(ErrorTypeTransaction, message, cause)
}

// Configuration errors
func NewConfigurationError(message string, cause error) *FillerError {
	return NewError(ErrorTypeConfiguration, message, cause)
}

// Filesystem errors
func NewFileSystemError(message string, cause error) *FillerError {
	return NewError(ErrorTypeFileSystem, message, cause)
}
