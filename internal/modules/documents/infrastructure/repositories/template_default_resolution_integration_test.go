//go:build integration

package repositories_test

import (
	"context"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	appdb "maagi/internal/infrastructure/database"
	ddomain "maagi/internal/modules/documents/domain"
	docrepos "maagi/internal/modules/documents/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	sit "maagi/internal/shared/integration_tests"
)

// The platform's owner statement and tax statement are separate document types: an agency's own `statement`
// default wins for its owner statements, the platform's owner statement is the fallback, and a tax statement always
// gets the platform's tax template, whatever the agency uploaded for `statement`.
func TestTemplateDefaultResolution_OwnerStatementAndTaxStatement(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := sit.SetupTestDatabase(ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()
	require.NoError(t, appdb.NewGooseMigrator(testDB.SQL, nil).Up())

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)
	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err)
	defer pool.Close()
	repo := docrepos.NewTemplateRepository(pool, logger.NewTestDomainLogger())

	const sentinel = "00000000-0000-0000-0000-000000000001"
	withOwn, without := sharedDomain.NewID(), sharedDomain.NewID()
	insert := func(tenant, name, docType string, system bool) {
		_, err := testDB.SQL.ExecContext(ctx, `INSERT INTO documents.templates
			(tenant_id, name, document_type, html_template, is_default, is_active, is_system_template, created_by)
			VALUES ($1, $2, $3, '<p/>', true, true, $4, $5)`, tenant, name, docType, system, sentinel)
		require.NoError(t, err, name)
	}
	// The platform's templates come from the reference seed the test database runs.
	insert(withOwn.String(), "Owner Account Statement - Modern", "statement", false)

	name := func(tenant sharedDomain.ID, docType ddomain.DocumentType) string {
		tmpl, err := repo.GetDefault(ctx, tenant, docType)
		require.NoError(t, err)
		return tmpl.Name
	}
	require.Equal(t, "Owner Account Statement - Modern", name(withOwn, ddomain.TypeStatement), "the agency's own owner statement")
	require.Equal(t, "Default Owner Statement Template", name(without, ddomain.TypeStatement), "the platform's owner statement")
	require.Equal(t, "Tax Statement - Default", name(withOwn, ddomain.TypeTaxStatement), "tax statement ignores the agency's statement default")
	require.Equal(t, "Tax Statement - Default", name(without, ddomain.TypeTaxStatement))
}
