package processors

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

type fakeOpeningCreditSeeder struct {
	calls    int
	clientID domain.ID
	amount   int64
}

func (f *fakeOpeningCreditSeeder) SeedRenterOpeningCredit(_ context.Context, _, _, clientID domain.ID, amount domain.Money, _ time.Time, _ string) error {
	f.calls++
	f.clientID = clientID
	f.amount = amount.Amount
	return nil
}

func openingRow(balance string) map[string]string {
	return map[string]string{
		"renter_code": "RNT-1", "balance": balance, "currency": "XOF",
		"as_of_date": "2025-12-31", "legacy_renter_id": "657", "legacy_unit_id": "261",
	}
}

func TestOpeningBalance_Positive_CreatesArrearsInvoice(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("SOLDE-1")}
	seeder := &fakeOpeningCreditSeeder{}
	p := NewRenterOpeningBalanceImportProcessor(writer, fakeClientResolver{client: resolvedClient()}, seeder)

	res, err := p.ProcessRecord(context.Background(), openingRow("150000"), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, 1, writer.calls, "positive balance → opening-balance invoice")
	assert.Equal(t, 0, seeder.calls, "no credit seeded for a positive balance")
	assert.Equal(t, financialDomain.BillingRoleOpeningBalance, writer.lastSpec.BillingRole)
	require.NotNil(t, writer.lastSpec.TotalAmount)
	assert.Equal(t, int64(150000), writer.lastSpec.TotalAmount.Amount)
	assert.Contains(t, writer.lastSpec.LegacyID, "SOLDE-20251231-657-261")
}

func TestOpeningBalance_Negative_SeedsCredit(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("")}
	seeder := &fakeOpeningCreditSeeder{}
	client := resolvedClient()
	p := NewRenterOpeningBalanceImportProcessor(writer, fakeClientResolver{client: client}, seeder)

	res, err := p.ProcessRecord(context.Background(), openingRow("-280000"), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, 0, writer.calls, "no invoice for a negative balance")
	assert.Equal(t, 1, seeder.calls, "negative balance → credit seeded")
	assert.Equal(t, int64(280000), seeder.amount, "credit seeded as the absolute value")
	assert.Equal(t, client.ClientID, seeder.clientID)
}

func TestOpeningBalance_Zero_Skips(t *testing.T) {
	writer := &fakeInvoiceWriter{}
	seeder := &fakeOpeningCreditSeeder{}
	p := NewRenterOpeningBalanceImportProcessor(writer, fakeClientResolver{client: resolvedClient()}, seeder)

	res, err := p.ProcessRecord(context.Background(), openingRow("0"), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
	assert.Equal(t, 0, writer.calls)
	assert.Equal(t, 0, seeder.calls)
}
