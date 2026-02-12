package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PaymentToken represents a server-generated token for payment
type PaymentToken struct {
	Token     string    `json:"token"`
	LoanID    string    `json:"loan_id"`
	Week      int       `json:"week"`
	Amount    Money     `json:"amount"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// PaymentTokenTTL is the time-to-live for payment tokens (5 minutes)
const PaymentTokenTTL = 5 * time.Minute

// GeneratePaymentToken creates a new payment token for a loan
func GeneratePaymentToken(loan *Loan, clock Clock) (*PaymentToken, error) {
	if loan.Status == LoanStatusClosed {
		return nil, ErrLoanAlreadyClosed
	}

	// Find the earliest unpaid week
	paidWeeks := loan.paidWeeksMap()
	unpaidWeek := 0
	for _, entry := range loan.Schedule {
		if !paidWeeks[entry.Week] {
			unpaidWeek = entry.Week
			break
		}
	}

	if unpaidWeek == 0 {
		return nil, ErrNoOutstandingPayment
	}

	now := clock.Now()
	token := &PaymentToken{
		Token:     generateSecureToken(loan.ID),
		LoanID:    loan.ID,
		Week:      unpaidWeek,
		Amount:    loan.WeeklyInstallment,
		ExpiresAt: now.Add(PaymentTokenTTL),
		CreatedAt: now,
	}

	return token, nil
}

// IsExpired checks if the token has expired
func (t *PaymentToken) IsExpired(now time.Time) bool {
	return now.After(t.ExpiresAt)
}

// generateSecureToken generates a cryptographically secure token with embedded loanID
// Format: pt_{loanID}_{randomHex}
func generateSecureToken(loanID string) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("pt_%s_%s", loanID, hex.EncodeToString(b))
}

// ParseTokenLoanID extracts the loanID from a token string
// Token format: pt_{loanID}_{randomHex}
func ParseTokenLoanID(tokenID string) (string, error) {
	if !strings.HasPrefix(tokenID, "pt_") {
		return "", errors.New("invalid token format")
	}

	// Remove "pt_" prefix and find the last "_" which separates loanID from random part
	withoutPrefix := strings.TrimPrefix(tokenID, "pt_")
	lastUnderscore := strings.LastIndex(withoutPrefix, "_")
	if lastUnderscore == -1 {
		return "", errors.New("invalid token format")
	}

	loanID := withoutPrefix[:lastUnderscore]
	if loanID == "" {
		return "", errors.New("invalid token format: empty loanID")
	}

	return loanID, nil
}
