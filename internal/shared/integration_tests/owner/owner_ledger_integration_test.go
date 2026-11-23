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

// Exercises the ledger cluster now on sqlc/pgx: CreateExpense (deriving the
// NOT-NULL owner_id from the statement + expense_date), GetExpenses, GetOwnerBalance
// aggregates, ProcessPaymentBatch (settle), and the ghost-table-fixed
// FindIssuedStatementForLeasePayment (smoke: executes against the real schema).

func TestLedger_ExpensesBalanceBatch(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Ledger", "Owner", "", "ledger@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerFinancialRepository(f.pool)

	// A published statement with an amount due.
	stmt := makeStatement(t, f, ownerID, "LG-001", 3, 2026, ownerDomain.StatementStatusIssued, 3000)
	require.NoError(t, repo.CreateStatement(ctx, stmt))

	// CreateExpense derives owner_id from the statement and expense_date from
	// created_at (no InvoiceDate). Unapproved → counts toward pending expenses.
	exp := &ownerDomain.OwnerExpense{
		Entity:      shared.NewEntity(shared.NewID(), f.tenA, ownerID),
		StatementID: stmt.ID,
		ExpenseType: "maintenance",
		Category:    "repairs",
		Description: "Fix roof",
		Amount:      money(t, 500),
		IsApproved:  false,
	}
	require.NoError(t, repo.CreateExpense(ctx, exp))

	got, err := repo.GetExpenses(ctx, f.tenA, stmt.ID)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Fix roof", got[0].Description)
	assert.Equal(t, exp.Amount.Amount, got[0].Amount.Amount)

	// Balance: issued statement → pending income; unapproved expense → pending expenses.
	bal, err := repo.GetOwnerBalance(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 3000, bal.PendingIncome)
	assert.EqualValues(t, 500, bal.PendingExpenses)

	// Approve the expense → drops out of pending expenses.
	require.NoError(t, repo.ApproveExpense(ctx, f.tenA, exp.ID, ownerID))
	bal, err = repo.GetOwnerBalance(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 0, bal.PendingExpenses)

	// Settle the statement via a payment batch → becomes paid.
	batch := &ownerDomain.PaymentBatch{
		StatementIDs:      []shared.ID{stmt.ID},
		PaymentDate:       ts("2026-03-11T00:00:00Z"),
		TransferReference: "TRF-123",
	}
	require.NoError(t, repo.ProcessPaymentBatch(ctx, f.tenA, batch))

	settled, err := repo.GetStatementByID(ctx, f.tenA, stmt.ID)
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.StatementStatusPaid, settled.Status)
	assert.Equal(t, "TRF-123", settled.PaymentReference)
	assert.NotNil(t, settled.PaidDate)

	// Balance after settle: paid amount is the current balance; no more pending income.
	bal, err = repo.GetOwnerBalance(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 3000, bal.CurrentBalance)
	assert.EqualValues(t, 0, bal.PendingIncome)
	assert.NotNil(t, bal.LastStatementDate)

	// FindIssued smoke: the ghost-table-fixed query executes against the real
	// schema and returns nil for an unknown lease (no matching ownership).
	res, err := repo.FindIssuedStatementForLeasePayment(ctx, f.tenA, shared.NewID(), ts("2026-03-15T00:00:00Z"))
	require.NoError(t, err)
	assert.Nil(t, res)
}
