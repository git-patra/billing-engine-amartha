package usecase

import (
	"context"
	"time"

	"BillingEngineAmartha/domain"
)

// PaymentTokenRepository defines the interface for payment token storage
type PaymentTokenRepository interface {
	Store(ctx context.Context, token *domain.PaymentToken) error
	Get(ctx context.Context, tokenID string) (*domain.PaymentToken, error)
	Delete(ctx context.Context, token *domain.PaymentToken) error
	HasActiveToken(ctx context.Context, loanID string) (bool, error)
	GetByLoanID(ctx context.Context, loanID string) (*domain.PaymentToken, error)
	StoreIfNotExists(ctx context.Context, token *domain.PaymentToken) (bool, error)
}

// PaymentTokenUsecase handles payment token operations
type PaymentTokenUsecase struct {
	loanRepo  domain.LoanRepository
	tokenRepo PaymentTokenRepository
	clock     domain.Clock
}

// NewPaymentTokenUsecase creates a new payment token usecase
func NewPaymentTokenUsecase(
	loanRepo domain.LoanRepository,
	tokenRepo PaymentTokenRepository,
	clock domain.Clock,
) *PaymentTokenUsecase {
	return &PaymentTokenUsecase{
		loanRepo:  loanRepo,
		tokenRepo: tokenRepo,
		clock:     clock,
	}
}

// GeneratePaymentToken creates a new payment token for a loan
// Only one active token per loan is allowed
func (u *PaymentTokenUsecase) GeneratePaymentToken(ctx context.Context, loanID string) (*domain.PaymentToken, error) {
	// Get the loan
	loan, err := u.loanRepo.FindByID(loanID)
	if err != nil {
		return nil, err
	}

	// Check if active token already exists
	existingToken, err := u.tokenRepo.GetByLoanID(ctx, loanID)
	if err == nil && existingToken != nil {
		// Return existing token if not expired
		if !existingToken.IsExpired(u.clock.Now()) {
			return existingToken, nil
		}
	}

	// Generate new token
	token, err := domain.GeneratePaymentToken(loan, u.clock)
	if err != nil {
		return nil, err
	}

	// Try to store atomically (only if no active token exists)
	stored, err := u.tokenRepo.StoreIfNotExists(ctx, token)
	if err != nil {
		return nil, err
	}

	if !stored {
		// Another token was created concurrently, fetch it
		return u.tokenRepo.GetByLoanID(ctx, loanID)
	}

	return token, nil
}

// MakePaymentWithToken processes a payment using a server-generated token
func (u *PaymentTokenUsecase) MakePaymentWithToken(ctx context.Context, tokenID string) (*domain.Payment, error) {
	// Get and validate token
	token, err := u.tokenRepo.Get(ctx, tokenID)
	if err != nil {
		// Token not found - could be already used, expired, or invalid
		// Try to check if payment was already made with this token
		return u.handleTokenNotFound(tokenID)
	}

	// Check expiration
	if token.IsExpired(u.clock.Now()) {
		// Before returning expired error, check if payment was already made
		loan, loanErr := u.loanRepo.FindByID(token.LoanID)
		if loanErr == nil {
			// Check if payment with this token already exists
			for _, p := range loan.Payments {
				if p.IdempotencyKey == tokenID {
					// Payment was already made with this token
					_ = u.tokenRepo.Delete(ctx, token)
					return nil, domain.ErrWeekAlreadyPaid
				}
			}
		}
		_ = u.tokenRepo.Delete(ctx, token)
		return nil, domain.ErrPaymentTokenExpired
	}

	// Get the loan
	loan, err := u.loanRepo.FindByID(token.LoanID)
	if err != nil {
		return nil, err
	}

	// Verify the week is still unpaid (could have been paid by another process)
	paidWeeks := loan.PaidWeeksMap()
	if paidWeeks[token.Week] {
		// Week already paid, delete token and return error
		_ = u.tokenRepo.Delete(ctx, token)
		return nil, domain.ErrWeekAlreadyPaid
	}

	// Make the payment using token as idempotency key
	payment, err := loan.MakePayment(token.Amount, token.Token, u.clock.Now())
	if err != nil {
		return nil, err
	}

	// Save the loan
	if err := u.loanRepo.Save(loan); err != nil {
		return nil, err
	}

	// Delete the used token
	_ = u.tokenRepo.Delete(ctx, token)

	return payment, nil
}

// handleTokenNotFound checks if payment was already made when token is not found
func (u *PaymentTokenUsecase) handleTokenNotFound(tokenID string) (*domain.Payment, error) {
	// Try to extract loanID from token format
	loanID, parseErr := domain.ParseTokenLoanID(tokenID)
	if parseErr != nil {
		// Invalid token format, can't determine if payment was made
		return nil, domain.ErrPaymentTokenNotFound
	}

	// Get the loan to check if payment was already made
	loan, loanErr := u.loanRepo.FindByID(loanID)
	if loanErr != nil {
		// Loan not found, return token not found
		return nil, domain.ErrPaymentTokenNotFound
	}

	// Check if any payment was made with this token (idempotency key)
	for _, p := range loan.Payments {
		if p.IdempotencyKey == tokenID {
			// Payment was already made with this token!
			// Return specific error so user knows payment succeeded
			return nil, domain.ErrWeekAlreadyPaid
		}
	}

	// Token not found and no payment with this token exists
	return nil, domain.ErrPaymentTokenNotFound
}

// GetActiveToken returns the active payment token for a loan (if any)
func (u *PaymentTokenUsecase) GetActiveToken(ctx context.Context, loanID string) (*domain.PaymentToken, error) {
	token, err := u.tokenRepo.GetByLoanID(ctx, loanID)
	if err != nil {
		return nil, err
	}

	if token.IsExpired(u.clock.Now()) {
		_ = u.tokenRepo.Delete(ctx, token)
		return nil, domain.ErrPaymentTokenExpired
	}

	return token, nil
}

// SetClock allows injecting a custom clock (used for testing)
func (u *PaymentTokenUsecase) SetClock(fn func() time.Time) {
	u.clock = clockFunc(fn)
}
