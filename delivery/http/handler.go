package http

import (
	"BillingEngineAmartha/global/helper"
	"encoding/json"
	"net/http"
	"time"

	"BillingEngineAmartha/delivery/http/exception"
	"BillingEngineAmartha/delivery/http/response"
	"BillingEngineAmartha/delivery/http/validation"
	"BillingEngineAmartha/domain"
	"BillingEngineAmartha/domain/dto"
	"BillingEngineAmartha/usecase"

	"github.com/go-chi/chi/v5"
)

// Handler holds HTTP handlers for the loan billing API.
type Handler struct {
	loanUC       *usecase.LoanUsecase
	tokenUC      *usecase.PaymentTokenUsecase
	errorHandler *exception.ErrorHandler
}

// NewHandler creates a new handler with loan usecase only (backward compatible)
func NewHandler(loanUC *usecase.LoanUsecase) *Handler {
	return &Handler{
		loanUC:       loanUC,
		errorHandler: exception.NewErrorHandler(),
	}
}

// NewHandlerWithToken creates a new handler with both loan and token usecases
func NewHandlerWithToken(loanUC *usecase.LoanUsecase, tokenUC *usecase.PaymentTokenUsecase) *Handler {
	return &Handler{
		loanUC:       loanUC,
		tokenUC:      tokenUC,
		errorHandler: exception.NewErrorHandler(),
	}
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	healthResp := dto.HealthCheckResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Service:   "BillingEngine",
		Version:   "1.0.0",
	}
	response.WriteSuccess(w, "service is healthy", healthResp)
}

// CreateLoan handles POST /loans
func (h *Handler) CreateLoan(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateLoanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate request using validation package
	startDate, err := validation.ValidateCreateLoanRequest(
		req.Principal,
		req.InterestRatePct,
		req.TenureWeeks,
		req.StartDate,
	)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	loan, err := h.loanUC.CreateLoan(domain.Money(req.Principal), int(req.InterestRatePct), req.TenureWeeks, startDate)
	if err != nil {
		h.errorHandler.HandleError(w, err)
		return
	}

	resp := toLoanResponse(loan)
	response.WriteCreated(w, "loan created successfully", resp)
}

// GetPaymentToken handles GET /loans/{loanID}/payment-token
// Returns a server-generated payment token for the next unpaid week
func (h *Handler) GetPaymentToken(w http.ResponseWriter, r *http.Request) {
	if h.tokenUC == nil {
		response.WriteError(w, http.StatusServiceUnavailable, "payment token service not available")
		return
	}

	loanID := chi.URLParam(r, "loanID")

	token, err := h.tokenUC.GeneratePaymentToken(r.Context(), loanID)
	if err != nil {
		h.errorHandler.HandleError(w, err)
		return
	}

	resp := dto.PaymentTokenResponse{
		Token:     token.Token,
		LoanID:    token.LoanID,
		Week:      token.Week,
		Amount:    token.Amount.Int64(),
		ExpiresAt: token.ExpiresAt,
		ExpiresIn: int(time.Until(token.ExpiresAt).Seconds()),
	}
	response.WriteSuccess(w, "payment token generated successfully", resp)
}

// MakePaymentWithToken handles POST /loans/{loanID}/payments (new flow with token)
func (h *Handler) MakePaymentWithToken(w http.ResponseWriter, r *http.Request) {
	if h.tokenUC == nil {
		response.WriteError(w, http.StatusServiceUnavailable, "payment token service not available")
		return
	}

	var req dto.MakePaymentWithTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Token == "" {
		response.WriteError(w, http.StatusBadRequest, "token is required")
		return
	}

	payment, err := h.tokenUC.MakePaymentWithToken(r.Context(), req.Token)
	if err != nil {
		h.errorHandler.HandleError(w, err)
		return
	}

	resp := dto.PaymentResponse{
		ID:             payment.ID,
		LoanID:         payment.LoanID,
		Amount:         payment.Amount.Int64(),
		Week:           payment.Week,
		PaidAt:         helper.FormatTime(payment.PaidAt),
		IdempotencyKey: payment.IdempotencyKey,
	}
	response.WriteCreated(w, "payment recorded successfully", resp)
}

// MakePayment handles POST /loans/{loanID}/payments (legacy flow with idempotency key)
// Deprecated: Use GetPaymentToken + MakePaymentWithToken instead
func (h *Handler) MakePayment(w http.ResponseWriter, r *http.Request) {
	loanID := chi.URLParam(r, "loanID")

	var req dto.MakePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate request using validation package
	if err := validation.ValidateMakePaymentRequest(req.Amount, req.IdempotencyKey); err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	payment, err := h.loanUC.MakePayment(loanID, domain.Money(req.Amount), req.IdempotencyKey)
	if err != nil {
		h.errorHandler.HandleError(w, err)
		return
	}

	resp := dto.PaymentResponse{
		ID:             payment.ID,
		LoanID:         payment.LoanID,
		Amount:         payment.Amount.Int64(),
		Week:           payment.Week,
		PaidAt:         helper.FormatTime(payment.PaidAt),
		IdempotencyKey: payment.IdempotencyKey,
	}
	response.WriteCreated(w, "payment recorded successfully", resp)
}

// GetOutstanding handles GET /loans/{loanID}/outstanding
func (h *Handler) GetOutstanding(w http.ResponseWriter, r *http.Request) {
	loanID := chi.URLParam(r, "loanID")

	outstanding, err := h.loanUC.GetOutstanding(loanID)
	if err != nil {
		h.errorHandler.HandleError(w, err)
		return
	}

	resp := dto.OutstandingResponse{
		LoanID:      loanID,
		Outstanding: outstanding.Int64(),
	}
	response.WriteSuccess(w, "outstanding amount retrieved successfully", resp)
}

// GetDelinquent handles GET /loans/{loanID}/delinquent
func (h *Handler) GetDelinquent(w http.ResponseWriter, r *http.Request) {
	loanID := chi.URLParam(r, "loanID")

	delinquent, err := h.loanUC.IsDelinquent(loanID)
	if err != nil {
		h.errorHandler.HandleError(w, err)
		return
	}

	resp := dto.DelinquentResponse{
		LoanID:       loanID,
		IsDelinquent: delinquent,
	}
	response.WriteSuccess(w, "delinquency status retrieved successfully", resp)
}

// --- Helpers ---

func toLoanResponse(loan *domain.Loan) dto.LoanResponse {
	schedule := make([]dto.ScheduleResponse, len(loan.Schedule))
	for i, s := range loan.Schedule {
		schedule[i] = dto.ScheduleResponse{
			Week:    s.Week,
			Amount:  s.Amount.Int64(),
			DueDate: helper.FormatTime(s.DueDate),
		}
	}
	return dto.LoanResponse{
		ID:                loan.ID,
		Principal:         loan.Principal.Int64(),
		InterestRatePct:   float64(loan.InterestRatePct),
		TenureWeeks:       loan.TenureWeeks,
		WeeklyInstallment: loan.WeeklyInstallment.Int64(),
		TotalRepayment:    loan.TotalRepayment.Int64(),
		Outstanding:       loan.Outstanding.Int64(),
		Status:            string(loan.Status),
		StartDate:         helper.FormatTime(loan.StartDate),
		Schedule:          schedule,
	}
}
