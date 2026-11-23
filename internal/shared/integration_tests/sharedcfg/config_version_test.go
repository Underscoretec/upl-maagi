//go:build integration

package sharedcfg

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
)

// config_version_test.go — CFG.5a. Exercises the generic AppendVersion helper directly: the in-SQL
// monotonic bump (COALESCE(MAX(version),0)+1 per scope) and the new rolled_back_from provenance column
// (added by 20261031095921; the rollback change_kind path lands in 5b but the column is validated here).
func TestConfigVersion_AppendBumpAndRollbackProvenance(t *testing.T) {
	_, pool, tenant := newEntityStore(t) // migrated clone + app_user role + seeded tenant
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	spec := repos.VersionSpec{
		Table:       "config.entity_config_versions",
		ScopeCols:   []string{"tenant_id", "entity_type", "entity_id"},
		SnapshotCol: "overrides",
	}
	entID := domain.NewID()

	var v1, v2 int
	require.NoError(t, database.RunInTenantTx(ctx, pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			if v1, e = repos.AppendVersion(ctx, tx, spec, []any{tenant.UUID(), "lease", entID.UUID()},
				[]byte(`{"k":"v1"}`), &tenant, "set one", "set", nil); e != nil {
				return e
			}
			rb := v1
			v2, e = repos.AppendVersion(ctx, tx, spec, []any{tenant.UUID(), "lease", entID.UUID()},
				[]byte(`{"k":"v2"}`), &tenant, "roll back", "rollback", &rb)
			return e
		}))
	assert.Equal(t, 1, v1, "first append → version 1")
	assert.Equal(t, 2, v2, "second append → version 2 (in-SQL bump)")

	// The rollback row recorded its provenance.
	var rbFrom *int
	var kind string
	require.NoError(t, database.RunInTenantTx(ctx, pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT rolled_back_from, change_kind FROM config.entity_config_versions
				 WHERE tenant_id=$1 AND entity_type='lease' AND entity_id=$2 AND version=2`,
				tenant.UUID(), entID.UUID()).Scan(&rbFrom, &kind)
		}))
	require.NotNil(t, rbFrom, "rolled_back_from stored")
	assert.Equal(t, 1, *rbFrom)
	assert.Equal(t, "rollback", kind)
}
