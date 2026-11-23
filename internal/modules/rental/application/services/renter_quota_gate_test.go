package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

type fakeRenterQuotaChecker struct {
	ok     bool
	gotKey string
	gotN   int64
}

func (f *fakeRenterQuotaChecker) WithinQuota(_ context.Context, _ domain.ID, quotaKey string, n int64) (bool, error) {
	f.gotKey = quotaKey
	f.gotN = n
	return f.ok, nil
}

func TestCreateRenterProfile_OverQuotaRejected(t *testing.T) {
	repo := new(MockRenterProfileRepository)
	tid := domain.NewID()
	repo.On("Count", mock.Anything, tid).Return(int64(5), nil)

	svc := NewRenterProfileService(repo, nil)
	checker := &fakeRenterQuotaChecker{ok: false}
	svc.SetQuotaChecker(checker)

	_, err := svc.CreateRenterProfile(context.Background(),
		CreateRenterProfileRequest{Email: "a@b.com", Phone: "100", FirstName: "A", LastName: "B"},
		tid, domain.NewID())
	assert.ErrorIs(t, err, rentalDomain.ErrRenterQuotaExceeded)
	assert.Equal(t, "renters", checker.gotKey)
	assert.Equal(t, int64(5), checker.gotN, "current renter count is passed to the quota check")
	repo.AssertExpectations(t)
}
