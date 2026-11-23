//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// GORM-exit: validates the ConsolidatedTaxStore's write-with-outbox unit of work now runs on pgx
// (RunInTenantTx + SaveEventCtx) — the account write and the outbox insert commit in ONE tenant tx
// (FORCE RLS), replacing the GORM path where the write ran outside the outbox tx. Proves atomicity
// by asserting both the tax_accounts row AND the messaging.event_outbox row land.
func TestConsolidatedTaxStore_CreateTaxAccountWithEvents_Outbox(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := NewConsolidatedTaxRepository(pool, nil)
	store := NewConsolidatedTaxStore(pool, repo, outbox.NewOutboxStorePgx(pool))
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	now := time.Now().UTC().Truncate(time.Second)

	acc := &taxDomain.TaxAccount{
		PropertyID:        propertyID,
		OwnerID:           ownerID,
		TaxIdentifier:     "NCC-STORE-1",
		Status:            taxDomain.TaxAccountStatus("active"),
		Country:           "SN",
		PaymentSchedule:   taxDomain.PaymentScheduleType("quarterly"),
		Currency:          "XOF",
		Language:          "fr",
		LegalSystem:       taxDomain.LegalSystemType("civil_law"),
		CurrentAssessment: sharedDomain.Money{Amount: 1200000, Currency: "XOF"},
		YearlyTaxAmount:   sharedDomain.Money{Amount: 1200000, Currency: "XOF"},
		CurrentTaxYear:    2026,
		TaxPeriodStart:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		TaxPeriodEnd:      time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		IsCompliant:       true,
		ComplianceScore:   100,
	}
	acc.ID = sharedDomain.NewID()
	acc.TenantID = tenantID
	acc.CreatedBy = userID
	acc.UpdatedBy = userID
	acc.Version = 1
	acc.CreatedAt = now
	acc.UpdatedAt = now
	acc.AddEvent(taxDomain.NewTaxAccountCreatedEvent(
		acc.ID, propertyID, ownerID, tenantID, userID,
		"NCC-STORE-1", "SN", taxDomain.PaymentScheduleType("quarterly"),
		sharedDomain.Money{Amount: 1200000, Currency: "XOF"}, 2026,
	))

	require.NoError(t, store.CreateTaxAccountWithEvents(ctx, acc))

	// The account row landed...
	got, err := repo.GetTaxAccountByID(ctx, acc.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "NCC-STORE-1", got.TaxIdentifier)

	// ...and so did its outbox event, in the same tx. Query as the (superuser) clone role to
	// bypass RLS and see the row regardless of tenant GUC.
	var cnt int
	require.NoError(t, pool.QueryRow(context.Background(),
		"SELECT count(*) FROM messaging.event_outbox WHERE tenant_id = $1::uuid",
		tenantID.String()).Scan(&cnt))
	assert.GreaterOrEqual(t, cnt, 1, "outbox event written atomically with the account")

	// Pending events were cleared after the flush.
	assert.Empty(t, acc.GetEvents(), "events cleared after CreateTaxAccountWithEvents")
}
