package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func statementInput(rows ...StatementRowInput) StatementInput {
	return StatementInput{
		TenantID: sharedDomain.NewID(), TaxpayerProfileID: sharedDomain.NewID(), OwnerID: sharedDomain.NewID(), AccountNumber: "1234567 A",
		StatementAt: time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC), TaxLabel: "Impôt Foncier", Currency: "xof", Rows: rows, CreatedBy: sharedDomain.NewID(),
	}
}

func row(year int, article string, a StatementAmounts) StatementRowInput {
	return StatementRowInput{ArticleNumber: article, CadastralReference: "TF 123", FiscalYear: year, Amounts: a}
}

func TestNewDgiAccountStatement_NormalisesAndOrdersTheRows(t *testing.T) {
	in := statementInput(
		StatementRowInput{Position: 2, ArticleNumber: "2024 000 123 456 7", FiscalYear: 2024, AccountingPost: " 908 "},
		StatementRowInput{Position: 1, FiscalYear: 2023})
	s, err := NewDgiAccountStatement(in)
	require.NoError(t, err)
	assert.Equal(t, StatementDraft, s.Status)
	assert.Equal(t, "XOF", s.Currency)
	require.Len(t, s.Rows, 2)
	assert.Equal(t, 1, s.Rows[0].Position, "rows follow the Ordre column")
	assert.Equal(t, "20240001234567", s.Rows[1].ArticleNumber, "spaces are removed")
	assert.Equal(t, "908", s.Rows[1].AccountingPost)
}

func TestNewDgiAccountStatement_Refusals(t *testing.T) {
	cases := map[string]func(*StatementInput){
		ErrCodeStatementTaxpayerRequired: func(in *StatementInput) { in.TaxpayerProfileID = sharedDomain.ID{} },
		ErrCodeStatementDateRequired:     func(in *StatementInput) { in.StatementAt = time.Time{} },
		ErrCodeStatementInvalidRow:       func(in *StatementInput) { in.Rows = []StatementRowInput{{FiscalYear: 1999}} },
		ErrCodeStatementDuplicatePos: func(in *StatementInput) {
			in.Rows = []StatementRowInput{{Position: 1, FiscalYear: 2020}, {Position: 1, FiscalYear: 2021}}
		},
		ErrCodeInvalidAmount: func(in *StatementInput) {
			in.Rows = []StatementRowInput{{FiscalYear: 2020, Amounts: StatementAmounts{Paid: -1}}}
		},
		ErrCodeInvalidArticleNumber: func(in *StatementInput) { in.Rows = []StatementRowInput{{FiscalYear: 2020, ArticleNumber: "20A4"}} },
	}
	for code, mutate := range cases {
		in := statementInput()
		mutate(&in)
		_, err := NewDgiAccountStatement(in)
		var fe *FiscalError
		require.ErrorAs(t, err, &fe, code)
		assert.Equal(t, code, fe.Code)
	}
}

func TestDgiAccountStatement_TotalRowMustEqualTheRows(t *testing.T) {
	a := StatementAmounts{Issued: 400_000, Paid: 100_000, Remaining: 300_000}
	b := StatementAmounts{Issued: 200_000, Penalties: 20_000, Remaining: 220_000}
	in := statementInput(row(2024, "20240000000001", a), row(2025, "20250000000002", b))
	in.Totals = a.Add(b)
	s, err := NewDgiAccountStatement(in)
	require.NoError(t, err)
	require.NoError(t, s.CheckRecordable())

	// A typing slip in the total row is caught, with the columns that differ.
	in.Totals.Paid++
	in.Totals.Remaining--
	s, err = NewDgiAccountStatement(in)
	require.NoError(t, err)
	err = s.CheckRecordable()
	var fe *FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, ErrCodeStatementTotalMismatch, fe.Code)
	assert.Equal(t, []string{"paid", "remaining"}, fe.Data["columns"])
}

func TestDgiAccountStatement_RecordsOnce(t *testing.T) {
	s, err := NewDgiAccountStatement(statementInput(row(2024, "", StatementAmounts{})))
	require.NoError(t, err)
	require.NoError(t, s.CheckRecordable())
	s.MarkRecorded(sharedDomain.NewID(), time.Now())
	var fe *FiscalError
	require.ErrorAs(t, s.CheckRecordable(), &fe)
	assert.Equal(t, ErrCodeStatementAlreadyRecorded, fe.Code)
	require.ErrorAs(t, s.SetContent(statementInput()), &fe, "a recorded statement is not edited")
	assert.Equal(t, ErrCodeStatementAlreadyRecorded, fe.Code)

	empty, err := NewDgiAccountStatement(statementInput())
	require.NoError(t, err)
	require.ErrorAs(t, empty.CheckRecordable(), &fe)
	assert.Equal(t, ErrCodeStatementNoRows, fe.Code)
}

func TestComparePaid_OpeningPaymentIsTheDifferenceOnly(t *testing.T) {
	// The DGI shows more: the difference is the opening payment, nothing else.
	c := ComparePaid(250_000, 100_000, 0)
	assert.Equal(t, PaidComparison{DGI: 250_000, Held: 100_000, Opening: 150_000}, c)
	// Already held: nothing to write, nothing to follow up.
	c = ComparePaid(250_000, 250_000, 0)
	assert.Zero(t, c.Opening)
	assert.Zero(t, c.MaagiMore)
	// MAAGI holds more: no write, a difference to follow up.
	c = ComparePaid(100_000, 250_000, 0)
	assert.Zero(t, c.Opening)
	assert.Equal(t, int64(150_000), c.MaagiMore)
}

func TestComparePaid_RenterWithholdingAwaitingItsProofComesFirst(t *testing.T) {
	c := ComparePaid(250_000, 100_000, 80_000)
	assert.Equal(t, int64(80_000), c.WithholdingPending, "booked by the DGI, proof pending")
	assert.Equal(t, int64(70_000), c.Opening)
	// More withholding awaited than the DGI shows extra: all of it is explained, nothing is written.
	c = ComparePaid(250_000, 100_000, 400_000)
	assert.Equal(t, int64(150_000), c.WithholdingPending)
	assert.Zero(t, c.Opening)
}

func TestApplyByDueDate(t *testing.T) {
	d := func(m time.Month) time.Time { return time.Date(2024, m, 15, 0, 0, 0, 0, time.UTC) }
	a, b, c := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	rooms := []InstalmentRoom{{ID: c, DueDate: d(9), Number: 3, Room: 100}, {ID: a, DueDate: d(3), Number: 1, Room: 100}, {ID: b, DueDate: d(6), Number: 2, Room: 40}}
	applied, left := ApplyByDueDate(rooms, 160)
	assert.Equal(t, []PaymentApplication{{a, 100}, {b, 40}, {c, 20}}, applied)
	assert.Zero(t, left)
	applied, left = ApplyByDueDate(rooms, 500)
	assert.Len(t, applied, 3)
	assert.Equal(t, int64(260), left, "what fits no instalment is left over")
	applied, left = ApplyByDueDate(nil, 10)
	assert.Empty(t, applied)
	assert.Equal(t, int64(10), left)
}

func TestInstalmentSplit_InYearMovesTheDates(t *testing.T) {
	s := InstalmentSplit{TaxpayerCategory: "individual", Percentages: []int{50, 50}, Dates: []string{"2026-02-28", "2024-02-29"}}
	moved, err := s.InYear(2019)
	require.NoError(t, err)
	assert.Equal(t, []string{"2019-02-28", "2019-02-28"}, moved.Dates, "29 February in a common year falls back to 28")
	assert.Equal(t, []int{50, 50}, moved.Percentages)
	assert.Equal(t, []string{"2026-02-28", "2024-02-29"}, s.Dates, "the original is untouched")
}

func TestNormalizeCadastralReference(t *testing.T) {
	assert.Equal(t, "TF12345", NormalizeCadastralReference("tf 123-45"))
	assert.Equal(t, NormalizeCadastralReference("TF 123.45"), NormalizeCadastralReference("tf_123/45"))
}

func TestAccountStatementRecordedEvent(t *testing.T) {
	s, err := NewDgiAccountStatement(statementInput(row(2024, "20240000000001", StatementAmounts{Issued: 1})))
	require.NoError(t, err)
	dossier := sharedDomain.NewID()
	s.Rows[0].DossierID, s.Rows[0].Match, s.Rows[0].OpeningPayment = &dossier, MatchArticle, 500
	s.Rows[0].AddDifference(DiffRemainingGap, 10, 20)
	e := NewAccountStatementRecordedEvent(s, sharedDomain.NewID())
	assert.Equal(t, "tax.account_statement.recorded", e.GetEventType())
	assert.Equal(t, s.ID.String(), e.Payload["statement_id"])
	rows := e.Payload["rows"].([]map[string]any)
	require.Len(t, rows, 1)
	assert.Equal(t, MatchArticle, rows[0]["match"])
	assert.Equal(t, []string{DiffRemainingGap}, rows[0]["differences"])
}
