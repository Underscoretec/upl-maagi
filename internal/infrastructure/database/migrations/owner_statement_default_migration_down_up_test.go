//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// The owner statement default migration moves the platform's tax statement template to its own document type and
// makes the platform's owner statement template the default of `statement`; an agency's own templates are untouched.
func TestOwnerStatementDefaultMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const this, previous = int64(20261222205930), int64(20261222174746)
	const sentinel = "00000000-0000-0000-0000-000000000001"
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, this)

	require.NoError(t, migrator.DownTo(previous))
	agency := uuid.New()
	insert := func(tenant any, name, docType string, isDefault, system bool) uuid.UUID {
		id := uuid.New()
		_, err := db.ExecContext(ctx, `INSERT INTO documents.templates
			(id, tenant_id, name, document_type, html_template, is_default, is_active, is_system_template, created_by)
			VALUES ($1, $2, $3, $4, '<p/>', $5, true, $6, $7)`, id, tenant, name, docType, isDefault, system, sentinel)
		require.NoError(t, err, name)
		return id
	}
	owner := insert(sentinel, "Default Owner Statement Template", "statement", false, true)
	tax := insert(sentinel, "Tax Statement - Default", "statement", true, true)
	agencyOwn := insert(agency, "Owner Account Statement", "statement", true, false)
	agencyTaxCopy := insert(agency, "Tax Statement - Default", "statement", false, false)

	state := func(id uuid.UUID) (docType string, isDefault bool) {
		require.NoError(t, db.QueryRowContext(ctx, `SELECT document_type, is_default FROM documents.templates WHERE id = $1`, id).Scan(&docType, &isDefault))
		return
	}

	require.NoError(t, migrator.Up(), "up")
	docType, def := state(tax)
	assert.Equal(t, "tax_statement", docType)
	assert.True(t, def, "the platform tax statement stays the default of its own type")
	docType, def = state(owner)
	assert.Equal(t, "statement", docType)
	assert.True(t, def, "the platform owner statement is the default of statement")
	docType, def = state(agencyOwn)
	assert.Equal(t, "statement", docType)
	assert.True(t, def, "an agency's own default is untouched")
	docType, def = state(agencyTaxCopy)
	assert.Equal(t, "statement", docType, "an agency's own copy keeps its type")
	assert.False(t, def)

	// Run again after a further down/up: the result is the same, and a platform default already there is kept.
	require.NoError(t, migrator.DownTo(previous), "down")
	docType, def = state(tax)
	assert.Equal(t, "statement", docType)
	assert.True(t, def)
	_, def = state(owner)
	assert.False(t, def)
	require.NoError(t, migrator.Up(), "up again")
	docType, _ = state(tax)
	assert.Equal(t, "tax_statement", docType)
}
