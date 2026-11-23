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

// Exercises the Phase 3 slice-1 dormant pgx statement writers
// (CreateStatementCtx / UpdateStatementCtx) — the headline being that Money and
// domain.JSONRaw columns round-trip through their existing driver.Valuer/Scanner
// (no bespoke JSONB code). owner_statements is RLS-forced, so writes/reads run
// under SET ROLE app_user with the tenant GUC.

func money(t *testing.T, amount float64) shared.Money {
	t.Helper()
	m, err := shared.NewMoney(amount, "XOF")
	require.NoError(t, err)
	return m
}

func newStatement(f *fixture, ownerID shared.ID) *ownerDomain.OwnerStatement {
	period := ownerDomain.StatementPeriod{
		StartDate: ts("2026-01-01T00:00:00Z"),
		EndDate:   ts("2026-01-31T00:00:00Z"),
		Month:     1,
		Year:      2026,
	}
	s := ownerDomain.NewOwnerStatement(
		ownerID, f.tenA, shared.NewID(),
		"Ada Owner", "ada@test.local",
		ownerDomain.StatementTypeMonthly, period, "XOF",
	)
	s.TaxManagement = ownerDomain.TaxManagementAgency
	// NewOwnerStatement no longer auto-assigns a number (that moved to the
	// service-layer numberer, above this tx-writer). These tx/pgx-writer tests
	// persist directly, so assign a unique number here to satisfy the NOT NULL
	// UNIQUE statement_number column (two blank numbers would collide, e.g. the
	// supersede test's original + revision).
	s.StatementNumber = ownerDomain.FallbackStatementNumber(ownerDomain.StatementTypeMonthly, period)
	return s
}

// readStatementMoney reads back the money/status columns under a tenant tx (RLS).
func readStatementMoney(t *testing.T, f *fixture, id shared.ID) (gross, amountDue shared.Money, status, number string) {
	t.Helper()
	err := database.RunInTenantTx(context.Background(), f.pool, f.tenA.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT gross_rental_income, amount_due, status, statement_number
				 FROM owner.owner_statements WHERE id=$1`, id.String()).
				Scan(&gross, &amountDue, &status, &number)
		})
	require.NoError(t, err)
	return
}

func TestStatementPgxWriter_CreateRoundTrip(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Ada", "Owner", "", "ada@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerFinancialRepository(f.pool)

	stmt := newStatement(f, ownerID)
	stmt.GrossRentalIncome = money(t, 5000)
	stmt.AmountDue = money(t, 1500)

	require.NoError(t, repo.CreateStatementCtx(ctx, stmt))

	gross, amountDue, status, number := readStatementMoney(t, f, stmt.ID)
	// Money-JSONB round-trips through Value/Scan
	assert.Equal(t, stmt.GrossRentalIncome.Amount, gross.Amount)
	assert.Equal(t, "XOF", gross.Currency)
	assert.Equal(t, stmt.AmountDue.Amount, amountDue.Amount)
	assert.Equal(t, "XOF", amountDue.Currency)
	assert.Equal(t, string(stmt.Status), status)
	assert.Equal(t, stmt.StatementNumber, number)
}

func TestStatementPgxWriter_Update(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Grace", "Owner", "", "grace@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerFinancialRepository(f.pool)

	stmt := newStatement(f, ownerID)
	stmt.AmountDue = money(t, 1000)
	require.NoError(t, repo.CreateStatementCtx(ctx, stmt))

	// Mutate money + status and persist via the pgx update primitive.
	stmt.AmountDue = money(t, 2750)
	stmt.NetAmount = money(t, 2750)
	stmt.Status = ownerDomain.OwnerStatementStatusDraft
	require.NoError(t, repo.UpdateStatementCtx(ctx, stmt))

	_, amountDue, _, _ := readStatementMoney(t, f, stmt.ID)
	assert.Equal(t, stmt.AmountDue.Amount, amountDue.Amount)
	assert.Equal(t, "XOF", amountDue.Currency)
}
