package http

import (
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes registers all loan-related routes on the given chi router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// Health check endpoint
	r.Get("/health", h.HealthCheck)

	// Loan endpoints
	r.Post("/loans", h.CreateLoan)

	// Payment token endpoints
	r.Get("/loans/{loanID}/payment-token", h.GetPaymentToken)

	// Payment endpoints
	// New flow: POST with token from /payment-token
	// Legacy flow: POST with idempotency_key (deprecated)
	r.Post("/loans/{loanID}/payments", h.MakePayment)
	r.Post("/loans/payments", h.MakePaymentWithToken) // New endpoint for token-based payment

	// Query endpoints
	r.Get("/loans/{loanID}/outstanding", h.GetOutstanding)
	r.Get("/loans/{loanID}/delinquent", h.GetDelinquent)
}
