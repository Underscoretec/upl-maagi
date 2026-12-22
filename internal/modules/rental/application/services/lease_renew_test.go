package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

func renewableLease(t *testing.T, tenantID domain.ID) *rentalDomain.Lease {
	t.Helper()
	renterID := domain.NewID()
	start := time.Now().AddDate(0, -11, 0)
	end := time.Now().AddDate(0, 1, 0)
	l, err := rentalDomain.NewLease(context.Background(), domain.NewID(), &renterID, tenantID, domain.NewID(),
		domain.NewMoneyFromMinorUnits(150000, "XOF"), domain.NewMoneyFromMinorUnits(300000, "XOF"), start, end, nil, nil, nil)
	require.NoError(t, err)
	unit, eng := domain.NewID(), domain.NewID()
	l.UnitID, l.EngagementID = &unit, &eng
	l.Status = rentalDomain.LeaseStatusActive
	l.LeaseType = "commercial"
	l.SendPortalInvite = true
	l.FirstPaymentCompositionChoice = "legalisation"
	l.Settings = &rentalDomain.LeaseSettings{}
	l.RentalConditions.Fees.RecurringFees = []rentalDomain.RentalFee{{ID: "f1", Name: "Service charge", Amount: domain.NewMoneyFromMinorUnits(5000, "XOF")}}
	return l
}

func TestRenewLease_NewLeaseKeepsUnitFeesEngagementAndSettings(t *testing.T) {
	tenantID, user := domain.NewID(), domain.NewID()
	old := renewableLease(t, tenantID)
	repo := &MockLeaseRepository{}
	repo.On("GetByIDWithTenant", mock.Anything, old.ID, tenantID).Return(old, nil)
	var created *rentalDomain.Lease
	repo.On("Create", mock.Anything, mock.Anything).Run(func(a mock.Arguments) { created = a.Get(1).(*rentalDomain.Lease) }).Return(nil)
	repo.On("Update", mock.Anything, mock.Anything).Return(nil)

	svc := &LeaseService{leaseRepo: repo}
	resp, err := svc.RenewLease(context.Background(), old.ID, RenewLeaseRequest{NewEndDate: old.EndDate.AddDate(1, 0, 0)}, tenantID, user)
	require.NoError(t, err)

	n := resp.Lease
	assert.Same(t, created, n)
	assert.Equal(t, old.UnitID, n.UnitID)
	assert.NotSame(t, old.UnitID, n.UnitID, "copied, not shared")
	assert.Equal(t, old.EngagementID, n.EngagementID)
	assert.Equal(t, old.RentalConditions.Fees.RecurringFees, n.RentalConditions.Fees.RecurringFees)
	require.NotNil(t, n.Settings)
	assert.NotSame(t, old.Settings, n.Settings)
	assert.Equal(t, old.DepositCustody, n.DepositCustody)
	assert.Equal(t, "commercial", n.LeaseType)
	assert.Equal(t, "legalisation", n.FirstPaymentCompositionChoice)
	assert.True(t, n.SendPortalInvite)

	// The old lease points at the new one (not at the user), by the right user.
	assert.Equal(t, rentalDomain.LeaseStatusRenewed, old.Status)
	require.NotNil(t, old.RenewedToLeaseID)
	assert.Equal(t, n.ID, *old.RenewedToLeaseID)
	assert.Equal(t, user, old.UpdatedBy)
	require.NotNil(t, n.RenewedFromLeaseID)
	assert.Equal(t, old.ID, *n.RenewedFromLeaseID)
}

func TestRenewLease_RefusedRenewalSavesNothing(t *testing.T) {
	tenantID := domain.NewID()
	cases := map[string]func(*rentalDomain.Lease){
		"not renewable": func(l *rentalDomain.Lease) { l.LeaseTerms.Renewable = false },
		"already ended": func(l *rentalDomain.Lease) { l.Status = rentalDomain.LeaseStatusTerminated },
		"still a draft": func(l *rentalDomain.Lease) { l.Status = rentalDomain.LeaseStatusDraft },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			old := renewableLease(t, tenantID)
			mutate(old)
			repo := &MockLeaseRepository{}
			repo.On("GetByIDWithTenant", mock.Anything, old.ID, tenantID).Return(old, nil)

			svc := &LeaseService{leaseRepo: repo}
			_, err := svc.RenewLease(context.Background(), old.ID, RenewLeaseRequest{NewEndDate: old.EndDate.AddDate(1, 0, 0)}, tenantID, domain.NewID())
			require.Error(t, err)
			assert.Contains(t, err.Error(), "cannot renew lease")
			repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
			repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
		})
	}
}
