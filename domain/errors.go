package domain

import "errors"

var (
	ErrLoanNotFound         = errors.New("loan not found")
	ErrLoanAlreadyClosed    = errors.New("loan is already fully paid")
	ErrInvalidPaymentAmount = errors.New("payment amount must equal weekly installment")
	ErrNoOutstandingPayment = errors.New("no outstanding weeks to pay")
	ErrInvalidLoanTerms     = errors.New("total repayment must be evenly divisible by tenure weeks")

	// Payment token errors
	ErrPaymentTokenNotFound = errors.New("payment token not found or expired")
	ErrPaymentTokenExpired  = errors.New("payment token has expired")
	ErrPaymentTokenMismatch = errors.New("payment token does not match loan or week")
	ErrPaymentTokenUsed     = errors.New("payment token has already been used")
	ErrWeekAlreadyPaid      = errors.New("payment has already been processed for this week")
	ErrPaymentTokenExists   = errors.New("active payment token already exists for this loan")
)
