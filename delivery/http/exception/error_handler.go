package exception

import (
	"errors"
	"net/http"

	"BillingEngineAmartha/delivery/http/response"
	"BillingEngineAmartha/domain"
)

// ErrorHandler handles domain errors and maps them to HTTP status codes
type ErrorHandler struct{}

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{}
}

// HandleError maps domain errors to appropriate HTTP responses
func (eh *ErrorHandler) HandleError(w http.ResponseWriter, err error) {
	statusCode, message := eh.mapErrorToHTTP(err)
	response.WriteError(w, statusCode, message)
}

// mapErrorToHTTP maps domain errors to HTTP status codes and messages
func (eh *ErrorHandler) mapErrorToHTTP(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrLoanNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, domain.ErrInvalidLoanTerms):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrInvalidPaymentAmount):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrLoanAlreadyClosed):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrNoOutstandingPayment):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrPaymentTokenNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, domain.ErrPaymentTokenExpired):
		return http.StatusGone, err.Error()
	case errors.Is(err, domain.ErrPaymentTokenMismatch):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrPaymentTokenUsed):
		return http.StatusConflict, err.Error()
	case errors.Is(err, domain.ErrWeekAlreadyPaid):
		return http.StatusConflict, err.Error()
	case errors.Is(err, domain.ErrPaymentTokenExists):
		return http.StatusConflict, err.Error()
	default:
		return http.StatusInternalServerError, "internal error"
	}
}

// IsNotFoundError checks if the error is a not found error
func (eh *ErrorHandler) IsNotFoundError(err error) bool {
	return errors.Is(err, domain.ErrLoanNotFound)
}

// IsBadRequestError checks if the error is a bad request error
func (eh *ErrorHandler) IsBadRequestError(err error) bool {
	return errors.Is(err, domain.ErrInvalidLoanTerms) ||
		errors.Is(err, domain.ErrInvalidPaymentAmount) ||
		errors.Is(err, domain.ErrLoanAlreadyClosed) ||
		errors.Is(err, domain.ErrNoOutstandingPayment)
}
