//go:build integration

package owner

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// Exercises the portal payment-status CRUD now on sqlc (renter_payment_status),
// including the renamed renter_display_name column, the sqlc.narg filtered list,
// and GetOverduePayments. property/renter parents are seeded to satisfy the FKs.

func seedPropertyRow(t *testing.T, f *fixture, tenant, ownerID shared.ID) shared.ID {
	t.Helper()
	id := shared.NewID()
	require.NoError(t, database.RunInTenantTx(context.Background(), f.pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `INSERT INTO property.properties
				(id, tenant_id, title, property_type, city, country, owner_id, created_by)
				VALUES ($1,$2,'Test Property','apartment','Dakar','SN',$3,$3)`,
				id.String(), tenant.String(), ownerID.String())
			return e
		}))
	return id
}

func seedRenterRow(t *testing.T, f *fixture, tenant, createdBy shared.ID, email string) shared.ID {
	t.Helper()
	id := shared.NewID()
	require.NoError(t, database.RunInTenantTx(context.Background(), f.pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `INSERT INTO rental.renters
				(id, tenant_id, email, phone, created_by)
				VALUES ($1,$2,$3,'+221700000000',$4)`,
				id.String(), tenant.String(), email, createdBy.String())
			return e
		}))
	return id
}

func newPaymentStatus(t *testing.T, f *fixture, ownerID, propertyID, renterID shared.ID, status ownerDomain.PaymentStatus, daysOverdue int) *ownerDomain.RenterPaymentStatus {
	t.Helper()
	ps := &ownerDomain.RenterPaymentStatus{
		Entity:              shared.NewEntity(shared.NewID(), f.tenA, ownerID),
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		RenterID:            renterID,
		RenterDisplayName:   "John D.",
		UnitNumber:          "A1",
		LeaseStartDate:      ts("2026-01-01T00:00:00Z"),
		LeaseEndDate:        ts("2026-12-31T00:00:00Z"),
		MonthlyRentAmount:   150000,
		MonthlyRentCurrency: "XOF",
		MonthYear:           ts("2026-03-01T00:00:00Z"),
		PaymentStatus:       status,
		DaysOverdue:         daysOverdue,
	}
	return ps
}

func TestPortalPaymentStatus_CRUDAndFilters(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Portal", "Owner", "", "portal@test.local", "")
	propertyID := seedPropertyRow(t, f, f.tenA, ownerID)
	renterID := seedRenterRow(t, f, f.tenA, ownerID, "renter1@test.local")
	renter2 := seedRenterRow(t, f, f.tenA, ownerID, "renter2@test.local")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerPortalRepository(f.pool)

	paid := newPaymentStatus(t, f, ownerID, propertyID, renterID, ownerDomain.PaymentStatusPaid, 0)
	overdue := newPaymentStatus(t, f, ownerID, propertyID, renter2, ownerDomain.PaymentStatusOverdue, 12)
	require.NoError(t, repo.CreatePaymentStatus(ctx, paid))
	require.NoError(t, repo.CreatePaymentStatus(ctx, overdue))

	// GetByID + renter_display_name round-trip.
	got, err := repo.GetPaymentStatusByID(ctx, f.tenA, paid.ID)
	require.NoError(t, err)
	assert.Equal(t, "John D.", got.RenterDisplayName)
	assert.EqualValues(t, 150000, got.MonthlyRentAmount)
	assert.Equal(t, ownerDomain.PaymentStatusPaid, got.PaymentStatus)

	_, err = repo.GetPaymentStatusByID(ctx, f.tenA, shared.NewID())
	require.Error(t, err)

	// List: no filter → both.
	all, err := repo.GetPaymentStatusesByOwner(ctx, f.tenA, ownerID, ownerDomain.PaymentStatusFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 2, all.Total)

	// Filter by status → only overdue.
	od, err := repo.GetPaymentStatusesByOwner(ctx, f.tenA, ownerID, ownerDomain.PaymentStatusFilters{PaymentStatus: ownerDomain.PaymentStatusOverdue})
	require.NoError(t, err)
	assert.EqualValues(t, 1, od.Total)
	require.Len(t, od.PaymentStatuses, 1)
	assert.Equal(t, overdue.ID, od.PaymentStatuses[0].ID)

	// GetOverduePayments → the overdue one.
	overdues, err := repo.GetOverduePayments(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	require.Len(t, overdues, 1)
	assert.EqualValues(t, 12, overdues[0].DaysOverdue)

	// Update → flip paid → overdue.
	paid.PaymentStatus = ownerDomain.PaymentStatusOverdue
	paid.DaysOverdue = 5
	require.NoError(t, repo.UpdatePaymentStatus(ctx, paid))
	after, err := repo.GetPaymentStatusByID(ctx, f.tenA, paid.ID)
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.PaymentStatusOverdue, after.PaymentStatus)
	assert.EqualValues(t, 5, after.DaysOverdue)

	// Delete → gone; second delete → not found.
	require.NoError(t, repo.DeletePaymentStatus(ctx, f.tenA, paid.ID))
	require.Error(t, repo.DeletePaymentStatus(ctx, f.tenA, paid.ID))
}
