//go:build integration

package integration_tests

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sit "maagi/internal/shared/integration_tests"
)

// Regression guard for the owner.owners.tax_management_preference default↔CHECK
// mismatch (confirmed live in Prod 2026-10-02): 20250829131600 set the column
// DEFAULT 'agency_managed'; 20251021000006 tightened the CHECK to
// IN ('owner','agency','exempt') without updating the default — so an INSERT that
// OMITS the column defaulted to 'agency_managed', a value the CHECK rejects (→ 500).
// Migration 20261002223218 aligns the default to 'agency'.
//
// This asserts, on a FULLY-migrated DB (testbed runs every embedded migration,
// including the fix), that an owner INSERT omitting tax_management_preference
// SUCCEEDS and defaults to 'agency'. Before the fix this exact insert errored with
// owners_tax_management_preference_check — so the test reproduces the trap and
// proves it's closed.
func TestOwnersTaxManagementDefault_OmittingInsertSucceeds(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	db := tb.CloneMigrated(t).SQL

	id := uuid.NewString()
	// company-type owner (satisfies chk_owner_name via company_name); tenant_id and
	// created_by are plain NOT NULL uuids (not FKs). tax_management_preference is
	// deliberately OMITTED so the column default is exercised.
	_, err = db.Exec(`
		INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by)
		VALUES ($1, $2, 'company', 'Tax Default Trap Co', $3, $4)`,
		id, uuid.NewString(), "tax-default-"+id+"@test.local", uuid.NewString(),
	)
	require.NoError(t, err,
		"INSERT omitting tax_management_preference must succeed — the default must be a value the CHECK allows")

	var pref string
	require.NoError(t, db.QueryRow(
		`SELECT tax_management_preference FROM owner.owners WHERE id = $1`, id,
	).Scan(&pref))
	assert.Equal(t, "agency", pref,
		"default must be 'agency' (valid under the CHECK), not the pre-fix 'agency_managed'")
}
