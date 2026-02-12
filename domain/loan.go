package domain

import (
	"crypto/rand"
	"fmt"
	"time"
)

// LoanStatus represents the current status of a loan.
type LoanStatus string

const (
	LoanStatusActive LoanStatus = "ACTIVE"
	LoanStatusClosed LoanStatus = "CLOSED"
)

// ScheduleEntry represents one week in the repayment schedule.
type ScheduleEntry struct {
	Week    int       `json:"week"`
	Amount  Money     `json:"amount"`
	DueDate time.Time `json:"due_date"`
}

// Payment represents a single payment against a loan.
type Payment struct {
	ID             string    `json:"id"`
	LoanID         string    `json:"loan_id"`
	Amount         Money     `json:"amount"`
	Week           int       `json:"week"`
	PaidAt         time.Time `json:"paid_at"`
	IdempotencyKey string    `json:"idempotency_key"`
}

// Loan is the aggregate root for the billing domain.
// All business rules are enforced here.
type Loan struct {
	ID                string          `json:"id"`
	Principal         Money           `json:"principal"`
	InterestRatePct   int             `json:"interest_rate_pct"` // whole percentage, e.g. 10 for 10%
	TenureWeeks       int             `json:"tenure_weeks"`
	WeeklyInstallment Money           `json:"weekly_installment"`
	TotalRepayment    Money           `json:"total_repayment"`
	Outstanding       Money           `json:"outstanding"` // cached value, updated on payment
	Schedule          []ScheduleEntry `json:"schedule"`
	Payments          []Payment       `json:"payments"`
	StartDate         time.Time       `json:"start_date"`
	Status            LoanStatus      `json:"status"`
	CreatedAt         time.Time       `json:"created_at"`
}

// NewLoan creates a new Loan aggregate with a generated immutable repayment schedule.
// Business rules:
//   - Interest is flat: interest = principal * ratePct / 100 (pure integer arithmetic)
//   - Total repayment must be evenly divisible by tenure weeks
//   - Schedule is generated at creation and never changes
//   - Outstanding is initialized to TotalRepayment
func NewLoan(principal Money, interestRatePct int, tenureWeeks int, startDate time.Time, clock Clock) (*Loan, error) {
	// Pure integer arithmetic — no floating point for money
	interest := Money(principal.Int64() * int64(interestRatePct) / 100)
	totalRepayment := principal.Add(interest)
	weeklyInstallment := Money(totalRepayment.Int64() / int64(tenureWeeks))

	// Ensure exact division — no rounding errors in financial calculations
	if weeklyInstallment.Multiply(int64(tenureWeeks)) != totalRepayment {
		return nil, ErrInvalidLoanTerms
	}

	loan := &Loan{
		ID:                generateID(),
		Principal:         principal,
		InterestRatePct:   interestRatePct,
		TenureWeeks:       tenureWeeks,
		WeeklyInstallment: weeklyInstallment,
		TotalRepayment:    totalRepayment,
		Outstanding:       totalRepayment,
		StartDate:         startDate,
		Status:            LoanStatusActive,
		CreatedAt:         clock.Now(),
		Payments:          []Payment{},
	}

	loan.Schedule = make([]ScheduleEntry, tenureWeeks)
	for i := 0; i < tenureWeeks; i++ {
		loan.Schedule[i] = ScheduleEntry{
			Week:    i + 1,
			Amount:  weeklyInstallment,
			DueDate: startDate.AddDate(0, 0, 7*(i+1)),
		}
	}

	return loan, nil
}

// MakePayment processes a payment against the loan.
// Business rules:
//   - Payment amount must exactly equal the weekly installment
//   - Payment is applied to the earliest unpaid week
//   - Idempotent: duplicate idempotency keys return existing payment
//   - Loan must be active (not fully paid)
//   - Updates cached Outstanding
func (l *Loan) MakePayment(amount Money, idempotencyKey string, paidAt time.Time) (*Payment, error) {
	// Idempotency check: if this key was already used, return existing payment
	for i := range l.Payments {
		if l.Payments[i].IdempotencyKey == idempotencyKey {
			return &l.Payments[i], nil
		}
	}

	if l.Status == LoanStatusClosed {
		return nil, ErrLoanAlreadyClosed
	}

	if amount != l.WeeklyInstallment {
		return nil, ErrInvalidPaymentAmount
	}

	// Find the earliest unpaid week
	paidWeeks := l.paidWeeksMap()
	unpaidWeek := 0
	for _, entry := range l.Schedule {
		if !paidWeeks[entry.Week] {
			unpaidWeek = entry.Week
			break
		}
	}

	if unpaidWeek == 0 {
		return nil, ErrNoOutstandingPayment
	}

	payment := Payment{
		ID:             generateID(),
		LoanID:         l.ID,
		Amount:         amount,
		Week:           unpaidWeek,
		PaidAt:         paidAt,
		IdempotencyKey: idempotencyKey,
	}

	l.Payments = append(l.Payments, payment)
	l.Outstanding = l.Outstanding.Sub(amount)

	// Close loan if fully paid
	if len(l.Payments) == l.TenureWeeks {
		l.Status = LoanStatusClosed
	}

	return &payment, nil
}

// GetOutstanding returns the cached outstanding amount.
// This is stored in DB for fast reads.
func (l *Loan) GetOutstanding() Money {
	return l.Outstanding
}

// RecomputeOutstanding recalculates outstanding from payment history.
// Used by the recalculation scheduler as a safety net for audit/recovery.
// Returns the recomputed value and updates the cached field.
func (l *Loan) RecomputeOutstanding() Money {
	var totalPaid Money
	for _, p := range l.Payments {
		totalPaid = totalPaid.Add(p.Amount)
	}
	recomputed := l.TotalRepayment.Sub(totalPaid)
	if recomputed < 0 {
		recomputed = 0
	}
	l.Outstanding = recomputed
	return recomputed
}

// IsDelinquent checks whether the borrower is delinquent as of the given week.
// Delinquency is a derived state (not stored). A borrower is delinquent if there
// are 2 or more consecutive unpaid weeks among all due weeks (week <= currentWeek).
//
// Recovery: once the borrower pays enough to break every streak of 2+ consecutive
// missed weeks, they are no longer delinquent.
func (l *Loan) IsDelinquent(currentWeek int) bool {
	if currentWeek < 2 {
		return false
	}

	paidWeeks := l.paidWeeksMap()

	maxWeek := currentWeek
	if maxWeek > l.TenureWeeks {
		maxWeek = l.TenureWeeks
	}

	consecutiveMissed := 0
	for week := 1; week <= maxWeek; week++ {
		if !paidWeeks[week] {
			consecutiveMissed++
			if consecutiveMissed >= 2 {
				return true
			}
		} else {
			consecutiveMissed = 0
		}
	}

	return false
}

// GetCurrentWeek returns the loan week number for the given point in time.
// Week 1 starts on the day after StartDate (the first 7-day period).
func (l *Loan) GetCurrentWeek(now time.Time) int {
	if now.Before(l.StartDate) {
		return 0
	}
	days := int(now.Sub(l.StartDate).Hours() / 24)
	return days/7 + 1
}

// paidWeeksMap returns a set of week numbers that have been paid.
func (l *Loan) paidWeeksMap() map[int]bool {
	paid := make(map[int]bool, len(l.Payments))
	for _, p := range l.Payments {
		paid[p.Week] = true
	}
	return paid
}

// PaidWeeksMap returns a set of week numbers that have been paid (public).
func (l *Loan) PaidWeeksMap() map[int]bool {
	return l.paidWeeksMap()
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
