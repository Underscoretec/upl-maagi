//go:build integration

// Package payment_credentials holds the testcontainer-backed suites for the
// tenant payment-gateway credential repository (financial.payment_provider_credentials:
// encryption of the fixed and extra secrets, provider settings, the provider
// CHECK constraint, tenant isolation) and for payment links
// (financial.payment_links, the SECURITY DEFINER token lookup, renter payment
// preferences). Each test clones a freshly
// Goose-migrated database (real schema) and runs as app_user so the forced RLS
// policy is genuinely enforced.
package payment_credentials

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("payment_credentials integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type fixture struct {
	pool *pgxpool.Pool
	tenA shared.ID
	tenB shared.ID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return &fixture{pool: pool, tenA: shared.NewID(), tenB: shared.NewID()}
}

func ctxFor(tenant shared.ID) context.Context {
	return database.ContextWithTenant(context.Background(), tenant.String())
}

// countLinksAsTenant counts the payment links visible to tenant under RLS.
func countLinksAsTenant(f *fixture, tenant shared.ID, out *int) error {
	return database.RunInTenantTx(context.Background(), f.pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT COUNT(*) FROM financial.payment_links`).Scan(out)
		})
}
