//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// Exercises the pgx OwnerStatementReader against the real Goose schema — the main
// risk is query validity (correct column names/types, e.g. period_start_date, and
// the rental.leases = ANY($1::uuid[]) cast), so these assert the queries execute
// cleanly on the negative/empty paths.

func TestStatementReader_ExistsAndActiveLeases(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	reader := repos.NewOwnerStatementReader(f.pool)

	// No statement exists for a random (batch, owner) — query runs, returns false.
	exists, err := reader.StatementExistsForBatchAndOwner(
		ctx, f.tenA, shared.NewID(), shared.NewID(), ts("2026-01-01T00:00:00Z"))
	require.NoError(t, err)
	assert.False(t, exists)

	// Empty input short-circuits to nil.
	none, err := reader.ActiveLeasePropertyIDs(ctx, f.tenA, nil)
	require.NoError(t, err)
	assert.Empty(t, none)

	// Non-empty input with no active leases — query (ANY($1::uuid[]) over
	// rental.leases) executes and returns empty.
	got, err := reader.ActiveLeasePropertyIDs(ctx, f.tenA, []string{shared.NewID().String(), shared.NewID().String()})
	require.NoError(t, err)
	assert.Empty(t, got)
}
