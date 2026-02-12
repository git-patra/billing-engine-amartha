package dto

import "time"

// --- Payment Token Requests ---

// No request body needed for GET /loans/{loanID}/payment-token

// --- Payment Token Responses ---

type PaymentTokenResponse struct {
	Token     string    `json:"token"`
	LoanID    string    `json:"loan_id"`
	Week      int       `json:"week"`
	Amount    int64     `json:"amount"`
	ExpiresAt time.Time `json:"expires_at"`
	ExpiresIn int       `json:"expires_in_seconds"`
}

// --- Updated Payment Request (using token) ---

type MakePaymentWithTokenRequest struct {
	Token string `json:"token"`
}
