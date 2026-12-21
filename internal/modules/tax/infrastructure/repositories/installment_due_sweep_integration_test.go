//go:build integration

package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sit "maagi/internal/shared/integration_tests"
)

// The daily installment-due sweep resolves each installment's tax_account_id against
// tax.property_tax_accounts (the table the FK points at) — cross-tenant, via the SECURITY DEFINER
// tax.list_property_tax_accounts_by_ids — and emits tax.installment.due with the account's tenant,
// owner and tax centre. Installments whose account cannot be resolved stay pending and emit nothing.
func TestInstallmentDueSweep_ResolvesPropertyTaxAccount_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	now := time.Now().UTC().Truncate(time.Second)
	userID := sharedDomain.NewID()
	installmentRepo := repositories.NewSqlcTaxInstallmentRepository(pool)

	saveInstallment := func(t *testing.T, tenantID, accountID sharedDomain.ID) *taxDomain.TaxInstallment {
		ctx := sharedb.ContextWithUserRole(
			sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
		inst := &taxDomain.TaxInstallment{
			TaxAccountID:      accountID,
			InstallmentNumber: 2,
			TaxYear:           2026,
			DueDate:           now.AddDate(0, 0, 5),
			Amount:            sharedDomain.Money{Amount: 300000, Currency: "XOF"},
			PaidAmount:        sharedDomain.Money{Amount: 0, Currency: "XOF"},
			PenaltyAmount:     sharedDomain.Money{Amount: 0, Currency: "XOF"},
			Status:            taxDomain.InstallmentStatusPending,
		}
		inst.ID = sharedDomain.NewID()
		inst.TenantID = tenantID
		inst.CreatedBy, inst.UpdatedBy = userID, userID
		inst.CreatedAt, inst.UpdatedAt = now, now
		require.NoError(t, installmentRepo.Save(ctx, inst))
		return inst
	}

	// Two tenants, each with an owner tax registration.
	type fix struct{ tenantID, ownerID, accountID sharedDomain.ID }
	seedAccount := func(t *testing.T, taxCenter *string) fix {
		f := fix{tenantID: sharedDomain.NewID(), ownerID: sharedDomain.NewID(), accountID: sharedDomain.NewID()}
		_, err := pool.Exec(context.Background(), `
			INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id, tax_center)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4)`,
			f.accountID.String(), f.tenantID.String(), f.ownerID.String(), taxCenter)
		require.NoError(t, err, "seed property_tax_account")
		return f
	}
	center := "Centre des impôts Plateau"
	a := seedAccount(t, &center)
	b := seedAccount(t, nil)

	instA := saveInstallment(t, a.tenantID, a.accountID)
	instB := saveInstallment(t, b.tenantID, b.accountID)

	// An installment in tenant B pointing at tenant A's registration (the FK is not tenant-scoped):
	// the sweep must refuse to emit it rather than attribute it to the wrong tenant or owner.
	mismatched := saveInstallment(t, b.tenantID, a.accountID)

	store := repositories.NewConsolidatedTaxStore(pool, repositories.NewConsolidatedTaxRepository(pool, nil), outbox.NewOutboxStorePgx(pool))
	svc := taxServices.NewConsolidatedTaxService(store)

	n, err := svc.MarkInstallmentsDue(context.Background(), 30)
	require.NoError(t, err)
	assert.Equal(t, 2, n, "only the two resolvable installments transition")

	status := func(id sharedDomain.ID) string {
		var s string
		require.NoError(t, pool.QueryRow(context.Background(),
			"SELECT payment_status FROM tax.tax_installments WHERE id = $1::uuid", id.String()).Scan(&s))
		return s
	}
	assert.Equal(t, "due", status(instA.ID))
	assert.Equal(t, "due", status(instB.ID))
	assert.Equal(t, "pending", status(mismatched.ID), "tenant-mismatched installment stays pending")

	type outboxRow struct {
		tenantID, ownerID, authority string
		hasProperty                  bool
	}
	readEvent := func(instID sharedDomain.ID) (outboxRow, int) {
		var r outboxRow
		var cnt int
		require.NoError(t, pool.QueryRow(context.Background(), `
			SELECT count(*) FROM messaging.event_outbox
			WHERE event_type = $1 AND aggregate_id = $2::uuid`,
			taxDomain.EventTypeTaxInstallmentDue, instID.String()).Scan(&cnt))
		if cnt == 0 {
			return r, 0
		}
		require.NoError(t, pool.QueryRow(context.Background(), `
			SELECT tenant_id::text, COALESCE(payload->>'owner_id', ''), COALESCE(payload->>'tax_authority', ''),
			       payload ? 'property_id'
			FROM messaging.event_outbox
			WHERE event_type = $1 AND aggregate_id = $2::uuid`,
			taxDomain.EventTypeTaxInstallmentDue, instID.String()).Scan(&r.tenantID, &r.ownerID, &r.authority, &r.hasProperty))
		return r, cnt
	}

	evA, cnt := readEvent(instA.ID)
	require.Equal(t, 1, cnt)
	assert.Equal(t, a.tenantID.String(), evA.tenantID)
	assert.Equal(t, a.ownerID.String(), evA.ownerID)
	assert.Equal(t, center, evA.authority)
	assert.False(t, evA.hasProperty, "installments carry no property link")

	evB, cnt := readEvent(instB.ID)
	require.Equal(t, 1, cnt)
	assert.Equal(t, b.tenantID.String(), evB.tenantID)
	assert.Equal(t, b.ownerID.String(), evB.ownerID)
	assert.Equal(t, "Tax Authority", evB.authority, "no tax centre → fallback label")

	_, cnt = readEvent(mismatched.ID)
	assert.Equal(t, 0, cnt, "no event for an unresolvable installment")

	var empty int
	require.NoError(t, pool.QueryRow(context.Background(), `
		SELECT count(*) FROM messaging.event_outbox
		WHERE event_type = $1 AND tenant_id = '00000000-0000-0000-0000-000000000000'::uuid`,
		taxDomain.EventTypeTaxInstallmentDue).Scan(&empty))
	assert.Zero(t, empty, "never an event with an empty tenant")
}
