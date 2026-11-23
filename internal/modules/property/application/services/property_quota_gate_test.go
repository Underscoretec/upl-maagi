package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// fakeQuotaChecker is a stand-in QuotaChecker for the property gate tests.
type fakeQuotaChecker struct {
	ok      bool
	err     error
	gotKey  string
	gotN    int64
	calls   int
}

func (f *fakeQuotaChecker) WithinQuota(_ context.Context, _ domain.ID, quotaKey string, n int64) (bool, error) {
	f.calls++
	f.gotKey = quotaKey
	f.gotN = n
	return f.ok, f.err
}

func TestCreateProperty_OverQuotaRejected(t *testing.T) {
	repo := new(MockPropertyRepository)
	tid := domain.NewID()
	// Tenant already has 25 properties (the total returned by FindByTenant).
	repo.On("FindByTenant", mock.Anything, tid, 1, 0).
		Return([]*propertyDomain.Property(nil), int64(25), nil)

	svc := NewPropertyService(repo, nil, fakeCurrencyResolver{currency: "XOF"})
	checker := &fakeQuotaChecker{ok: false}
	svc.SetQuotaChecker(checker)

	_, err := svc.CreateProperty(context.Background(), CreatePropertyRequest{Title: "X"}, domain.NewID(), tid)
	assert.ErrorIs(t, err, propertyDomain.ErrQuotaExceeded)
	assert.Equal(t, 1, checker.calls)
	assert.Equal(t, "properties", checker.gotKey)
	assert.Equal(t, int64(25), checker.gotN, "current count is passed to the quota check")
	repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestCreateProperty_QuotaCheckerErrorPropagates(t *testing.T) {
	repo := new(MockPropertyRepository)
	tid := domain.NewID()
	repo.On("FindByTenant", mock.Anything, tid, 1, 0).
		Return([]*propertyDomain.Property(nil), int64(3), nil)

	svc := NewPropertyService(repo, nil, fakeCurrencyResolver{currency: "XOF"})
	svc.SetQuotaChecker(&fakeQuotaChecker{err: errors.New("db down")})

	_, err := svc.CreateProperty(context.Background(), CreatePropertyRequest{Title: "X"}, domain.NewID(), tid)
	require.Error(t, err)
	assert.NotErrorIs(t, err, propertyDomain.ErrQuotaExceeded, "an infra error is not a quota rejection")
}

func TestCreateProperty_NilCheckerSkipsGate(t *testing.T) {
	repo := new(MockPropertyRepository)
	tid := domain.NewID()
	// No FindByTenant expectation: with a nil checker the gate must not run at all.
	svc := NewPropertyService(repo, nil, fakeCurrencyResolver{currency: "XOF"})

	// The create will fail later (nil code service etc.), but it must get PAST the
	// gate — i.e. FindByTenant is never called. AssertExpectations confirms that.
	_, _ = svc.CreateProperty(context.Background(), CreatePropertyRequest{Title: "X"}, domain.NewID(), tid)
	repo.AssertNotCalled(t, "FindByTenant", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
