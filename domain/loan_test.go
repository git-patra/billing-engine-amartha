package domain_test

import (
	"fmt"
	"testing"
	"time"

	"BillingEngineAmartha/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	defaultPrincipal   = domain.Money(5_000_000)
	defaultInterest    = 10
	defaultTenure      = 50
	defaultInstallment = domain.Money(110_000)
	defaultTotal       = domain.Money(5_500_000)
	startDate          = time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	testClock          = domain.FixedClock{Time: startDate}
)

func newTestLoan(t *testing.T) *domain.Loan {
	t.Helper()
	loan, err := domain.NewLoan(defaultPrincipal, defaultInterest, defaultTenure, startDate, testClock)
	require.NoError(t, err)
	return loan
}

func TestNewLoan(t *testing.T) {
	tests := []struct {
		name        string
		principal   domain.Money
		rate        int
		tenure      int
		wantErr     error
		wantTotal   domain.Money
		wantWeekly  domain.Money
		wantEntries int
	}{
		{
			name:        "standard loan 5M/10%/50w",
			principal:   5_000_000,
			rate:        10,
			tenure:      50,
			wantTotal:   5_500_000,
			wantWeekly:  110_000,
			wantEntries: 50,
		},
		{
			name:      "indivisible total rejected",
			principal: 1_000_000,
			rate:      10,
			tenure:    3, // 1,100,000 / 3 not exact
			wantErr:   domain.ErrInvalidLoanTerms,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loan, err := domain.NewLoan(tc.principal, tc.rate, tc.tenure, startDate, testClock)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantTotal, loan.TotalRepayment)
			assert.Equal(t, tc.wantWeekly, loan.WeeklyInstallment)
			assert.Equal(t, tc.wantTotal, loan.Outstanding)
			assert.Len(t, loan.Schedule, tc.wantEntries)
			assert.Equal(t, domain.LoanStatusActive, loan.Status)
			assert.Equal(t, startDate, loan.CreatedAt) // uses injected clock

			for i, entry := range loan.Schedule {
				assert.Equal(t, i+1, entry.Week)
				assert.Equal(t, tc.wantWeekly, entry.Amount)
			}
		})
	}
}

func TestMakePayment(t *testing.T) {
	tests := []struct {
		name           string
		amount         domain.Money
		idempotencyKey string
		prePay         int
		wantErr        error
		wantWeek       int
	}{
		{
			name:           "first payment applies to week 1",
			amount:         110_000,
			idempotencyKey: "pay-1",
			wantWeek:       1,
		},
		{
			name:           "wrong amount rejected",
			amount:         100_000,
			idempotencyKey: "pay-bad",
			wantErr:        domain.ErrInvalidPaymentAmount,
		},
		{
			name:           "overpayment rejected",
			amount:         120_000,
			idempotencyKey: "pay-over",
			wantErr:        domain.ErrInvalidPaymentAmount,
		},
		{
			name:           "payment applies to earliest unpaid week",
			amount:         110_000,
			idempotencyKey: "pay-3",
			prePay:         2,
			wantWeek:       3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loan := newTestLoan(t)
			now := startDate.AddDate(0, 0, 7)

			for i := 0; i < tc.prePay; i++ {
				_, err := loan.MakePayment(defaultInstallment, generateKey(i), now)
				require.NoError(t, err)
			}

			payment, err := loan.MakePayment(tc.amount, tc.idempotencyKey, now)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantWeek, payment.Week)
			assert.Equal(t, tc.amount, payment.Amount)
		})
	}
}

func TestMakePayment_Idempotency(t *testing.T) {
	loan := newTestLoan(t)
	now := startDate.AddDate(0, 0, 7)

	p1, err := loan.MakePayment(defaultInstallment, "idem-key", now)
	require.NoError(t, err)

	// Same idempotency key returns same payment, does not create a new one
	p2, err := loan.MakePayment(defaultInstallment, "idem-key", now)
	require.NoError(t, err)
	assert.Equal(t, p1.ID, p2.ID)
	assert.Equal(t, p1.Week, p2.Week)
	assert.Len(t, loan.Payments, 1)

	// Outstanding should only have been decremented once
	assert.Equal(t, defaultTotal-defaultInstallment, loan.GetOutstanding())
}

func TestMakePayment_FullyPaidLoan(t *testing.T) {
	loan := newTestLoan(t)
	now := startDate.AddDate(0, 0, 7)

	for i := 0; i < defaultTenure; i++ {
		_, err := loan.MakePayment(defaultInstallment, generateKey(i), now)
		require.NoError(t, err)
	}

	assert.Equal(t, domain.LoanStatusClosed, loan.Status)
	assert.Equal(t, domain.Money(0), loan.GetOutstanding())

	_, err := loan.MakePayment(defaultInstallment, "extra-pay", now)
	assert.ErrorIs(t, err, domain.ErrLoanAlreadyClosed)
}

func TestGetOutstanding_Cached(t *testing.T) {
	tests := []struct {
		name            string
		paymentsMade    int
		wantOutstanding domain.Money
	}{
		{"no payments", 0, 5_500_000},
		{"one payment", 1, 5_390_000},
		{"half paid", 25, 2_750_000},
		{"fully paid", 50, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loan := newTestLoan(t)
			now := startDate.AddDate(0, 0, 7)

			for i := 0; i < tc.paymentsMade; i++ {
				_, err := loan.MakePayment(defaultInstallment, generateKey(i), now)
				require.NoError(t, err)
			}

			assert.Equal(t, tc.wantOutstanding, loan.GetOutstanding())
		})
	}
}

func TestRecomputeOutstanding(t *testing.T) {
	loan := newTestLoan(t)
	now := startDate.AddDate(0, 0, 7)

	// Make 3 payments
	for i := 0; i < 3; i++ {
		_, err := loan.MakePayment(defaultInstallment, generateKey(i), now)
		require.NoError(t, err)
	}

	// Tamper with cached value to simulate mismatch
	loan.Outstanding = domain.Money(9_999_999)

	// Recompute should fix it
	recomputed := loan.RecomputeOutstanding()
	expected := defaultTotal - defaultInstallment*3
	assert.Equal(t, expected, recomputed)
	assert.Equal(t, expected, loan.GetOutstanding())
}

func TestIsDelinquent(t *testing.T) {
	tests := []struct {
		name        string
		paidWeeks   []int
		currentWeek int
		want        bool
	}{
		{"week 1 — cannot be delinquent", nil, 1, false},
		{"week 2, paid week 1 — not delinquent", []int{1}, 2, false},
		{"week 3, paid nothing — delinquent", nil, 3, true},
		{"week 3, paid week 1 only — delinquent", []int{1}, 3, true},
		{"week 4, paid weeks 1,2 — delinquent", []int{1, 2}, 4, true},
		{"week 5, paid weeks 1,2,3 — delinquent", []int{1, 2, 3}, 5, true},
		{"recovery: catches up to 1 missed", []int{1, 2, 3, 4}, 5, false},
		{"week 10, all paid — not delinquent", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 10, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loan := newTestLoan(t)
			now := startDate.AddDate(0, 0, 7)

			for i := 0; i < len(tc.paidWeeks); i++ {
				_, err := loan.MakePayment(defaultInstallment, generateKey(i), now)
				require.NoError(t, err)
			}

			assert.Equal(t, tc.want, loan.IsDelinquent(tc.currentWeek))
		})
	}
}

func TestGetCurrentWeek(t *testing.T) {
	loan := newTestLoan(t)

	tests := []struct {
		name string
		now  time.Time
		want int
	}{
		{"before start", startDate.AddDate(0, 0, -1), 0},
		{"day 0 (start date)", startDate, 1},
		{"day 6", startDate.AddDate(0, 0, 6), 1},
		{"day 7", startDate.AddDate(0, 0, 7), 2},
		{"day 14", startDate.AddDate(0, 0, 14), 3},
		{"day 349 (week 50)", startDate.AddDate(0, 0, 349), 50},
		{"day 350 (week 51 — beyond tenure)", startDate.AddDate(0, 0, 350), 51},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, loan.GetCurrentWeek(tc.now))
		})
	}
}

func TestOutstandingNeverNegative(t *testing.T) {
	loan := newTestLoan(t)
	now := startDate.AddDate(0, 0, 7)

	for i := 0; i < defaultTenure; i++ {
		_, err := loan.MakePayment(defaultInstallment, generateKey(i), now)
		require.NoError(t, err)
	}
	assert.Equal(t, domain.Money(0), loan.GetOutstanding())
}

func generateKey(i int) string {
	return fmt.Sprintf("key-%d", i)
}
