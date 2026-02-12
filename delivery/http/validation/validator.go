package validation

import (
	"errors"
	"time"
)

// ValidationError represents a validation error with an HTTP-friendly message
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// NewValidationError creates a new validation error
func NewValidationError(message string) error {
	return &ValidationError{Message: message}
}

// ValidateCreateLoanRequest validates the create loan request
func ValidateCreateLoanRequest(principal int64, interestRatePct float64, tenureWeeks int, startDateStr string) (time.Time, error) {
	if principal <= 0 {
		return time.Time{}, NewValidationError("principal must be positive")
	}

	if interestRatePct < 0 {
		return time.Time{}, NewValidationError("interest rate must be non-negative")
	}

	if tenureWeeks <= 0 {
		return time.Time{}, NewValidationError("tenure_weeks must be positive")
	}

	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		return time.Time{}, NewValidationError("start_date must be in RFC3339 format")
	}

	return startDate, nil
}

// ValidateMakePaymentRequest validates the make payment request
func ValidateMakePaymentRequest(amount int64, idempotencyKey string) error {
	if amount <= 0 {
		return NewValidationError("amount must be positive")
	}

	if idempotencyKey == "" {
		return NewValidationError("idempotency_key is required")
	}

	return nil
}

// IsValidationError checks if an error is a validation error
func IsValidationError(err error) bool {
	var validationErr *ValidationError
	return errors.As(err, &validationErr)
}
