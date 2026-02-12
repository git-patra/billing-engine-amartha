package exception_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"BillingEngineAmartha/delivery/http/exception"
	"BillingEngineAmartha/domain"

	"github.com/stretchr/testify/assert"
)

func TestErrorHandler_HandleError(t *testing.T) {
	eh := exception.NewErrorHandler()

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"loan not found", domain.ErrLoanNotFound, http.StatusNotFound},
		{"invalid loan terms", domain.ErrInvalidLoanTerms, http.StatusBadRequest},
		{"invalid payment amount", domain.ErrInvalidPaymentAmount, http.StatusBadRequest},
		{"loan already closed", domain.ErrLoanAlreadyClosed, http.StatusBadRequest},
		{"no outstanding payment", domain.ErrNoOutstandingPayment, http.StatusBadRequest},
		{"unknown error", assert.AnError, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			eh.HandleError(w, tc.err)
			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}
