package dto

// --- Loan Requests ---

type CreateLoanRequest struct {
	Principal       int64   `json:"principal"`
	InterestRatePct float64 `json:"interest_rate_pct"`
	TenureWeeks     int     `json:"tenure_weeks"`
	StartDate       string  `json:"start_date"` // RFC3339 date
}

// --- Loan Responses ---

type LoanResponse struct {
	ID                string             `json:"id"`
	Principal         int64              `json:"principal"`
	InterestRatePct   float64            `json:"interest_rate_pct"`
	TenureWeeks       int                `json:"tenure_weeks"`
	WeeklyInstallment int64              `json:"weekly_installment"`
	TotalRepayment    int64              `json:"total_repayment"`
	Outstanding       int64              `json:"outstanding"`
	Status            string             `json:"status"`
	StartDate         string             `json:"start_date"`
	Schedule          []ScheduleResponse `json:"schedule"`
}

type ScheduleResponse struct {
	Week    int    `json:"week"`
	Amount  int64  `json:"amount"`
	DueDate string `json:"due_date"`
}

type OutstandingResponse struct {
	LoanID      string `json:"loan_id"`
	Outstanding int64  `json:"outstanding"`
}

type DelinquentResponse struct {
	LoanID       string `json:"loan_id"`
	IsDelinquent bool   `json:"is_delinquent"`
}
