package usecase_test

import (
	"testing"

	"BillingEngineAmartha/domain"
	"BillingEngineAmartha/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRecalculateAll_NoMismatch(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)

	// Make 2 payments — outstanding is correctly cached
	for i := 0; i < 2; i++ {
		_, err := loan.MakePayment(110_000, generateKey(i), startDate.AddDate(0, 0, 7))
		require.NoError(t, err)
	}

	repo.On("FindActiveLoans").Return([]*domain.Loan{loan}, nil)

	uc := usecase.NewRecalculationUsecase(repo)
	results, err := uc.RecalculateAll()

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.False(t, results[0].Mismatch)
	assert.Equal(t, domain.Money(5_280_000), results[0].RecomputedValue)
}

func TestRecalculateAll_WithMismatch(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)

	// Make 1 payment
	_, err := loan.MakePayment(110_000, "pay-1", startDate.AddDate(0, 0, 7))
	require.NoError(t, err)

	// Tamper with cached outstanding to simulate drift
	loan.Outstanding = domain.Money(9_999_999)

	repo.On("FindActiveLoans").Return([]*domain.Loan{loan}, nil)
	repo.On("Save", mock.Anything).Return(nil)

	uc := usecase.NewRecalculationUsecase(repo)
	results, err := uc.RecalculateAll()

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.True(t, results[0].Mismatch)
	assert.Equal(t, domain.Money(9_999_999), results[0].CachedValue)
	assert.Equal(t, domain.Money(5_390_000), results[0].RecomputedValue)
	assert.Equal(t, domain.Money(5_390_000), loan.GetOutstanding()) // fixed

	repo.AssertCalled(t, "Save", loan)
}

func TestRecalculateByID(t *testing.T) {
	repo := new(MockLoanRepository)
	loan := createTestLoan(t)

	// Tamper outstanding
	loan.Outstanding = domain.Money(0)

	repo.On("FindByID", loan.ID).Return(loan, nil)
	repo.On("Save", mock.Anything).Return(nil)

	uc := usecase.NewRecalculationUsecase(repo)
	result, err := uc.RecalculateByID(loan.ID)

	require.NoError(t, err)
	assert.True(t, result.Mismatch)
	assert.Equal(t, domain.Money(5_500_000), result.RecomputedValue)
	repo.AssertCalled(t, "Save", loan)
}

func TestRecalculateByID_NotFound(t *testing.T) {
	repo := new(MockLoanRepository)
	repo.On("FindByID", "missing").Return(nil, domain.ErrLoanNotFound)

	uc := usecase.NewRecalculationUsecase(repo)
	_, err := uc.RecalculateByID("missing")

	assert.ErrorIs(t, err, domain.ErrLoanNotFound)
}
