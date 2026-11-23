//go:build integration

// Package user — behavioral test for the sqlc/pgx CrossTenantAccessRepository.
// identity.cross_tenant_access is a SYSTEM/cross-tenant table with NO
// row-level security; every query runs in a system tx (RunInSystemTx). Source
// tenant must be the system tenant (CHECK constraint) and source != target.
package user

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userDomain "maagi/internal/modules/user/domain"
	repos "maagi/internal/modules/user/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func TestCrossTenantAccess_RoundTrip(t *testing.T) {
	f := newFixture(t)
	sysTenant := shared.MustParseID(shared.SystemTenantID)
	seedTenant(t, f, sysTenant) // source (system) org — FK + CHECK
	seedTenant(t, f, f.tenA)    // target org — FK
	granter := seedUser(t, f, sysTenant)

	repo := repos.NewCrossTenantAccessRepository(f.pool)
	ctx := context.Background() // no tenant ctx — system table

	access := &userDomain.CrossTenantAccess{
		UserID:         granter,
		SourceTenantID: sysTenant,
		TargetTenantID: f.tenA,
		AccessType:     userDomain.CrossTenantAccessType("read_only"),
		GrantedBy:      granter,
		GrantedAt:      time.Now().UTC(),
		IsActive:       true,
	}
	access.ID = shared.NewID()
	access.CreatedAt = time.Now().UTC()
	access.UpdatedAt = time.Now().UTC()
	require.NoError(t, repo.Create(ctx, access))

	got, err := repo.FindByUserAndTarget(ctx, granter, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, access.ID, got.ID)
	assert.Equal(t, userDomain.CrossTenantAccessType("read_only"), got.AccessType)
	assert.Equal(t, sysTenant, got.SourceTenantID)
	assert.Equal(t, f.tenA, got.TargetTenantID)
	assert.True(t, got.IsActive)

	byID, err := repo.FindByID(ctx, access.ID)
	require.NoError(t, err)
	assert.Equal(t, granter, byID.UserID)

	active, err := repo.FindActiveByUser(ctx, granter)
	require.NoError(t, err)
	require.Len(t, active, 1)
	assert.Equal(t, access.ID, active[0].ID)

	byTarget, err := repo.FindByTargetTenant(ctx, f.tenA)
	require.NoError(t, err)
	require.Len(t, byTarget, 1)

	// Delete.
	require.NoError(t, repo.Delete(ctx, access.ID))
	_, err = repo.FindByID(ctx, access.ID)
	assert.ErrorIs(t, err, shared.ErrNotFound)
}
