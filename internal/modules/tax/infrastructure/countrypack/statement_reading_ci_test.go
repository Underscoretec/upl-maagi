package countrypack

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxdomain "maagi/internal/modules/tax/domain"
)

// The fixture follows the layout pdftotext gives the DGI's downloaded statement; the taxpayer, numbers and receipts are
// made up.
func TestIvoryCoastStatementReader_ReadsTheFourParts(t *testing.T) {
	raw, err := os.ReadFile("testdata/ci_account_statement.txt")
	require.NoError(t, err)
	reader, ok := StatementReaderFor("ci")
	require.True(t, ok)
	s, err := reader.ParseStatement(string(raw))
	require.NoError(t, err)

	assert.Equal(t, time.Date(2026, 11, 10, 9, 15, 42, 0, time.UTC), s.StatementAt)
	assert.Equal(t, "9999999Z", s.AccountNumber)
	assert.Equal(t, "SCI EXEMPLE LAGUNE", s.TaxpayerName)
	assert.Equal(t, "Impôt Foncier", s.TaxLabel)

	// Part 1: four rows across two pages (the repeated header is skipped), one without cadastral reference.
	require.Len(t, s.Rows, 4)
	assert.Equal(t, taxdomain.StatementRowInput{Position: 1, ArticleNumber: "2019900000001", CadastralReference: "TF/001", AccountingPost: "905",
		AccountingPostName: "Impôts fonciers Exemple", FiscalYear: 2019,
		Amounts: taxdomain.StatementAmounts{Issued: 500000, Paid: 200000, Remaining: 300000}}, s.Rows[0])
	assert.Equal(t, "20219900000024", s.Rows[1].ArticleNumber, "article numbers of 14 digits")
	assert.Equal(t, "", s.Rows[3].CadastralReference)
	assert.Equal(t, "905", s.Rows[3].AccountingPost)
	assert.Equal(t, int64(1200000), s.Rows[2].Amounts.Issued)
	assert.Equal(t, taxdomain.StatementAmounts{Issued: 3000000, Paid: 1950000, Remaining: 1200000}, s.Totals)

	// Part 2: three payments, a mode of two words, dates and receipts.
	require.Len(t, s.Payments, 3)
	p := s.Payments[1]
	assert.Equal(t, "Virement bancaire", p.PaymentMode)
	assert.Equal(t, "QUIT23050800002", p.ReceiptNumber)
	assert.Equal(t, time.Date(2023, 5, 5, 0, 0, 0, 0, time.UTC), *p.OrderedOn)
	assert.Equal(t, time.Date(2023, 5, 8, 0, 0, 0, 0, time.UTC), *p.SettledOn)
	assert.Equal(t, int64(300000), p.Amount)
	assert.Equal(t, int64(1450000), s.PaymentsTotal)

	// Parts 3 and 4.
	require.Len(t, s.Withholdings, 2)
	applied, unapplied := s.Withholdings[0], s.Withholdings[1]
	assert.Equal(t, 3, applied.Part)
	assert.Equal(t, "2023990000003", applied.ArticleNumber)
	assert.Equal(t, "8888888Y", applied.PayerAccountNumber)
	assert.Equal(t, "SOCIETE LOCATAIRE SA", applied.PayerName)
	assert.Equal(t, "QUIT24011500009", applied.ReceiptNumber)
	assert.Equal(t, int64(120000), applied.AppliedAmount)
	assert.Equal(t, 4, unapplied.Part)
	assert.Equal(t, "IPR002", unapplied.Code)
	assert.Equal(t, "905", unapplied.AccountingPost)
	assert.Equal(t, int64(60000), unapplied.RemainingAmount)

	// The 2021 row shows more paid than issued with nothing remaining: consistent (no credit printed). Every row adds up.
	assert.NotContains(t, s.Issues, "row_inconsistent")
	assert.NotContains(t, s.Issues, "rows_total_mismatch")
	assert.NotContains(t, s.Issues, "payments_total_mismatch")
}

func TestIvoryCoastStatementReader_FlagsWhatDoesNotAddUp(t *testing.T) {
	text := `FICHE DE COMPTE      IMPOT: Impôt Foncier
Date   01/12/2026 10:00:00
PARTIE 1 - DETAIL DES EMISSIONS
   1     2019900000001       TF/001       905     Impôts fonciers Exemple       2019     806 400     0     0     0     447 000     0     582 900
        TOTAL GENERAL DES EMISSIONS     806 400     0     0     0     447 000     0     500 000
PARTIE 2 - DETAIL DES REGLEMENTS
   1     2019900000001     CHB1     Chèque     11/02/2021     11/02/2021     QUIT1     223 500     0
        TOTAL GENERAL DES REGLEMENTS     300 000     0
`
	s, err := ivoryCoastStatementReader{}.ParseStatement(text)
	require.NoError(t, err)
	assert.Contains(t, s.Issues, "row_inconsistent", "issued less paid is not the remaining printed")
	assert.Contains(t, s.Issues, "rows_total_mismatch")
	assert.Contains(t, s.Issues, "payments_total_mismatch")
	require.Len(t, s.Rows, 1)
	assert.Equal(t, int64(582900), s.Rows[0].Amounts.Remaining, "kept as printed")
}

func TestIvoryCoastStatementReader_NineColumnsAndRefusals(t *testing.T) {
	text := `FICHE DE COMPTE      IMPOT: Impôt Foncier
PARTIE 1 - DETAIL DES EMISSIONS
   1     2024990000001       TF/9       908     Recette Exemple     2024     400 000     0     30 000     20 000     10 000     0     0     0     400 000
        TOTAL GENERAL DES EMISSIONS     400 000     0     30 000     20 000     10 000     0     0     0     400 000
`
	s, err := ivoryCoastStatementReader{}.ParseStatement(text)
	require.NoError(t, err)
	require.Len(t, s.Rows, 1)
	assert.Equal(t, taxdomain.StatementAmounts{Issued: 400000, Penalties: 30000, Relief: 20000, Allowances: 10000, Remaining: 400000}, s.Rows[0].Amounts)
	assert.Contains(t, s.Issues, "date_unreadable")

	_, err = ivoryCoastStatementReader{}.ParseStatement("QUITTANCE N° 123")
	var fe *taxdomain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxdomain.ErrCodeStatementUnreadable, fe.Code)

	_, ok := StatementReaderFor("SN")
	assert.False(t, ok)
}
