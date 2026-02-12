package usecase_test

import (
	"fmt"
	"testing"
	"time"

	"BillingEngineAmartha/domain"
	"BillingEngineAmartha/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- Mock Repository ---

type MockLoanRepository struct {
	mock.Mock
}

func (m *MockLoanRepository) Save(loan *domain.Loan) error {
	args := m.Called(loan)
	return args.Error(0)
}

func (m *MockLoanRepository) FindByID(id string) (*domain.Loan, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Loan), args.Error(1)
}

func (m *MockLoanRepository) FindActiveLoans() ([]*domain.Loan, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Loan), args.Error(1)
}

// --- Tests ---

var (
	startDate = time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	testClock = domain.FixedClock{Time: startDate}
)

func TestCreateLoan(t *testing.T) {
	repo := new(MockLoanRepository)
	repo.On("Save", mock.Anything).Return(nil)

	uc := usecase.NewLoanUsecase(repo, testClock)
	loan, err := uc.CreateLoan(5_000_000, 10, 50, startDate)

	require.NoError(t, err)
	assert.Equal(t, domain.Money(5_500_000), loan.TotalRepayment)
	assert.Equal(t, domain.Money(110_000), loan.WeeklyInstallment)
	assert.Equal(t, domain.Money(5_500_000), loan.Outstanding)
	assert.Len(t, loan.Schedule, 50)
	repo.AssertCalled(t, "Save", mock.Anything)
}

func TestCreateLoan_InvalidTerms(t *testing.T) {
	repo := new(MockLoanRepository)
	uc := usecase.NewLoanUsecase(repo, testClock)

	_, err := uc.CreateLoan(1_000_000, 10, 3, startDate)
	assert.ErrorIs(t, err, domain.ErrInvalidLoanTerms)
	repo.AssertNotCalled(t, "Save")
}

func TestMakePayment_Success(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)
	repo.On("FindByID", loan.ID).Return(loan, nil)
	repo.On("Save", mock.Anything).Return(nil)

	uc := usecase.NewLoanUsecase(repo, testClock)
	payment, err := uc.MakePayment(loan.ID, 110_000, "pay-1")

	require.NoError(t, err)
	assert.Equal(t, 1, payment.Week)
	assert.Equal(t, domain.Money(110_000), payment.Amount)
}

func TestMakePayment_LoanNotFound(t *testing.T) {
	repo := new(MockLoanRepository)
	repo.On("FindByID", "nonexistent").Return(nil, domain.ErrLoanNotFound)

	uc := usecase.NewLoanUsecase(repo, testClock)
	_, err := uc.MakePayment("nonexistent", 110_000, "pay-1")

	assert.ErrorIs(t, err, domain.ErrLoanNotFound)
}

func TestGetOutstanding(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)
	repo.On("FindByID", loan.ID).Return(loan, nil)

	uc := usecase.NewLoanUsecase(repo, testClock)
	outstanding, err := uc.GetOutstanding(loan.ID)

	require.NoError(t, err)
	assert.Equal(t, domain.Money(5_500_000), outstanding)
}

func TestIsDelinquent(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)
	repo.On("FindByID", loan.ID).Return(loan, nil)

	// Set clock to week 3 (no payments → delinquent)
	week3Clock := domain.FixedClock{Time: startDate.AddDate(0, 0, 14)}
	uc := usecase.NewLoanUsecase(repo, week3Clock)

	delinquent, err := uc.IsDelinquent(loan.ID)

	require.NoError(t, err)
	assert.True(t, delinquent)
}

func TestIsDelinquent_NotDelinquent(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)

	_, err := loan.MakePayment(110_000, "pay-1", startDate.AddDate(0, 0, 7))
	require.NoError(t, err)

	repo.On("FindByID", loan.ID).Return(loan, nil)

	week2Clock := domain.FixedClock{Time: startDate.AddDate(0, 0, 7)}
	uc := usecase.NewLoanUsecase(repo, week2Clock)

	delinquent, err := uc.IsDelinquent(loan.ID)

	require.NoError(t, err)
	assert.False(t, delinquent)
}

func createTestLoan(t *testing.T) *domain.Loan {
	t.Helper()
	loan, err := domain.NewLoan(5_000_000, 10, 50, startDate, testClock)
	require.NoError(t, err)
	return loan
}

func generateKey(i int) string {
	return fmt.Sprintf("key-%d", i)
}
