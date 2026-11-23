//go:build integration

package owner

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func newSchedule(t *testing.T, f *fixture, ownerID shared.ID, nextExec time.Time) *ownerDomain.PaymentSchedule {
	s := &ownerDomain.PaymentSchedule{
		OwnerID:                ownerID,
		ScheduleType:           ownerDomain.ScheduleTypeMonthly,
		PaymentDay1:            11,
		PaymentDay2:            20,
		IsActive:               true,
		AutoGenerate:           true,
		PreferredPaymentMethod: "bank_transfer",
		MinimumAmount:          money(t, 1000),
		HoldThreshold:          money(t, 500),
		NextExecution:          nextExec,
		Configuration:          shared.JSONRaw(`{"note":"test"}`),
		Notes:                  "monthly payout",
	}
	s.ID = shared.NewID()
	s.TenantID = f.tenA
	s.CreatedBy = shared.NewID()
	return s
}

func TestPaymentSchedule_RoundTripAndDue(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Sched", "Owner", "", "sched@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerFinancialRepository(f.pool)

	// due in the past → should surface in GetSchedulesDueForExecution
	s := newSchedule(t, f, ownerID, ts("2026-01-01T00:00:00Z"))
	require.NoError(t, repo.CreatePaymentSchedule(ctx, s))

	got, err := repo.GetPaymentSchedule(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, s.ID.String(), got.ID.String())
	assert.Equal(t, ownerDomain.ScheduleTypeMonthly, got.ScheduleType)
	assert.Equal(t, 11, got.PaymentDay1)
	assert.True(t, got.IsActive)
	assert.True(t, got.AutoGenerate)
	assert.Equal(t, "bank_transfer", got.PreferredPaymentMethod)
	assert.Equal(t, int64(1000), got.MinimumAmount.Amount)
	assert.Equal(t, "XOF", got.MinimumAmount.Currency)
	assert.Equal(t, int64(500), got.HoldThreshold.Amount)
	assert.Equal(t, "monthly payout", got.Notes)

	// Update: bump minimum + next execution
	s.MinimumAmount = money(t, 2500)
	s.NextExecution = ts("2026-06-01T00:00:00Z")
	require.NoError(t, repo.UpdatePaymentSchedule(ctx, s))
	updated, err := repo.GetPaymentSchedule(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.Equal(t, int64(2500), updated.MinimumAmount.Amount)

	// Due-for-execution: a schedule due in the past is returned.
	due, err := repo.GetSchedulesDueForExecution(ctx, f.tenA, ts("2026-12-31T00:00:00Z"))
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(due), 1)
	found := false
	for _, d := range due {
		if d.ID.String() == s.ID.String() {
			found = true
		}
	}
	assert.True(t, found, "schedule due in the past should be returned")
}
