package memory

import (
	"sync"

	"BillingEngineAmartha/domain"
)

// LoanRepository is a thread-safe in-memory implementation of domain.LoanRepository.
// Uses sync.RWMutex to allow concurrent reads while serializing writes.
type LoanRepository struct {
	mu    sync.RWMutex
	loans map[string]*domain.Loan
}

func NewLoanRepository() *LoanRepository {
	return &LoanRepository{
		loans: make(map[string]*domain.Loan),
	}
}

func (r *LoanRepository) Save(loan *domain.Loan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.loans[loan.ID] = loan
	return nil
}

func (r *LoanRepository) FindByID(id string) (*domain.Loan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	loan, ok := r.loans[id]
	if !ok {
		return nil, domain.ErrLoanNotFound
	}
	return loan, nil
}

func (r *LoanRepository) FindActiveLoans() ([]*domain.Loan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var active []*domain.Loan
	for _, loan := range r.loans {
		if loan.Status == domain.LoanStatusActive {
			active = append(active, loan)
		}
	}
	return active, nil
}
