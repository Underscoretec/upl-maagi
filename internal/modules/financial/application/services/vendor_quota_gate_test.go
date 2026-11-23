package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeVendorQuotaChecker struct {
	ok     bool
	gotKey string
	gotN   int64
}

func (f *fakeVendorQuotaChecker) WithinQuota(_ context.Context, _ sharedDomain.ID, quotaKey string, n int64) (bool, error) {
	f.gotKey = quotaKey
	f.gotN = n
	return f.ok, nil
}

func TestVendorCreate_OverQuotaRejected(t *testing.T) {
	svc, vendorRepo, _, _ := setupVendorService()
	tid := sharedDomain.NewID()
	// Seed 3 existing vendors for the tenant (List.Total = 3).
	for i := 0; i < 3; i++ {
		v, err := domain.NewVendor(tid, sharedDomain.NewID(), domain.VendorKindUtility, "Seed")
		require.NoError(t, err)
		vendorRepo.vendors[v.ID] = v
	}

	checker := &fakeVendorQuotaChecker{ok: false}
	svc.SetQuotaChecker(checker)

	_, err := svc.Create(context.Background(),
		CreateVendorRequest{VendorKind: domain.VendorKindUtility, DisplayName: "New Vendor"},
		tid, sharedDomain.NewID())
	assert.ErrorIs(t, err, domain.ErrVendorQuotaExceeded)
	assert.Equal(t, "vendors", checker.gotKey)
	assert.Equal(t, int64(3), checker.gotN, "current vendor count is passed to the quota check")
}

func TestVendorCreate_WithinQuotaProceeds(t *testing.T) {
	svc, _, _, _ := setupVendorService()
	tid := sharedDomain.NewID()
	svc.SetQuotaChecker(&fakeVendorQuotaChecker{ok: true})

	v, err := svc.Create(context.Background(),
		CreateVendorRequest{VendorKind: domain.VendorKindUtility, DisplayName: "Ok Vendor"},
		tid, sharedDomain.NewID())
	require.NoError(t, err, "within quota, create proceeds")
	assert.NotNil(t, v)
}
