package dto

// --- Payment Requests ---

type MakePaymentRequest struct {
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotency_key"`
}

// --- Payment Responses ---

type PaymentResponse struct {
	ID             string `json:"id"`
	LoanID         string `json:"loan_id"`
	Amount         int64  `json:"amount"`
	Week           int    `json:"week"`
	PaidAt         string `json:"paid_at"`
	IdempotencyKey string `json:"idempotency_key"`
}
