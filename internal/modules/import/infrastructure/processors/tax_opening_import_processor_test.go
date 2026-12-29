package processors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/domain"
)

type fakeOpeningApplier struct {
	rows []taxServices.OpeningRow
	err  error
}

func (f *fakeOpeningApplier) ApplyRow(_ context.Context, _ domain.ID, row taxServices.OpeningRow, _ domain.ID) (*taxServices.OpeningResult, error) {
	f.rows = append(f.rows, row)
	if f.err != nil {
		return nil, f.err
	}
	return &taxServices.OpeningResult{DossierID: domain.NewID(), Created: []string{"tax_file"}}, nil
}
func (f *fakeOpeningApplier) Currency(context.Context, domain.ID) string { return "XOF" }

func TestOpeningAmount(t *testing.T) {
	for in, want := range map[string]int64{"150 000": 150000, "150 000 FCFA": 150000, "150 000": 150000, "0": 0, "1234,5": 1235} {
		got, err := openingAmount(in, "XOF")
		require.NoError(t, err, in)
		assert.Equal(t, want, *got, in)
	}
	eur, err := openingAmount("12,50", "EUR")
	require.NoError(t, err)
	assert.Equal(t, int64(1250), *eur, "minor units follow the currency")
	none, err := openingAmount("  ", "XOF")
	require.NoError(t, err)
	assert.Nil(t, none, "empty is not given")
	_, err = openingAmount("abc", "XOF")
	assert.Error(t, err)
}

func TestTaxOpeningImport_ValidatesAndApplies(t *testing.T) {
	owner := domain.NewID()
	applier := &fakeOpeningApplier{}
	p := NewTaxOpeningImportProcessor(applier, TaxOpeningLookups{
		OwnerByCode: func(context.Context, domain.ID, string) (*domain.ID, error) { return &owner, nil },
		Country:     func(context.Context, domain.ID) string { return "CI" },
	})
	errs := p.ValidateRecord(context.Background(), map[string]string{"fiscal_year": "20x6", "notice_total": "abc"})
	cols := map[string]bool{}
	for _, e := range errs {
		cols[e.Column] = true
	}
	assert.True(t, cols["owner_code"] && cols["fiscal_year"] && cols["notice_total"])

	res, err := p.ProcessRecord(context.Background(), map[string]string{
		"owner_code": "P-1", "fiscal_year": "2026", "taxpayer_account": "1234567 A", "notice_total": "288 000", "arrears": "60 000",
		"paid_to_date": "80 000", "paid_to_date_on": "2026-08-24", "internal_notes": " Notice requested ",
	}, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionCreated, res.Action)
	require.Len(t, applier.rows, 1)
	r := applier.rows[0]
	assert.Equal(t, owner, r.OwnerID)
	assert.Equal(t, "CI", r.Country)
	assert.Equal(t, int64(288000), *r.NoticeTotal)
	assert.Equal(t, int64(60000), *r.Arrears)
	assert.Nil(t, r.Penalties)
	assert.Equal(t, "Notice requested", r.InternalNotes)
	require.NotNil(t, r.PaidToDateOn)

	// A refusal from the tax module comes back as the row's error with its code.
	applier.err = &taxServicesOpeningErr{}
	res, err = p.ProcessRecord(context.Background(), map[string]string{"owner_code": "P-1", "fiscal_year": "2026"}, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.False(t, res.Success)
	require.Len(t, res.ProcessingErrors, 1)
}

// taxServicesOpeningErr is an error that is not a tax refusal (reported as a database error).
type taxServicesOpeningErr struct{}

func (*taxServicesOpeningErr) Error() string { return "boom" }
