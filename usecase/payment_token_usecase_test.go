package usecase_test

import (
	"context"
	"testing"
	"time"

	"BillingEngineAmartha/domain"
	memory "BillingEngineAmartha/infrastructure/repository/memory"
	"BillingEngineAmartha/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockPaymentTokenRepository is a simple in-memory implementation for testing
type MockPaymentTokenRepository struct {
	tokens map[string]*domain.PaymentToken
	loans  map[string]string // loanID -> tokenID
}

func NewMockPaymentTokenRepository() *MockPaymentTokenRepository {
	return &MockPaymentTokenRepository{
		tokens: make(map[string]*domain.PaymentToken),
		loans:  make(map[string]string),
	}
}

func (r *MockPaymentTokenRepository) Store(ctx context.Context, token *domain.PaymentToken) error {
	r.tokens[token.Token] = token
	r.loans[token.LoanID] = token.Token
	return nil
}

func (r *MockPaymentTokenRepository) Get(ctx context.Context, tokenID string) (*domain.PaymentToken, error) {
	token, ok := r.tokens[tokenID]
	if !ok {
		return nil, domain.ErrPaymentTokenNotFound
	}
	return token, nil
}

func (r *MockPaymentTokenRepository) Delete(ctx context.Context, token *domain.PaymentToken) error {
	delete(r.tokens, token.Token)
	delete(r.loans, token.LoanID)
	return nil
}

func (r *MockPaymentTokenRepository) HasActiveToken(ctx context.Context, loanID string) (bool, error) {
	_, ok := r.loans[loanID]
	return ok, nil
}

func (r *MockPaymentTokenRepository) GetByLoanID(ctx context.Context, loanID string) (*domain.PaymentToken, error) {
	tokenID, ok := r.loans[loanID]
	if !ok {
		return nil, domain.ErrPaymentTokenNotFound
	}
	return r.Get(ctx, tokenID)
}

func (r *MockPaymentTokenRepository) StoreIfNotExists(ctx context.Context, token *domain.PaymentToken) (bool, error) {
	if _, exists := r.loans[token.LoanID]; exists {
		return false, nil
	}
	return true, r.Store(ctx, token)
}

func TestMakePaymentWithToken_Success(t *testing.T) {
	// Setup
	loanRepo := memory.NewLoanRepository()
	tokenRepo := NewMockPaymentTokenRepository()
	clock := domain.SystemClock{}

	loanUC := usecase.NewLoanUsecase(loanRepo, clock)
	tokenUC := usecase.NewPaymentTokenUsecase(loanRepo, tokenRepo, clock)

	// Create a loan
	startDate := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	loan, err := loanUC.CreateLoan(1100000, 10, 11, startDate)
	require.NoError(t, err)

	// Get payment token
	ctx := context.Background()
	token, err := tokenUC.GeneratePaymentToken(ctx, loan.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, token.Week)
	assert.Equal(t, domain.Money(110000), token.Amount)

	// Make payment with token
	payment, err := tokenUC.MakePaymentWithToken(ctx, token.Token)
	require.NoError(t, err)
	assert.Equal(t, 1, payment.Week)
	assert.Equal(t, domain.Money(110000), payment.Amount)
}

func TestMakePaymentWithToken_TokenNotFound_PaymentAlreadyMade(t *testing.T) {
	// Setup
	loanRepo := memory.NewLoanRepository()
	tokenRepo := NewMockPaymentTokenRepository()
	clock := domain.SystemClock{}

	loanUC := usecase.NewLoanUsecase(loanRepo, clock)
	tokenUC := usecase.NewPaymentTokenUsecase(loanRepo, tokenRepo, clock)

	// Create a loan
	startDate := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	loan, err := loanUC.CreateLoan(1100000, 10, 11, startDate)
	require.NoError(t, err)

	// Get payment token
	ctx := context.Background()
	token, err := tokenUC.GeneratePaymentToken(ctx, loan.ID)
	require.NoError(t, err)
	tokenID := token.Token

	// Make payment with token (first time - success)
	_, err = tokenUC.MakePaymentWithToken(ctx, tokenID)
	require.NoError(t, err)

	// Try to make payment again with same token (should return ErrWeekAlreadyPaid, not ErrPaymentTokenNotFound)
	_, err = tokenUC.MakePaymentWithToken(ctx, tokenID)
	assert.ErrorIs(t, err, domain.ErrWeekAlreadyPaid)
	assert.Contains(t, err.Error(), "payment has already been processed")
}

func TestMakePaymentWithToken_InvalidToken(t *testing.T) {
	// Setup
	loanRepo := memory.NewLoanRepository()
	tokenRepo := NewMockPaymentTokenRepository()
	clock := domain.SystemClock{}

	tokenUC := usecase.NewPaymentTokenUsecase(loanRepo, tokenRepo, clock)

	// Try to use completely invalid token
	ctx := context.Background()
	_, err := tokenUC.MakePaymentWithToken(ctx, "invalid-token-format")
	assert.ErrorIs(t, err, domain.ErrPaymentTokenNotFound)
}

func TestMakePaymentWithToken_TokenExpired_PaymentNotMade(t *testing.T) {
	// Setup
	loanRepo := memory.NewLoanRepository()
	tokenRepo := NewMockPaymentTokenRepository()

	// Use a fixed clock that we can manipulate
	now := time.Date(2026, 2, 12, 10, 0, 0, 0, time.UTC)
	mockClock := &mockClock{now: now}

	loanUC := usecase.NewLoanUsecase(loanRepo, mockClock)
	tokenUC := usecase.NewPaymentTokenUsecase(loanRepo, tokenRepo, mockClock)

	// Create a loan
	startDate := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	loan, err := loanUC.CreateLoan(1100000, 10, 11, startDate)
	require.NoError(t, err)

	// Get payment token
	ctx := context.Background()
	token, err := tokenUC.GeneratePaymentToken(ctx, loan.ID)
	require.NoError(t, err)

	// Advance time past token expiry (6 minutes later)
	mockClock.now = now.Add(6 * time.Minute)

	// Try to use expired token (payment not made, should return expired error)
	_, err = tokenUC.MakePaymentWithToken(ctx, token.Token)
	assert.ErrorIs(t, err, domain.ErrPaymentTokenExpired)
}

func TestParseTokenLoanID(t *testing.T) {
	tests := []struct {
		name       string
		tokenID    string
		wantLoanID string
		wantErr    bool
	}{
		{
			name:       "valid token",
			tokenID:    "pt_loan-abc123_1234567890abcdef",
			wantLoanID: "loan-abc123",
			wantErr:    false,
		},
		{
			name:       "valid token with underscores in loanID",
			tokenID:    "pt_loan_abc_123_1234567890abcdef",
			wantLoanID: "loan_abc_123",
			wantErr:    false,
		},
		{
			name:    "invalid prefix",
			tokenID: "xx_loan-abc123_1234567890abcdef",
			wantErr: true,
		},
		{
			name:    "missing random part",
			tokenID: "pt_loan-abc123",
			wantErr: true,
		},
		{
			name:    "empty token",
			tokenID: "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loanID, err := domain.ParseTokenLoanID(tc.tokenID)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.wantLoanID, loanID)
			}
		})
	}
}

// mockClock is a test clock that can be manipulated
type mockClock struct {
	now time.Time
}

func (c *mockClock) Now() time.Time {
	return c.now
}
