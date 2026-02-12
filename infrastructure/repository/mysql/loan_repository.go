package mysql

import (
	"database/sql"
	"fmt"

	"BillingEngineAmartha/domain"

	_ "github.com/go-sql-driver/mysql"
)

// LoanRepository is a MySQL implementation of domain.LoanRepository.
type LoanRepository struct {
	db *sql.DB
}

func NewLoanRepository(db *sql.DB) *LoanRepository {
	return &LoanRepository{db: db}
}

// Save persists a Loan aggregate (loan + schedule + payments) in a single transaction.
// Schedule entries use INSERT IGNORE (immutable after creation).
// Payments use INSERT IGNORE (each has a unique ID).
func (r *LoanRepository) Save(loan *domain.Loan) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Upsert loan
	_, err = tx.Exec(`
		INSERT INTO loans (id, principal, interest_rate_pct, tenure_weeks, weekly_installment, total_repayment, outstanding, start_date, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE status = VALUES(status), outstanding = VALUES(outstanding)`,
		loan.ID, loan.Principal, loan.InterestRatePct, loan.TenureWeeks,
		loan.WeeklyInstallment, loan.TotalRepayment, loan.Outstanding, loan.StartDate, string(loan.Status), loan.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("upsert loan: %w", err)
	}

	// Insert schedule entries (immutable, INSERT IGNORE)
	for _, s := range loan.Schedule {
		_, err = tx.Exec(`
			INSERT IGNORE INTO repayment_schedules (loan_id, week, amount, due_date)
			VALUES (?, ?, ?, ?)`,
			loan.ID, s.Week, s.Amount, s.DueDate,
		)
		if err != nil {
			return fmt.Errorf("insert schedule week %d: %w", s.Week, err)
		}
	}

	// Insert payments (INSERT IGNORE by unique ID)
	for _, p := range loan.Payments {
		_, err = tx.Exec(`
			INSERT IGNORE INTO payments (id, loan_id, amount, week, paid_at, idempotency_key)
			VALUES (?, ?, ?, ?, ?, ?)`,
			p.ID, p.LoanID, p.Amount, p.Week, p.PaidAt, p.IdempotencyKey,
		)
		if err != nil {
			return fmt.Errorf("insert payment %s: %w", p.ID, err)
		}
	}

	return tx.Commit()
}

// FindByID loads a full Loan aggregate (loan + schedule + payments) from MySQL.
func (r *LoanRepository) FindByID(id string) (*domain.Loan, error) {
	loan := &domain.Loan{}
	var status string

	err := r.db.QueryRow(`
		SELECT id, principal, interest_rate_pct, tenure_weeks, weekly_installment,
		       total_repayment, outstanding, start_date, status, created_at
		FROM loans WHERE id = ?`, id,
	).Scan(
		&loan.ID, &loan.Principal, &loan.InterestRatePct, &loan.TenureWeeks,
		&loan.WeeklyInstallment, &loan.TotalRepayment, &loan.Outstanding, &loan.StartDate,
		&status, &loan.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrLoanNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query loan: %w", err)
	}
	loan.Status = domain.LoanStatus(status)

	// Load schedule
	schedRows, err := r.db.Query(`
		SELECT week, amount, due_date
		FROM repayment_schedules WHERE loan_id = ? ORDER BY week`, id,
	)
	if err != nil {
		return nil, fmt.Errorf("query schedule: %w", err)
	}
	defer schedRows.Close()

	for schedRows.Next() {
		var s domain.ScheduleEntry
		if err := schedRows.Scan(&s.Week, &s.Amount, &s.DueDate); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		loan.Schedule = append(loan.Schedule, s)
	}
	if err := schedRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schedule: %w", err)
	}

	// Load payments
	payRows, err := r.db.Query(`
		SELECT id, loan_id, amount, week, paid_at, idempotency_key
		FROM payments WHERE loan_id = ? ORDER BY week`, id,
	)
	if err != nil {
		return nil, fmt.Errorf("query payments: %w", err)
	}
	defer payRows.Close()

	for payRows.Next() {
		var p domain.Payment
		if err := payRows.Scan(&p.ID, &p.LoanID, &p.Amount, &p.Week, &p.PaidAt, &p.IdempotencyKey); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		loan.Payments = append(loan.Payments, p)
	}
	if err := payRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}

	if loan.Payments == nil {
		loan.Payments = []domain.Payment{}
	}

	return loan, nil
}

// FindActiveLoans loads all loans with ACTIVE status.
func (r *LoanRepository) FindActiveLoans() ([]*domain.Loan, error) {
	rows, err := r.db.Query(`SELECT id FROM loans WHERE status = 'ACTIVE'`)
	if err != nil {
		return nil, fmt.Errorf("query active loans: %w", err)
	}
	defer rows.Close()

	var loans []*domain.Loan
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan loan id: %w", err)
		}
		loan, err := r.FindByID(id)
		if err != nil {
			return nil, fmt.Errorf("load loan %s: %w", id, err)
		}
		loans = append(loans, loan)
	}
	return loans, rows.Err()
}
