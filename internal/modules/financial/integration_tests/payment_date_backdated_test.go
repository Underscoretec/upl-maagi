//go:build integration

package integration_tests

// An imported payment is completed on its receipt date. payment_date must carry that
// date, not the import run date (the column's now() default stamped every KCRA
// payment with the import day). A live payment completed now still gets today.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run PaymentDate

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func TestPaymentDate_FollowsCompletionDate(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	actorID := sharedDomain.NewID()
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	repo := financialRepos.NewPaymentRepository(sharedPilotPool)
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payments WHERE tenant_id = ?", tenantID.String()) })

	newPayment := func(ref string) *financialDomain.Payment {
		p := financialDomain.NewPayment(sharedDomain.NewMoneyFromMinorUnits(120_000, "XOF"), "rent",
			sharedDomain.NewID(), tenantID, tenantID, financialDomain.PaymentMethod("cash"), "manual", financialDomain.PaymentTypeRent)
		p.SetExternalReference(ref)
		require.NoError(t, p.UpdateStatus(financialDomain.PaymentStatusCompleted, &actorID, "test", ""))
		return p
	}

	imported := newPayment("RCPT-1")
	imported.SetCompletionTime(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC))
	require.NoError(t, repo.Create(ctx, imported))

	live := newPayment("RCPT-2")
	require.NoError(t, repo.Create(ctx, live))

	var importedDate, liveDate time.Time
	require.NoError(t, dbQueryRow(db, "SELECT payment_date FROM financial.payments WHERE id = ?", imported.ID.String()).Scan(&importedDate))
	require.NoError(t, dbQueryRow(db, "SELECT payment_date FROM financial.payments WHERE id = ?", live.ID.String()).Scan(&liveDate))
	require.Equal(t, "2026-03-04", importedDate.Format("2006-01-02"), "the receipt date, not the import day")
	require.Equal(t, live.CompletedAt.UTC().Format("2006-01-02"), liveDate.Format("2006-01-02"))
}
