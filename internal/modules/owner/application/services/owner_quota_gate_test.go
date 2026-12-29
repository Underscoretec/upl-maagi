package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

type fakeOwnerQuotaChecker struct {
	ok     bool
	gotKey string
	gotN   int64
	calls  int
}

func (f *fakeOwnerQuotaChecker) WithinQuota(_ context.Context, _ domain.ID, quotaKey string, n int64) (bool, error) {
	f.calls++
	f.gotKey = quotaKey
	f.gotN = n
	return f.ok, nil
}

func TestCreateOwner_OverQuotaRejected(t *testing.T) {
	repo := NewMockOwnerRepository()
	tid := domain.NewID()
	// Seed two existing owners for the tenant (List.Total = 2).
	for i := 0; i < 2; i++ {
		o := ownerDomain.NewOwner(tid, domain.NewID(), "Jane", "Doe", "jane@x.com", "individual")
		repo.owners[o.ID] = o
	}

	svc := NewOwnerService(repo, nil)
	checker := &fakeOwnerQuotaChecker{ok: false}
	svc.SetQuotaChecker(checker)

	newOwner := ownerDomain.NewOwner(tid, domain.NewID(), "New", "Owner", "new@x.com", "individual")
	err := svc.CreateOwner(context.Background(), newOwner)
	assert.ErrorIs(t, err, ownerDomain.ErrQuotaExceeded)
	assert.Equal(t, 1, checker.calls)
	assert.Equal(t, "owners", checker.gotKey)
	assert.Equal(t, int64(2), checker.gotN, "current owner count is passed to the quota check")
}

func TestCreateOwner_WithinQuotaProceeds(t *testing.T) {
	repo := NewMockOwnerRepository()
	tid := domain.NewID()
	svc := NewOwnerService(repo, nil)
	svc.SetQuotaChecker(&fakeOwnerQuotaChecker{ok: true})

	newOwner := ownerDomain.NewOwner(tid, domain.NewID(), "New", "Owner", "new@x.com", "individual")
	err := svc.CreateOwner(context.Background(), newOwner)
	require.NoError(t, err, "within quota, create proceeds")
	_, getErr := repo.GetByID(context.Background(), tid, newOwner.ID)
	assert.NoError(t, getErr, "owner was persisted")
}

// The same email and the same name is a duplicate (ErrDuplicateOwner, a 409); the same email
// with a different name is a different person and is allowed.
func TestCreateOwner_DuplicateEmailAndName(t *testing.T) {
	repo := NewMockOwnerRepository()
	tid := domain.NewID()
	svc := NewOwnerService(repo, nil)

	first := ownerDomain.NewOwner(tid, domain.NewID(), "Jane", "Doe", "jane@x.com", "individual")
	require.NoError(t, svc.CreateOwner(context.Background(), first))

	same := ownerDomain.NewOwner(tid, domain.NewID(), " jane ", "DOE", "jane@x.com", "individual")
	assert.ErrorIs(t, svc.CreateOwner(context.Background(), same), ownerDomain.ErrDuplicateOwner)

	relative := ownerDomain.NewOwner(tid, domain.NewID(), "John", "Doe", "jane@x.com", "individual")
	assert.NoError(t, svc.CreateOwner(context.Background(), relative), "same email, different person")
}
