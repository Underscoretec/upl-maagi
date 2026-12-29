package domain

import (
	"sort"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// dgi_statement_parts.go — the expanded DGI account statement (property tax redesign P0.5d). Besides the rows per
// notice (Part 1), a statement downloaded from the DGI prints:
//   - Part 2, each payment per notice: reference, mode, order and settlement dates, receipt number, amount, amount in
//     progress. Recording turns a payment MAAGI does not hold into a dated payment with its receipt number.
//   - Part 3, tax withheld at source (IPR) the DGI applied to notices, with the payer (a renter) and the receipt.
//   - Part 4, withheld tax the DGI has not yet applied to a notice.
// Older payments may appear in Part 1's paid column with no detail in Part 2 (only electronically booked payments
// are listed), and a row's own figures do not always agree: the statement is kept as printed and the gap shown.

// Outcomes of a Part 2 payment line once the statement is recorded.
const (
	// PaymentLineExisting: MAAGI already holds a payment with this receipt number for the notice.
	PaymentLineExisting = "existing"
	// PaymentLineRecorded: recorded as a dated payment (source dgi_statement) with its receipt number.
	PaymentLineRecorded = "recorded"
	// PaymentLineOpening: the notice's tax file already holds what the DGI shows paid; nothing written.
	PaymentLineOpening = "opening"
	// PaymentLineUnmatched: no tax file for the line's notice.
	PaymentLineUnmatched = "unmatched"
)

// Differences of the expanded statement (the frontend words them).
const (
	// DiffRowInconsistent: the row's own figures do not agree (issued + penalties − relief − allowances − transfers −
	// paid is not the remaining printed). DGIAmount is the remaining printed, MAAGIAmount the remaining computed.
	DiffRowInconsistent = "row_inconsistent"
	// DiffPaymentAmountMismatch: MAAGI holds the receipt number for another amount (DGIAmount the line's, MAAGIAmount
	// MAAGI's).
	DiffPaymentAmountMismatch = "payment_amount_mismatch"
)

// Error codes of the expanded statement.
const (
	ErrCodeStatementInvalidPayment     = "tax.statement.invalid_payment"
	ErrCodeStatementInvalidWithholding = "tax.statement.invalid_withholding"
	// ErrCodeStatementUnreadable: the file is not a statement MAAGI can read (a scan, or another layout).
	ErrCodeStatementUnreadable = "tax.statement.unreadable"
	// ErrCodeStatementReadingUnavailable: the country has no statement reader.
	ErrCodeStatementReadingUnavailable = "tax.statement.reading_unavailable"
)

// StatementPayment is one line of Part 2 with what recording did to it.
type StatementPayment struct {
	ID               domain.ID
	Position         int
	ArticleNumber    string
	PaymentReference string
	PaymentMode      string
	OrderedOn        *time.Time
	SettledOn        *time.Time
	ReceiptNumber    string
	Amount           int64
	InProgress       int64

	DossierID   *domain.ID
	Match       string
	PaymentID   *domain.ID
	Differences []StatementDifference
}

// AddDifference adds a difference to the payment line.
func (p *StatementPayment) AddDifference(code string, dgi, maagi int64) {
	p.Differences = append(p.Differences, StatementDifference{Code: code, DGIAmount: dgi, MAAGIAmount: maagi})
}

// StatementWithholding is one line of Part 3 (applied to a notice) or Part 4 (not yet applied).
type StatementWithholding struct {
	ID                 domain.ID
	Part               int
	Position           int
	ArticleNumber      string
	Code               string
	AccountingPost     string
	PayerAccountNumber string
	PayerName          string
	Kind               string
	PaymentReference   string
	ReceiptNumber      string
	DatedOn            *time.Time
	InitialAmount      int64
	AppliedAmount      int64
	RemainingAmount    int64
}

// StatementPaymentInput is a Part 2 line as read or typed.
type StatementPaymentInput struct {
	Position         int
	ArticleNumber    string
	PaymentReference string
	PaymentMode      string
	OrderedOn        *time.Time
	SettledOn        *time.Time
	ReceiptNumber    string
	Amount           int64
	InProgress       int64
}

// StatementWithholdingInput is a Part 3 or Part 4 line as read or typed.
type StatementWithholdingInput struct {
	Part               int
	Position           int
	ArticleNumber      string
	Code               string
	AccountingPost     string
	PayerAccountNumber string
	PayerName          string
	Kind               string
	PaymentReference   string
	ReceiptNumber      string
	DatedOn            *time.Time
	InitialAmount      int64
	AppliedAmount      int64
	RemainingAmount    int64
}

func utcDay(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	y, m, d := t.UTC().Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &day
}

// statementPayments checks and normalises Part 2 lines.
func statementPayments(in []StatementPaymentInput) ([]*StatementPayment, error) {
	out := make([]*StatementPayment, 0, len(in))
	seen := map[int]bool{}
	for i, p := range in {
		pos := p.Position
		if pos == 0 {
			pos = i + 1
		}
		if pos < 0 || seen[pos] {
			return nil, NewFiscalError(ErrCodeStatementInvalidPayment, "each payment line has its own positive order")
		}
		seen[pos] = true
		if p.Amount < 0 || p.InProgress < 0 {
			return nil, NewFiscalError(ErrCodeInvalidAmount, "amounts cannot be negative")
		}
		article, err := NormalizeArticleNumber(p.ArticleNumber)
		if err != nil {
			return nil, err
		}
		out = append(out, &StatementPayment{
			ID: domain.NewID(), Position: pos, ArticleNumber: article, PaymentReference: strings.TrimSpace(p.PaymentReference),
			PaymentMode: strings.TrimSpace(p.PaymentMode), OrderedOn: utcDay(p.OrderedOn), SettledOn: utcDay(p.SettledOn),
			ReceiptNumber: NormalizeReceiptNumber(p.ReceiptNumber), Amount: p.Amount, InProgress: p.InProgress,
			Differences: []StatementDifference{},
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}

// statementWithholdings checks and normalises Part 3 and Part 4 lines.
func statementWithholdings(in []StatementWithholdingInput) ([]*StatementWithholding, error) {
	out := make([]*StatementWithholding, 0, len(in))
	seen := map[[2]int]bool{}
	for i, w := range in {
		if w.Part != 3 && w.Part != 4 {
			return nil, NewFiscalError(ErrCodeStatementInvalidWithholding, "a withholding line is in part 3 or part 4")
		}
		pos := w.Position
		if pos == 0 {
			pos = i + 1
		}
		key := [2]int{w.Part, pos}
		if pos < 0 || seen[key] {
			return nil, NewFiscalError(ErrCodeStatementInvalidWithholding, "each withholding line has its own positive order")
		}
		seen[key] = true
		if w.InitialAmount < 0 || w.AppliedAmount < 0 || w.RemainingAmount < 0 {
			return nil, NewFiscalError(ErrCodeInvalidAmount, "amounts cannot be negative")
		}
		article, err := NormalizeArticleNumber(w.ArticleNumber)
		if err != nil {
			return nil, err
		}
		out = append(out, &StatementWithholding{
			ID: domain.NewID(), Part: w.Part, Position: pos, ArticleNumber: article, Code: strings.TrimSpace(w.Code),
			AccountingPost: NormalizeAccountingPost(w.AccountingPost), PayerAccountNumber: strings.ToUpper(strings.TrimSpace(w.PayerAccountNumber)),
			PayerName: strings.TrimSpace(w.PayerName), Kind: strings.TrimSpace(w.Kind), PaymentReference: strings.TrimSpace(w.PaymentReference),
			ReceiptNumber: NormalizeReceiptNumber(w.ReceiptNumber), DatedOn: utcDay(w.DatedOn), InitialAmount: w.InitialAmount,
			AppliedAmount: w.AppliedAmount, RemainingAmount: w.RemainingAmount,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Part != out[j].Part {
			return out[i].Part < out[j].Part
		}
		return out[i].Position < out[j].Position
	})
	return out, nil
}

// ComputedRemaining is what a row's own figures leave to pay: issued + penalties − relief − allowances − transfers −
// paid.
func (a StatementAmounts) ComputedRemaining() int64 {
	return a.Issued + a.Penalties - a.Relief - a.Allowances - a.Transfers - a.Paid
}

// Consistent reports whether the row's remaining is what its own figures leave. Transfers may or may not lower the
// remaining (MAAGI keeps them on the row only, F3), so either reading counts. A remaining printed as zero while the
// figures leave less than zero (paid more than issued) counts as consistent: the DGI does not print a credit.
func (a StatementAmounts) Consistent() bool {
	for _, c := range []int64{a.ComputedRemaining(), a.ComputedRemaining() + a.Transfers} {
		if c == a.Remaining || (c < 0 && a.Remaining == 0) {
			return true
		}
	}
	return false
}

// PaymentsFor returns the Part 2 lines of a notice (by article number), in order.
func (s *DgiAccountStatement) PaymentsFor(article string) []*StatementPayment {
	var out []*StatementPayment
	if article == "" {
		return out
	}
	for _, p := range s.Payments {
		if p.ArticleNumber == article {
			out = append(out, p)
		}
	}
	return out
}

// NormalizeReceiptNumber is the form receipt numbers are compared in: upper case, without spaces.
func NormalizeReceiptNumber(raw string) string {
	return strings.ToUpper(strings.Join(strings.Fields(raw), ""))
}
