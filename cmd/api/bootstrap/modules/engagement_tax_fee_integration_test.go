//go:build integration

// The yearly tax management fee against real Postgres, wired as the process
// wires it (engagement repository + the agency_fee poster over a real
// TransactionService):
//   - engagement.find_due_tax_fees (SECURITY DEFINER) finds a fixed-fee tax
//     engagement once its start date has come, and not again once charged;
//   - the fee is prorated to the part of the year covered and posted as an
//     agency_fee transaction for the owner;
//   - the owner statement's expense reader lists it in its period.

package modules

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/owner/application/services/aggregator"
	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

type silentLogger struct{}

func (silentLogger) Debug(string, ...domain.Field)        {}
func (silentLogger) Info(string, ...domain.Field)         {}
func (silentLogger) Warn(string, ...domain.Field)         {}
func (silentLogger) Error(string, ...domain.Field)        {}
func (silentLogger) Fatal(string, ...domain.Field)        {}
func (l silentLogger) With(...domain.Field) domain.Logger { return l }

type noBus struct{}

func (noBus) Publish(context.Context, domain.DomainEvent) error { return nil }
func (noBus) Subscribe(string, domain.EventHandler) error       { return nil }
func (noBus) Close() error                                      { return nil }

func transactionServiceOver(t *testing.T, pool *pgxpool.Pool) *financialServices.TransactionService {
	t.Helper()
	txRepo := financialRepos.NewTransactionRepository(pool)
	svc := financialServices.NewTransactionService(txRepo, financialRepos.NewCommissionRepository(pool),
		financialRepos.NewPaymentRepository(pool), noBus{}, silentLogger{},
		financialServices.TransactionConfig{CommissionDueDays: 30, MaxCommissionRate: 100}, outbox.NewOutboxStorePgx(pool))
	writer, ok := txRepo.(financialServices.TransactionPgxWriter)
	require.True(t, ok)
	svc.WithTransactionPgxWriter(writer).WithTxManager(sharedb.NewPgxTxManager(pool))
	return svc
}

func TestEngagementTaxFee_Integration(t *testing.T) {
	ctx := context.Background()
	db, pool := setupModulesDB(t)
	tenantID, ownerID, propertyID, actor := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")
	seedHandoverProperty(t, db, tenantID, ownerID, propertyID, actor)

	repo := engagementRepos.NewEngagementRepository(pool)
	svc := engagementServices.NewEngagementService(repo).
		WithTaxFees(repo, engagementTaxFeePosterAdapter{tx: transactionServiceOver(t, pool)})

	// A tax engagement of 73 000 a year, starting on 1 March 2026.
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	fee := 73_000.0
	created, err := svc.CreateEngagement(ctx, tenantID, actor, engagementServices.CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "tax", StartDate: &start,
		CommissionType: "fixed", CommissionAmount: &fee,
	})
	require.NoError(t, err)
	_, err = svc.ActivateEngagementReplacingActive(ctx, tenantID, created.ID, actor) // start in the past here: activates now
	require.NoError(t, err)

	// Not due before its start date.
	n, err := svc.ChargeDueTaxFees(ctx, time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC), 100)
	require.NoError(t, err)
	assert.Equal(t, 0, n)

	// Due on its start date: 306 of 365 days of 2026.
	n, err = svc.ChargeDueTaxFees(ctx, start, 100)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	var amount int64
	var category, txDate string
	require.NoError(t, db.QueryRow(`SELECT (amount->>'amount')::bigint, category, transaction_date::text
		FROM financial.transactions WHERE metadata->>'engagement_id' = $1 AND metadata->>'fee_year' = '2026'`,
		created.ID.String()).Scan(&amount, &category, &txDate))
	assert.Equal(t, int64(61_200), amount, "73 000 × 306 / 365")
	assert.Equal(t, "agency_fee", category)
	assert.Equal(t, "2026-03-01", txDate)

	// Charged once: the next days find nothing.
	n, err = svc.ChargeDueTaxFees(ctx, start.AddDate(0, 0, 1), 100)
	require.NoError(t, err)
	assert.Equal(t, 0, n)

	// The owner statement for March lists the fee with the expenses.
	reader := financialRepos.NewOwnerExpenseReader(pool)
	rows, err := reader.ListByOwnerInPeriod(ctx, tenantID, ownerID, aggregator.Period{
		Start: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 3, 31, 23, 59, 59, 0, time.UTC),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "agency_fee", rows[0].Category)
	assert.Equal(t, int64(61_200), rows[0].TotalAmount)
	assert.Equal(t, "01/03/2026", rows[0].IncurredDate)
	assert.Contains(t, rows[0].Description, "Frais de gestion fiscale 2026")

	// April's statement doesn't repeat it.
	rows, err = reader.ListByOwnerInPeriod(ctx, tenantID, ownerID, aggregator.Period{
		Start: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC),
	})
	require.NoError(t, err)
	assert.Empty(t, rows)
}
