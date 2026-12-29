package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func onDay(y int, m time.Month, d int) *time.Time {
	t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func (h *stmtHarness) createWithPayments(rows []StatementRowRequest, payments []StatementPaymentRequest) *StatementResponse {
	var total StatementAmountsRequest
	for _, r := range rows {
		total = addAmounts(total, r.StatementAmountsRequest)
	}
	res, err := h.svc.Create(context.Background(), h.mem.tenant, "CI", CreateStatementRequest{TaxpayerProfileID: &h.profile, AccountNumber: "1234567 A",
		StatementAt: time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC), TaxLabel: "Impôt Foncier", Total: total, Rows: rows, Payments: payments}, h.user)
	require.NoError(h.t, err)
	return res
}

func TestRecordStatement_Part2PaymentsBecomeDatedPaymentsWithTheirReceipts(t *testing.T) {
	h := newStmtHarness(t)
	file := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	res := h.record(h.createWithPayments(
		[]StatementRowRequest{stmtRow(2024, "20240000000001", 400_000, 300_000, 100_000)},
		[]StatementPaymentRequest{
			{ArticleNumber: "2024 0000 0000 01", PaymentMode: "Chèque", OrderedOn: onDay(2024, 3, 8), SettledOn: onDay(2024, 3, 10), ReceiptNumber: "quit 24 001", Amount: 200_000},
			{ArticleNumber: "20240000000001", PaymentMode: "Virement", OrderedOn: onDay(2024, 6, 12), ReceiptNumber: "QUIT24002", Amount: 100_000},
			{ArticleNumber: "20259999999999", ReceiptNumber: "QUIT25009", Amount: 50_000},
		}).ID)

	require.Len(t, res.Payments, 3)
	assert.Equal(t, domain.PaymentLineRecorded, res.Payments[0].Match)
	assert.Equal(t, "QUIT24001", res.Payments[0].ReceiptNumber, "receipt numbers are compared without spaces, in upper case")
	assert.Equal(t, domain.PaymentLineRecorded, res.Payments[1].Match)
	assert.Equal(t, domain.PaymentLineUnmatched, res.Payments[2].Match, "no row of the statement for that notice")
	assert.Zero(t, res.Rows[0].OpeningPayment, "Part 2 explains everything paid")
	assert.Equal(t, []int64{100_000, 100_000, 100_000, 0}, h.paidByInstalment(file))

	var dated []time.Time
	receipts := map[string]int64{}
	for _, p := range h.mem.payments {
		if p.Source == domain.PaymentSourceDgiStatement {
			dated = append(dated, p.PaidOn)
			receipts[p.ReceiptNumber] += p.Amount
			assert.Equal(t, domain.ReceiptStatement, p.ReceiptStatus)
		}
	}
	assert.Equal(t, map[string]int64{"QUIT24001": 200_000, "QUIT24002": 100_000}, receipts)
	assert.Contains(t, dated, time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC), "dated at the settlement date")
	assert.Contains(t, dated, time.Date(2024, 6, 12, 0, 0, 0, 0, time.UTC), "or the order date when no settlement date is printed")
}

func TestRecordStatement_Part2LinesMAAGIHoldsAreMatchedAndTheRestIsTheOpeningPayment(t *testing.T) {
	h := newStmtHarness(t)
	file := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	// MAAGI holds a payment of 150 000 under receipt QUIT24001 (a Payment Center payment with its receipt).
	h.mem.payThroughCenter(file, 1, 100_000)
	h.mem.payThroughCenter(file, 2, 50_000)
	h.mem.receiptNumbers = map[sharedDomain.ID]map[string]int64{file: {"QUIT24001": 150_000}}

	res := h.record(h.createWithPayments(
		[]StatementRowRequest{stmtRow(2024, "20240000000001", 400_000, 350_000, 50_000)},
		[]StatementPaymentRequest{
			{ArticleNumber: "20240000000001", SettledOn: onDay(2024, 3, 10), ReceiptNumber: "QUIT24001", Amount: 200_000},
			{ArticleNumber: "20240000000001", SettledOn: onDay(2024, 9, 1), ReceiptNumber: "QUIT24003", Amount: 100_000},
		}).ID)

	first, second := res.Payments[0], res.Payments[1]
	assert.Equal(t, domain.PaymentLineExisting, first.Match)
	require.Len(t, first.Differences, 1)
	assert.Equal(t, domain.DiffPaymentAmountMismatch, first.Differences[0].Code)
	assert.Equal(t, int64(200_000), first.Differences[0].DGIAmount)
	assert.Equal(t, int64(150_000), first.Differences[0].MAAGIAmount)
	assert.Contains(t, codes(res.Rows[0]), domain.DiffPaymentAmountMismatch, "on the row too, for its task")
	assert.Equal(t, domain.PaymentLineRecorded, second.Match)
	require.NotNil(t, second.PaymentID)
	// DGI 350 000 paid, MAAGI held 150 000: 100 000 from QUIT24003, the 100 000 left without detail is the opening payment.
	assert.Equal(t, int64(100_000), res.Rows[0].OpeningPayment)
	assert.Equal(t, []int64{100_000, 100_000, 100_000, 50_000}, h.paidByInstalment(file))
}

func TestRecordStatement_ARowThatDoesNotAddUpIsKeptAndFlagged(t *testing.T) {
	h := newStmtHarness(t)
	h.mem.addDossier(h.owner, h.profile, h.asset, 2019, "20190000000001", 806_400)
	res := h.record(h.create(stmtRow(2019, "20190000000001", 806_400, 447_000, 582_900)).ID)
	require.NotEmpty(t, res.Rows[0].Differences)
	d := res.Rows[0].Differences[0]
	assert.Equal(t, domain.DiffRowInconsistent, d.Code)
	assert.Equal(t, int64(582_900), d.DGIAmount, "the remaining printed")
	assert.Equal(t, int64(359_400), d.MAAGIAmount, "issued less paid")
	assert.Equal(t, int64(582_900), res.Rows[0].Remaining, "kept as printed")
}

type fakeStatementFiles struct{ data []byte }

func (f fakeStatementFiles) Read(context.Context, sharedDomain.ID, sharedDomain.ID) ([]byte, error) {
	if f.data == nil {
		return nil, errors.New("no file")
	}
	return f.data, nil
}

type fakeStatementReader struct{ parsed domain.ParsedStatement }

func (f fakeStatementReader) ParseStatement(string) (domain.ParsedStatement, error) { return f.parsed, nil }

func TestReadFile_FillsTheDraftFromItsFile(t *testing.T) {
	h := newStmtHarness(t)
	parsed := domain.ParsedStatement{
		StatementAt: time.Date(2026, 11, 10, 9, 15, 42, 0, time.UTC), AccountNumber: "1234567A", TaxpayerName: "SCI EXEMPLE", TaxLabel: "Impôt Foncier",
		Totals: domain.StatementAmounts{Issued: 500_000, Paid: 200_000, Remaining: 300_000},
		Rows: []domain.StatementRowInput{{Position: 1, ArticleNumber: "2019900000001", AccountingPost: "905", FiscalYear: 2019,
			Amounts: domain.StatementAmounts{Issued: 500_000, Paid: 200_000, Remaining: 300_000}}},
		Payments: []domain.StatementPaymentInput{{Position: 1, ArticleNumber: "2019900000001", ReceiptNumber: "QUIT1", Amount: 200_000, SettledOn: onDay(2021, 2, 1)}},
		Withholdings: []domain.StatementWithholdingInput{{Part: 4, Position: 1, Code: "IPR2", PayerAccountNumber: "8888888y", InitialAmount: 60_000, RemainingAmount: 60_000}},
		Issues: []string{"row_inconsistent"},
	}
	ctx := context.Background()
	h.svc.WithReading(StatementReading{
		Files: fakeStatementFiles{data: []byte("%PDF")}, Text: func([]byte) (string, error) { return "FICHE DE COMPTE", nil },
		ReaderFor: func(c string) (domain.StatementReader, bool) { return fakeStatementReader{parsed: parsed}, c == "CI" },
	})

	draft := h.create(stmtRow(2024, "", 1, 0, 1))
	_, err := h.svc.Update(ctx, h.mem.tenant, draft.ID, UpdateStatementRequest{Action: "read_file"}, h.user)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementFileRequired, fe.Code, "a draft without its file has nothing to read")

	fileID := sharedDomain.NewID()
	_, err = h.svc.Update(ctx, h.mem.tenant, draft.ID, UpdateStatementRequest{FileID: &fileID}, h.user)
	require.NoError(t, err)
	res, err := h.svc.Update(ctx, h.mem.tenant, draft.ID, UpdateStatementRequest{Action: "read_file"}, h.user)
	require.NoError(t, err)
	assert.True(t, res.ReadFromFile)
	assert.Equal(t, "SCI EXEMPLE", res.TaxpayerName)
	assert.Equal(t, parsed.StatementAt, res.StatementAt)
	require.Len(t, res.Rows, 1)
	assert.Equal(t, 2019, res.Rows[0].FiscalYear)
	require.Len(t, res.Payments, 1)
	assert.Equal(t, "QUIT1", res.Payments[0].ReceiptNumber)
	require.Len(t, res.Withholdings, 1)
	assert.Equal(t, "8888888Y", res.Withholdings[0].PayerAccountNumber)
	assert.Equal(t, []string{"row_inconsistent"}, res.ReadIssues)
	assert.Equal(t, domain.StatementDraft, res.Status, "the agent reviews, then records")

	// A file of another taxpayer's account is refused.
	h.mem.statements[draft.ID].Status = domain.StatementDraft
	profiles := memProfiles{p: &domain.PropertyTaxAccount{OwnerID: h.owner, JurisdictionCode: "CI", AccountNumberEncrypted: []byte("7654321B")}}
	profiles.p.ID = h.profile
	h.svc.profiles = profiles
	_, err = h.svc.Update(ctx, h.mem.tenant, draft.ID, UpdateStatementRequest{Action: "read_file"}, h.user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementAccountNumberMismatch, fe.Code)
}

func TestReadFile_UnavailableWithoutAReader(t *testing.T) {
	h := newStmtHarness(t)
	draft := h.create(stmtRow(2024, "", 1, 0, 1))
	_, err := h.svc.Update(context.Background(), h.mem.tenant, draft.ID, UpdateStatementRequest{Action: "read_file"}, h.user)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementReadingUnavailable, fe.Code)
}
