package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"BillingEngineAmartha/domain"
)

const (
	paymentTokenPrefix = "payment_token:"
	loanTokenPrefix    = "loan_token:"
)

// PaymentTokenRepository handles payment token storage in Redis
type PaymentTokenRepository struct {
	client *Client
}

// NewPaymentTokenRepository creates a new payment token repository
func NewPaymentTokenRepository(client *Client) *PaymentTokenRepository {
	return &PaymentTokenRepository{client: client}
}

// Store saves a payment token to Redis
func (r *PaymentTokenRepository) Store(ctx context.Context, token *domain.PaymentToken) error {
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	// Calculate remaining TTL
	ttl := time.Until(token.ExpiresAt)
	if ttl <= 0 {
		return domain.ErrPaymentTokenExpired
	}

	// Store token by token ID
	tokenKey := paymentTokenPrefix + token.Token
	if err := r.client.Set(ctx, tokenKey, data, ttl); err != nil {
		return err
	}

	// Also store reference by loan ID (to check if loan has active token)
	loanKey := loanTokenPrefix + token.LoanID
	if err := r.client.Set(ctx, loanKey, token.Token, ttl); err != nil {
		// Rollback token key
		_ = r.client.Del(ctx, tokenKey)
		return err
	}

	return nil
}

// Get retrieves a payment token from Redis
func (r *PaymentTokenRepository) Get(ctx context.Context, tokenID string) (*domain.PaymentToken, error) {
	key := paymentTokenPrefix + tokenID
	data, err := r.client.Get(ctx, key)
	if err != nil {
		return nil, domain.ErrPaymentTokenNotFound
	}

	var token domain.PaymentToken
	if err := json.Unmarshal([]byte(data), &token); err != nil {
		return nil, err
	}

	return &token, nil
}

// Delete removes a payment token from Redis (after successful payment)
func (r *PaymentTokenRepository) Delete(ctx context.Context, token *domain.PaymentToken) error {
	tokenKey := paymentTokenPrefix + token.Token
	loanKey := loanTokenPrefix + token.LoanID

	if err := r.client.Del(ctx, tokenKey, loanKey); err != nil {
		return err
	}

	return nil
}

// HasActiveToken checks if a loan already has an active payment token
func (r *PaymentTokenRepository) HasActiveToken(ctx context.Context, loanID string) (bool, error) {
	key := loanTokenPrefix + loanID
	return r.client.Exists(ctx, key)
}

// GetByLoanID retrieves the active payment token for a loan
func (r *PaymentTokenRepository) GetByLoanID(ctx context.Context, loanID string) (*domain.PaymentToken, error) {
	loanKey := loanTokenPrefix + loanID
	tokenID, err := r.client.Get(ctx, loanKey)
	if err != nil {
		return nil, domain.ErrPaymentTokenNotFound
	}

	return r.Get(ctx, tokenID)
}

// StoreIfNotExists stores a token only if no active token exists for the loan
// Returns true if stored, false if token already exists
func (r *PaymentTokenRepository) StoreIfNotExists(ctx context.Context, token *domain.PaymentToken) (bool, error) {
	data, err := json.Marshal(token)
	if err != nil {
		return false, err
	}

	ttl := time.Until(token.ExpiresAt)
	if ttl <= 0 {
		return false, domain.ErrPaymentTokenExpired
	}

	// Try to set loan token reference atomically
	loanKey := loanTokenPrefix + token.LoanID
	ok, err := r.client.SetNX(ctx, loanKey, token.Token, ttl)
	if err != nil {
		return false, err
	}

	if !ok {
		// Token already exists for this loan
		return false, nil
	}

	// Store the actual token data
	tokenKey := paymentTokenPrefix + token.Token
	if err := r.client.Set(ctx, tokenKey, data, ttl); err != nil {
		// Rollback loan key
		_ = r.client.Del(ctx, loanKey)
		return false, err
	}

	return true, nil
}

// GenerateTokenKey generates a Redis key for a payment token
func GenerateTokenKey(tokenID string) string {
	return fmt.Sprintf("%s%s", paymentTokenPrefix, tokenID)
}
