package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// These unit tests cover what the opening-balance seeder does WITHOUT a database:
// the pure invoice composition (buildOpeningBalanceInvoice) and the pre-tx
// zero-amount guard in Seed (which returns before the pgx write). The atomic
// write itself — idempotency probe + gap-free number reservation + insert +
// invoice.created emission on ONE database.RunInTenantTx — is covered end-to-end
// by the sqlc_pilot opening-balance write integration test. Persistence is
// pgx-only (Phase 0 — §5.5a); there is no GORM write path to unit-test.

func sampleOpeningBalanceInput() SeedOpeningBalanceInput {
	return SeedOpeningBalanceInput{
		TenantID:    sharedDomain.NewID(),
		By:          sharedDomain.NewID(),
		LeaseID:     sharedDomain.NewID(),
		ClientID:    sharedDomain.NewID(),
		ClientName:  "Global Expertises",
		ClientEmail: "gext@example.com",
		LeaseType:   "residential",
		Amount:      sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
		AsOf:        time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC),
	}
}

func TestBuildOpeningBalanceInvoice_ComposesIssuedInvoice(t *testing.T) {
	inv, err := buildOpeningBalanceInvoice(sampleOpeningBalanceInput())
	require.NoError(t, err)
	require.NotNil(t, inv)

	assert.Equal(t, domain.BillingRoleOpeningBalance, inv.BillingRole)
	assert.Equal(t, domain.InvoiceStatusSent, inv.Status) // issued (dunnable receivable)
	assert.Equal(t, domain.InvoiceTypeRental, inv.Type)
	require.NotNil(t, inv.LeaseID)
	require.Len(t, inv.Items, 1)
	assert.Equal(t, int64(150_000), inv.TotalAmount.Amount, "opening-balance total = the arrears amount")
	// carried-forward arrears are not rent MAAGI brokered — no owner/agency legs
	assert.False(t, inv.Items[0].CommissionEligible)
}

func TestSeedOpeningBalance_ZeroAmount_NoOp(t *testing.T) {
	// nil tx/writer is deliberate: the non-positive-amount guard returns before
	// the unit-of-work, so neither is touched. If the guard regressed,
	// g.tx.WithinTenantTx on the nil TxManager would panic — so a passing test
	// also proves the guard fired.
	g := NewOpeningBalanceGenerator(nil, nil)

	in := sampleOpeningBalanceInput()
	in.Amount = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")

	inv, err := g.Seed(context.Background(), in)
	require.NoError(t, err)
	assert.Nil(t, inv, "no arrears → nothing seeded (account opens at 0)")
}
