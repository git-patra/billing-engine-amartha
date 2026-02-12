package usecase

import (
	"fmt"
	"log"

	"BillingEngineAmartha/domain"
)

// RecalculationResult holds the result for a single loan recalculation.
type RecalculationResult struct {
	LoanID          string
	CachedValue     domain.Money
	RecomputedValue domain.Money
	Mismatch        bool
}

// RecalculationUsecase is a safety-net usecase that recomputes outstanding
// from payment history and detects/fixes mismatches with the cached value.
// Designed to be triggered by a scheduler (cron) or manual API call.
type RecalculationUsecase struct {
	repo domain.LoanRepository
}

func NewRecalculationUsecase(repo domain.LoanRepository) *RecalculationUsecase {
	return &RecalculationUsecase{repo: repo}
}

// RecalculateAll loads all active loans, recomputes outstanding, and fixes mismatches.
func (u *RecalculationUsecase) RecalculateAll() ([]RecalculationResult, error) {
	loans, err := u.repo.FindActiveLoans()
	if err != nil {
		return nil, fmt.Errorf("find active loans: %w", err)
	}

	var results []RecalculationResult
	for _, loan := range loans {
		result := u.recalculate(loan)
		results = append(results, result)

		if result.Mismatch {
			log.Printf("[RECALC] MISMATCH loan=%s cached=%d recomputed=%d — fixed",
				result.LoanID, result.CachedValue, result.RecomputedValue)
			if err := u.repo.Save(loan); err != nil {
				return results, fmt.Errorf("save loan %s: %w", loan.ID, err)
			}
		}
	}

	return results, nil
}

// RecalculateByID recomputes outstanding for a single loan.
func (u *RecalculationUsecase) RecalculateByID(loanID string) (*RecalculationResult, error) {
	loan, err := u.repo.FindByID(loanID)
	if err != nil {
		return nil, err
	}

	result := u.recalculate(loan)
	if result.Mismatch {
		if err := u.repo.Save(loan); err != nil {
			return nil, fmt.Errorf("save loan %s: %w", loan.ID, err)
		}
	}

	return &result, nil
}

func (u *RecalculationUsecase) recalculate(loan *domain.Loan) RecalculationResult {
	cached := loan.GetOutstanding()
	recomputed := loan.RecomputeOutstanding()

	return RecalculationResult{
		LoanID:          loan.ID,
		CachedValue:     cached,
		RecomputedValue: recomputed,
		Mismatch:        cached != recomputed,
	}
}
