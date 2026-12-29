//go:build integration

package owner

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// Succession cases: one per owner (a second save updates it), the opening event lands in the outbox in the
// same transaction, open cases and succession owners are listed, and another agency sees nothing.
func TestOwnerSuccessionCases_UpsertEventsAndTenantIsolation(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	seedTenant(t, f, f.tenB)
	ctx := ctxFor(f.tenA)
	repo := repos.NewSqlcSuccessionCaseRepository(f.pool, outbox.NewOutboxStorePgx(f.pool))
	estate := seedOwner(t, f, f.tenA, "", "", "Ayants droit de feu Kouassi Bernard", "", "succession")
	_ = seedOwner(t, f, f.tenA, "", "", "AYANTS DROIT Dosso", "", "joint_tenancy") // an indivision is not a succession
	removed := seedOwner(t, f, f.tenA, "", "", "Ayants droit de feu Removed", "", "succession")
	_, err := f.pool.Exec(context.Background(), `UPDATE owner.owners SET status = 'deleted' WHERE id = $1`, removed.UUID())
	require.NoError(t, err)
	user := shared.NewID()

	death := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := &ownerDomain.SuccessionCase{ID: shared.NewID(), TenantID: f.tenA, OwnerID: estate, DeceasedName: "Bernard Kouassi", DeceasedSalutation: "mr", DeathDate: &death}
	c.Normalize(time.Now())
	require.NoError(t, repo.Save(ctx, c, user, ownerDomain.NewSuccessionEvent(ownerDomain.EventSuccessionOpened, c, user, "")))

	var events int
	require.NoError(t, f.pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id=$1 AND event_type=$2`, c.ID.UUID(), ownerDomain.EventSuccessionOpened).Scan(&events))
	assert.Equal(t, 1, events, "the opening event is written with the case")

	got, err := repo.Get(ctx, f.tenA, estate)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Bernard Kouassi", got.DeceasedName)
	assert.Equal(t, ownerDomain.SuccessionPending, got.Status)
	require.NotNil(t, got.DeathDate)
	assert.True(t, got.DeathDate.Equal(death))

	open, err := repo.ListOpen(ctx, f.tenA)
	require.NoError(t, err)
	assert.Len(t, open, 1)

	heirs := 3
	now := time.Now().UTC()
	again := &ownerDomain.SuccessionCase{ID: shared.NewID(), TenantID: f.tenA, OwnerID: estate, DeceasedName: "Bernard Kouassi", Status: ownerDomain.SuccessionVerified, HeirCount: &heirs, StatusChangedAt: &now}
	again.Normalize(time.Now())
	require.NoError(t, repo.Save(ctx, again, user))
	got, err = repo.Get(ctx, f.tenA, estate)
	require.NoError(t, err)
	assert.Equal(t, c.ID, got.ID, "one case per owner: a second save updates it")
	assert.Equal(t, ownerDomain.SuccessionVerified, got.Status)
	require.NotNil(t, got.HeirCount)
	assert.Equal(t, 3, *got.HeirCount)
	open, err = repo.ListOpen(ctx, f.tenA)
	require.NoError(t, err)
	assert.Empty(t, open, "a verified case is not open")

	successions, err := repo.ListSuccessionOwners(ctx, f.tenA)
	require.NoError(t, err)
	require.Len(t, successions, 1, "a deleted succession is not listed; an indivision is not a succession")
	assert.Equal(t, estate, successions[0].OwnerID)

	other, err := repo.Get(ctxFor(f.tenB), f.tenB, estate)
	require.NoError(t, err)
	assert.Nil(t, other, "another agency sees nothing")
}
