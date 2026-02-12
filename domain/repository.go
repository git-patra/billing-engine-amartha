package domain

// LoanRepository defines the persistence contract for Loan aggregates.
type LoanRepository interface {
	Save(loan *Loan) error
	FindByID(id string) (*Loan, error)
	FindActiveLoans() ([]*Loan, error)
}
