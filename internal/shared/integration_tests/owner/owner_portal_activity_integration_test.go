//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// Exercises the portal activity-feed CRUD + recent/urgent now on sqlc.

func newActivity(t *testing.T, f *fixture, ownerID, createdBy shared.ID, actType, severity, desc string) *ownerDomain.OwnerActivity {
	t.Helper()
	return &ownerDomain.OwnerActivity{
		Entity:              shared.NewEntity(shared.NewID(), f.tenA, createdBy),
		OwnerID:             ownerID,
		ActivityType:        ownerDomain.ActivityType(actType),
		ActivityTitle:       "Activity",
		ActivityDescription: desc,
		Severity:            ownerDomain.ActivitySeverity(severity),
	}
}

func TestPortalActivity_CRUDRecentUrgent(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Act", "Owner", "", "act@test.local", "")
	user := seedUserRow(t, f, f.tenA, "actuser@test.local")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerPortalRepository(f.pool)

	info := newActivity(t, f, ownerID, user, "payment", "info", "Payment received")
	warn := newActivity(t, f, ownerID, user, "lease", "warning", "Lease expiring soon")
	fail := newActivity(t, f, ownerID, user, "payment", "error", "Payment failed")
	for _, a := range []*ownerDomain.OwnerActivity{info, warn, fail} {
		require.NoError(t, repo.CreateActivity(ctx, a))
	}

	// GetByID round-trip.
	got, err := repo.GetActivityByID(ctx, f.tenA, warn.ID)
	require.NoError(t, err)
	assert.Equal(t, "Lease expiring soon", got.ActivityDescription)
	assert.Equal(t, ownerDomain.ActivitySeverity("warning"), got.Severity)

	_, err = repo.GetActivityByID(ctx, f.tenA, shared.NewID())
	require.Error(t, err)

	// List: no filter → 3; filter by severity → 1.
	all, err := repo.GetActivitiesByOwner(ctx, f.tenA, ownerID, ownerDomain.ActivityFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 3, all.Total)

	warnOnly, err := repo.GetActivitiesByOwner(ctx, f.tenA, ownerID, ownerDomain.ActivityFilters{Severity: ownerDomain.ActivitySeverity("warning")})
	require.NoError(t, err)
	assert.EqualValues(t, 1, warnOnly.Total)

	// Recent → all 3 (limit high).
	recent, err := repo.GetRecentActivities(ctx, f.tenA, ownerID, 10)
	require.NoError(t, err)
	assert.Len(t, recent, 3)

	// Urgent → warning + error (not info).
	urgent, err := repo.GetUrgentActivities(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.Len(t, urgent, 2)

	// Delete → gone; second delete → not found.
	require.NoError(t, repo.DeleteActivity(ctx, f.tenA, info.ID))
	require.Error(t, repo.DeleteActivity(ctx, f.tenA, info.ID))
}
