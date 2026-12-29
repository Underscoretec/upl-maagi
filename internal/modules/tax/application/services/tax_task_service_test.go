package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeTaxTaskRecords struct {
	statements []interfaces.StatementNeedingFile
	diffs      []interfaces.OpenStatementDifference
	payments   []interfaces.PaymentAwaitingReceipt
	taxpayers  []interfaces.TaxpayerWithoutAccountNumber
	year       int
}

func (f *fakeTaxTaskRecords) StatementsWithoutFile(context.Context, sharedDomain.ID) ([]interfaces.StatementNeedingFile, error) {
	return f.statements, nil
}
func (f *fakeTaxTaskRecords) OpenStatementDifferences(context.Context, sharedDomain.ID) ([]interfaces.OpenStatementDifference, error) {
	return f.diffs, nil
}
func (f *fakeTaxTaskRecords) PaymentsWithoutReceipt(context.Context, sharedDomain.ID) ([]interfaces.PaymentAwaitingReceipt, error) {
	return f.payments, nil
}
func (f *fakeTaxTaskRecords) TaxpayersWithoutAccountNumber(_ context.Context, _ sharedDomain.ID, year int) ([]interfaces.TaxpayerWithoutAccountNumber, error) {
	f.year = year
	return f.taxpayers, nil
}

type recordingSink struct{ wanted []TaxTaskSpec }

func (r *recordingSink) SyncTaxTasks(_ context.Context, _ sharedDomain.ID, wanted []TaxTaskSpec) error {
	r.wanted = wanted
	return nil
}

func TestTaxTaskService_WantsOneTaskPerRecordThatNeedsWork(t *testing.T) {
	statement, row, disbursement, payment, dossier, profile := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	sent := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	records := &fakeTaxTaskRecords{
		statements: []interfaces.StatementNeedingFile{{StatementID: statement, OwnerName: "Owner A", StatementAt: sent}},
		diffs: []interfaces.OpenStatementDifference{{RowID: row, StatementID: statement, Position: 3, FiscalYear: 2024,
			Codes: []string{"remaining_gap"}, DossierID: &dossier, OwnerName: "Owner A", FileMissing: true}},
		payments: []interfaces.PaymentAwaitingReceipt{
			{Kind: "payment_center", Key: disbursement, PaidAt: sent, PaymentCount: 3, Amount: 300000, Currency: "XOF", AccountingPost: "908", OwnerCount: 2},
			{Kind: "owner", Key: payment, PaidAt: sent, PaymentCount: 1, Amount: 50000, Currency: "XOF", DossierID: &dossier},
		},
		taxpayers: []interfaces.TaxpayerWithoutAccountNumber{{TaxpayerProfileID: profile, OwnerName: "Owner B", DossierCount: 2}},
	}
	sink := &recordingSink{}
	svc := NewTaxTaskService(records, sink)
	svc.now = func() time.Time { return time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC) }
	require.NoError(t, svc.Sync(context.Background(), sharedDomain.NewID()))
	assert.Equal(t, 2026, records.year, "taxpayer account numbers are checked for the current year's tax files")

	byKey := map[string]TaxTaskSpec{}
	for _, w := range sink.wanted {
		byKey[w.Key] = w
	}
	require.Len(t, byKey, 5)

	file := byKey["statement_file_missing:"+statement.String()]
	assert.Equal(t, "tax_account_statement", file.RelatedEntityType)
	assert.Equal(t, statement, *file.RelatedEntityID)

	diff := byKey["statement_difference:"+row.String()]
	assert.Equal(t, statement, *diff.RelatedEntityID, "a difference opens on its statement")
	assert.Equal(t, true, diff.Params["file_missing"])
	assert.Equal(t, dossier.String(), diff.Params["dossier_id"])

	center := byKey["receipt_to_collect:payment_center:"+disbursement.String()]
	assert.Equal(t, "disbursement", center.RelatedEntityType)
	require.NotNil(t, center.DueAt)
	assert.Equal(t, sent.Add(14*24*time.Hour), *center.DueAt, "a receipt task is due 14 days after the payment")

	owner := byKey["receipt_to_collect:owner:"+payment.String()]
	assert.Equal(t, "tax_file", owner.RelatedEntityType)
	assert.Equal(t, dossier, *owner.RelatedEntityID)

	account := byKey["taxpayer_account_missing:"+profile.String()]
	assert.Equal(t, "high", account.Priority)
	assert.Equal(t, "tax_taxpayer", account.RelatedEntityType)
	for _, w := range sink.wanted {
		assert.Equal(t, w.Kind, w.Params["kind"])
	}
}

func TestTaxTaskService_NothingToDoClosesEverything(t *testing.T) {
	sink := &recordingSink{wanted: []TaxTaskSpec{{Key: "stale"}}}
	require.NoError(t, NewTaxTaskService(&fakeTaxTaskRecords{}, sink).Sync(context.Background(), sharedDomain.NewID()))
	assert.Empty(t, sink.wanted, "an empty wanted set closes the open tax tasks")
}

func TestTaxTaskService_FailsLoudWithoutTheTasksModule(t *testing.T) {
	assert.Error(t, NewTaxTaskService(&fakeTaxTaskRecords{}, nil).Sync(context.Background(), sharedDomain.NewID()))
}
