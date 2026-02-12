package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	delivery "BillingEngineAmartha/delivery/http"
	"BillingEngineAmartha/delivery/http/response"
	"BillingEngineAmartha/domain"
	"BillingEngineAmartha/domain/dto"
	memory "BillingEngineAmartha/infrastructure/repository/memory"
	"BillingEngineAmartha/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRouter() (chi.Router, *usecase.LoanUsecase) {
	repo := memory.NewLoanRepository()
	uc := usecase.NewLoanUsecase(repo, domain.SystemClock{})
	handler := delivery.NewHandler(uc)

	r := chi.NewRouter()
	handler.RegisterRoutes(r)
	return r, uc
}

func TestHandler_HealthCheck(t *testing.T) {
	r, _ := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var baseResp response.BaseResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&baseResp))

	assert.Equal(t, 200, baseResp.StatusCode)
	assert.Equal(t, "service is healthy", baseResp.Message)

	// Convert data to HealthCheckResponse
	dataBytes, _ := json.Marshal(baseResp.Data)
	var resp dto.HealthCheckResponse
	require.NoError(t, json.Unmarshal(dataBytes, &resp))

	assert.Equal(t, "healthy", resp.Status)
	assert.Equal(t, "BillingEngine", resp.Service)
	assert.NotZero(t, resp.Timestamp)
}

func createLoanViaAPI(t *testing.T, r chi.Router) dto.LoanResponse {
	t.Helper()
	body := `{
		"principal": 5000000,
		"interest_rate_pct": 10.0,
		"tenure_weeks": 50,
		"start_date": "2025-01-06T00:00:00Z"
	}`
	req := httptest.NewRequest(http.MethodPost, "/loans", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var baseResp response.BaseResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&baseResp))

	// Convert data to LoanResponse
	dataBytes, _ := json.Marshal(baseResp.Data)
	var resp dto.LoanResponse
	require.NoError(t, json.Unmarshal(dataBytes, &resp))
	return resp
}

func TestHandler_CreateLoan(t *testing.T) {
	r, _ := setupRouter()
	resp := createLoanViaAPI(t, r)

	assert.Equal(t, int64(5_500_000), resp.TotalRepayment)
	assert.Equal(t, int64(110_000), resp.WeeklyInstallment)
	assert.Len(t, resp.Schedule, 50)
	assert.Equal(t, "ACTIVE", resp.Status)
}

func TestHandler_CreateLoan_BadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"missing principal", `{"principal":0,"interest_rate_pct":10,"tenure_weeks":50,"start_date":"2025-01-06T00:00:00Z"}`},
		{"negative principal", `{"principal":-1,"interest_rate_pct":10,"tenure_weeks":50,"start_date":"2025-01-06T00:00:00Z"}`},
		{"bad date", `{"principal":5000000,"interest_rate_pct":10,"tenure_weeks":50,"start_date":"not-a-date"}`},
		{"invalid json", `{bad`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := setupRouter()
			req := httptest.NewRequest(http.MethodPost, "/loans", bytes.NewBufferString(tc.body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestHandler_MakePayment(t *testing.T) {
	r, _ := setupRouter()
	loan := createLoanViaAPI(t, r)

	body := `{"amount": 110000, "idempotency_key": "pay-1"}`
	req := httptest.NewRequest(http.MethodPost, "/loans/"+loan.ID+"/payments", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var baseResp response.BaseResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&baseResp))

	dataBytes, _ := json.Marshal(baseResp.Data)
	var resp dto.PaymentResponse
	require.NoError(t, json.Unmarshal(dataBytes, &resp))
	assert.Equal(t, 1, resp.Week)
	assert.Equal(t, int64(110_000), resp.Amount)
}

func TestHandler_MakePayment_WrongAmount(t *testing.T) {
	r, _ := setupRouter()
	loan := createLoanViaAPI(t, r)

	body := `{"amount": 100000, "idempotency_key": "pay-bad"}`
	req := httptest.NewRequest(http.MethodPost, "/loans/"+loan.ID+"/payments", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_MakePayment_NotFound(t *testing.T) {
	r, _ := setupRouter()

	body := `{"amount": 110000, "idempotency_key": "pay-1"}`
	req := httptest.NewRequest(http.MethodPost, "/loans/nonexistent/payments", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandler_MakePayment_MissingIdempotencyKey(t *testing.T) {
	r, _ := setupRouter()
	loan := createLoanViaAPI(t, r)

	body := `{"amount": 110000}`
	req := httptest.NewRequest(http.MethodPost, "/loans/"+loan.ID+"/payments", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_GetOutstanding(t *testing.T) {
	r, _ := setupRouter()
	loan := createLoanViaAPI(t, r)

	req := httptest.NewRequest(http.MethodGet, "/loans/"+loan.ID+"/outstanding", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var baseResp response.BaseResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&baseResp))

	dataBytes, _ := json.Marshal(baseResp.Data)
	var resp dto.OutstandingResponse
	require.NoError(t, json.Unmarshal(dataBytes, &resp))
	assert.Equal(t, int64(5_500_000), resp.Outstanding)
}

func TestHandler_GetOutstanding_AfterPayment(t *testing.T) {
	r, _ := setupRouter()
	loan := createLoanViaAPI(t, r)

	// Make one payment
	payBody := `{"amount": 110000, "idempotency_key": "pay-1"}`
	payReq := httptest.NewRequest(http.MethodPost, "/loans/"+loan.ID+"/payments", bytes.NewBufferString(payBody))
	payW := httptest.NewRecorder()
	r.ServeHTTP(payW, payReq)
	require.Equal(t, http.StatusCreated, payW.Code)

	// Check outstanding
	req := httptest.NewRequest(http.MethodGet, "/loans/"+loan.ID+"/outstanding", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var baseResp response.BaseResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&baseResp))

	dataBytes, _ := json.Marshal(baseResp.Data)
	var resp dto.OutstandingResponse
	require.NoError(t, json.Unmarshal(dataBytes, &resp))
	assert.Equal(t, int64(5_390_000), resp.Outstanding)
}

func TestHandler_GetDelinquent(t *testing.T) {
	r, uc := setupRouter()

	// Fix clock to week 3 (no payments → delinquent)
	start := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	uc.SetClock(func() time.Time { return start.AddDate(0, 0, 14) })

	loan := createLoanViaAPI(t, r)

	req := httptest.NewRequest(http.MethodGet, "/loans/"+loan.ID+"/delinquent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var baseResp response.BaseResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&baseResp))

	dataBytes, _ := json.Marshal(baseResp.Data)
	var resp dto.DelinquentResponse
	require.NoError(t, json.Unmarshal(dataBytes, &resp))
	assert.True(t, resp.IsDelinquent)
}

func TestHandler_GetDelinquent_NotFound(t *testing.T) {
	r, _ := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/loans/nonexistent/delinquent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
