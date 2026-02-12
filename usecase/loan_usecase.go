package usecase

import (
	"time"

	"BillingEngineAmartha/domain"
)

// LoanUsecase provides application-level operations for loans.
type LoanUsecase struct {
	repo  domain.LoanRepository
	clock domain.Clock
}

func NewLoanUsecase(repo domain.LoanRepository, clock domain.Clock) *LoanUsecase {
	return &LoanUsecase{
		repo:  repo,
		clock: clock,
	}
}

// SetClock allows injecting a custom clock (used for testing).
func (u *LoanUsecase) SetClock(fn func() time.Time) {
	u.clock = clockFunc(fn)
}

// CreateLoan creates a new loan with the given parameters.
func (u *LoanUsecase) CreateLoan(principal domain.Money, interestRatePct int, tenureWeeks int, startDate time.Time) (*domain.Loan, error) {
	loan, err := domain.NewLoan(principal, interestRatePct, tenureWeeks, startDate, u.clock)
	if err != nil {
		return nil, err
	}
	if err := u.repo.Save(loan); err != nil {
		return nil, err
	}
	return loan, nil
}

// MakePayment processes a payment for a loan.
func (u *LoanUsecase) MakePayment(loanID string, amount domain.Money, idempotencyKey string) (*domain.Payment, error) {
	loan, err := u.repo.FindByID(loanID)
	if err != nil {
		return nil, err
	}

	payment, err := loan.MakePayment(amount, idempotencyKey, u.clock.Now())
	if err != nil {
		return nil, err
	}

	if err := u.repo.Save(loan); err != nil {
		return nil, err
	}

	return payment, nil
}

// GetOutstanding returns the cached outstanding amount for a loan.
func (u *LoanUsecase) GetOutstanding(loanID string) (domain.Money, error) {
	loan, err := u.repo.FindByID(loanID)
	if err != nil {
		return 0, err
	}
	return loan.GetOutstanding(), nil
}

// IsDelinquent checks whether the borrower is currently delinquent.
func (u *LoanUsecase) IsDelinquent(loanID string) (bool, error) {
	loan, err := u.repo.FindByID(loanID)
	if err != nil {
		return false, err
	}
	currentWeek := loan.GetCurrentWeek(u.clock.Now())
	return loan.IsDelinquent(currentWeek), nil
}

// clockFunc adapts a func() time.Time to domain.Clock interface.
type clockFunc func() time.Time

func (f clockFunc) Now() time.Time { return f() }
