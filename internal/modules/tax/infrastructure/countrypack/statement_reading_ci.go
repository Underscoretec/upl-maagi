package countrypack

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	taxdomain "maagi/internal/modules/tax/domain"
)

// statement_reading_ci.go — reading Côte d'Ivoire's DGI account statement (fiche de compte) from the text layer of the
// PDF the DGI's portal produces (property tax redesign P0.5d), as `pdftotext -layout` lays it out: columns are separated
// by two spaces or more, amounts group their thousands with single spaces. The statement has four parts:
//
//	PARTIE 1 - DETAIL DES EMISSIONS       one row per notice, then TOTAL GENERAL DES EMISSIONS
//	PARTIE 2 - DETAIL DES REGLEMENTS      one row per payment, then TOTAL GENERAL DES REGLEMENTS
//	PARTIE 3 - DETAIL DES REGULARISATIONS IPR   withheld tax applied to notices
//	PARTIE 4 - DETAIL DES IPR A AFFECTER        withheld tax not yet applied
//
// Part 1 comes with seven amounts (issued, relief, allowances, transfers, paid, in progress, remaining) or nine (with
// the amount under enforcement and penalties after issued). The header repeats on each page and footnotes close each
// page; both are skipped. Anything the reader cannot place becomes an issue, never a guess.

// StatementReaderFor returns a country's account statement reader, or false when the pack has none.
func StatementReaderFor(countryCode string) (taxdomain.StatementReader, bool) {
	switch strings.ToUpper(strings.TrimSpace(countryCode)) {
	case "CI":
		return ivoryCoastStatementReader{}, true
	}
	return nil, false
}

type ivoryCoastStatementReader struct{}

var (
	ciStmtColumns  = regexp.MustCompile(`\s{2,}`)
	ciStmtPosition = regexp.MustCompile(`^\d{1,4}$`)
	ciStmtArticle  = regexp.MustCompile(`^\d{10,16}$`)
	ciStmtYear     = regexp.MustCompile(`^(19|20)\d{2}$`)
	ciStmtAmount   = regexp.MustCompile(`^\d{1,3}( \d{3})*$`)
	ciStmtDate     = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`)
	ciStmtWhen     = regexp.MustCompile(`Date\s+(\d{2}/\d{2}/\d{4})\s+(\d{2}:\d{2}(?::\d{2})?)`)
	ciStmtNCC      = regexp.MustCompile(`NCC\s+([0-9A-Z]{5,20})\b`)
	ciStmtName     = regexp.MustCompile(`Raison Sociale\s+(.+?)\s*$`)
	ciStmtTax      = regexp.MustCompile(`(?m)IMPOT\s*:\s*(.+?)(?:\s{2,}|$)`)
	ciStmtPart     = regexp.MustCompile(`PARTIE\s+([1-4])\b`)
)

func ciStmtAmountOf(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if !ciStmtAmount.MatchString(s) {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(s, " ", ""), 10, 64)
	return n, err == nil
}

func ciStmtDateOf(s string) *time.Time {
	t, err := time.Parse("02/01/2006", strings.TrimSpace(s))
	if err != nil {
		return nil
	}
	return &t
}

// ciStmtFields splits a line into its columns.
func ciStmtFields(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	return ciStmtColumns.Split(line, -1)
}

// ciStmtAmounts reads fields as amounts; ok is false when one is not an amount.
func ciStmtAmounts(fields []string) ([]int64, bool) {
	out := make([]int64, 0, len(fields))
	for _, f := range fields {
		n, ok := ciStmtAmountOf(f)
		if !ok {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

func ciStmtRowAmounts(a []int64) (taxdomain.StatementAmounts, bool) {
	switch len(a) {
	case 7:
		return taxdomain.StatementAmounts{Issued: a[0], Relief: a[1], Allowances: a[2], Transfers: a[3], Paid: a[4], InProgress: a[5], Remaining: a[6]}, true
	case 9:
		return taxdomain.StatementAmounts{Issued: a[0], Enforced: a[1], Penalties: a[2], Relief: a[3], Allowances: a[4], Transfers: a[5],
			Paid: a[6], InProgress: a[7], Remaining: a[8]}, true
	}
	return taxdomain.StatementAmounts{}, false
}

// ciStmtTotals reads the amounts at the end of a TOTAL line.
func ciStmtTotals(line, label string) []int64 {
	i := strings.Index(line, label)
	if i < 0 {
		return nil
	}
	var out []int64
	for _, f := range ciStmtFields(line[i+len(label):]) {
		if n, ok := ciStmtAmountOf(f); ok {
			out = append(out, n)
		}
	}
	return out
}

// ciStmtRow reads a Part 1 row: order, article, [cadastral reference], post, post name, year, amounts.
func ciStmtRow(f []string) (taxdomain.StatementRowInput, bool) {
	if len(f) < 10 || !ciStmtPosition.MatchString(f[0]) || !ciStmtArticle.MatchString(f[1]) {
		return taxdomain.StatementRowInput{}, false
	}
	for y := 3; y < len(f); y++ {
		if !ciStmtYear.MatchString(f[y]) {
			continue
		}
		amounts, ok := ciStmtAmounts(f[y+1:])
		if !ok {
			continue
		}
		a, ok := ciStmtRowAmounts(amounts)
		if !ok {
			continue
		}
		pos, _ := strconv.Atoi(f[0])
		year, _ := strconv.Atoi(f[y])
		row := taxdomain.StatementRowInput{Position: pos, ArticleNumber: f[1], FiscalYear: year, Amounts: a}
		mid := f[2:y]
		switch {
		case len(mid) >= 3:
			row.CadastralReference, row.AccountingPost, row.AccountingPostName = mid[0], mid[1], strings.Join(mid[2:], " ")
		case len(mid) == 2:
			row.AccountingPost, row.AccountingPostName = mid[0], mid[1]
		case len(mid) == 1:
			row.AccountingPost = mid[0]
		}
		return row, true
	}
	return taxdomain.StatementRowInput{}, false
}

// ciStmtPayment reads a Part 2 row: order, article, reference, mode, order date, settlement date, receipt, amount,
// in progress.
func ciStmtPayment(f []string) (taxdomain.StatementPaymentInput, bool) {
	if len(f) < 9 || !ciStmtPosition.MatchString(f[0]) || !ciStmtArticle.MatchString(f[1]) {
		return taxdomain.StatementPaymentInput{}, false
	}
	n := len(f)
	amount, ok1 := ciStmtAmountOf(f[n-2])
	inProgress, ok2 := ciStmtAmountOf(f[n-1])
	if !ok1 || !ok2 || !ciStmtDate.MatchString(f[n-4]) || !ciStmtDate.MatchString(f[n-5]) {
		return taxdomain.StatementPaymentInput{}, false
	}
	pos, _ := strconv.Atoi(f[0])
	return taxdomain.StatementPaymentInput{
		Position: pos, ArticleNumber: f[1], PaymentReference: f[2], PaymentMode: strings.Join(f[3:n-5], " "),
		OrderedOn: ciStmtDateOf(f[n-5]), SettledOn: ciStmtDateOf(f[n-4]), ReceiptNumber: f[n-3], Amount: amount, InProgress: inProgress,
	}, true
}

// ciStmtApplied reads a Part 3 row: order, article, code, post, post name, payer number, payer name, kind, reference,
// receipt, date, initial amount, amount applied.
func ciStmtApplied(f []string) (taxdomain.StatementWithholdingInput, bool) {
	n := len(f)
	if n < 12 || !ciStmtPosition.MatchString(f[0]) || !ciStmtArticle.MatchString(f[1]) {
		return taxdomain.StatementWithholdingInput{}, false
	}
	initial, ok1 := ciStmtAmountOf(f[n-2])
	applied, ok2 := ciStmtAmountOf(f[n-1])
	if !ok1 || !ok2 || !ciStmtDate.MatchString(f[n-3]) {
		return taxdomain.StatementWithholdingInput{}, false
	}
	pos, _ := strconv.Atoi(f[0])
	w := taxdomain.StatementWithholdingInput{
		Part: 3, Position: pos, ArticleNumber: f[1], Code: f[2], AccountingPost: f[3], DatedOn: ciStmtDateOf(f[n-3]),
		ReceiptNumber: f[n-4], PaymentReference: f[n-5], Kind: f[n-6], PayerName: f[n-7], PayerAccountNumber: f[n-8],
		InitialAmount: initial, AppliedAmount: applied,
	}
	return w, true
}

// ciStmtUnapplied reads a Part 4 row: order, code, receipt, reference, payer number, payer name, post, kind, initial
// amount, amount used, remaining.
func ciStmtUnapplied(f []string) (taxdomain.StatementWithholdingInput, bool) {
	n := len(f)
	if n < 11 || !ciStmtPosition.MatchString(f[0]) {
		return taxdomain.StatementWithholdingInput{}, false
	}
	amounts, ok := ciStmtAmounts(f[n-3:])
	if !ok {
		return taxdomain.StatementWithholdingInput{}, false
	}
	pos, _ := strconv.Atoi(f[0])
	return taxdomain.StatementWithholdingInput{
		Part: 4, Position: pos, Code: f[1], ReceiptNumber: f[2], PaymentReference: f[3], PayerAccountNumber: f[4],
		PayerName: strings.Join(f[5:n-5], " "), AccountingPost: f[n-5], Kind: f[n-4],
		InitialAmount: amounts[0], AppliedAmount: amounts[1], RemainingAmount: amounts[2],
	}, true
}

// ParseStatement reads the statement's text. It refuses a text that is not an account statement; whatever else it
// cannot reconcile (totals that differ from the rows) is an issue for the agent to look at.
func (ivoryCoastStatementReader) ParseStatement(text string) (taxdomain.ParsedStatement, error) {
	text = strings.NewReplacer(" ", " ", " ", " ", "\r", "").Replace(text)
	var out taxdomain.ParsedStatement
	if !strings.Contains(strings.ToUpper(text), "FICHE DE COMPTE") {
		return out, taxdomain.NewFiscalError(taxdomain.ErrCodeStatementUnreadable, "not a DGI account statement")
	}
	if m := ciStmtWhen.FindStringSubmatch(text); m != nil {
		layout := "02/01/2006 15:04:05"
		if len(m[2]) == 5 {
			layout = "02/01/2006 15:04"
		}
		if t, err := time.Parse(layout, m[1]+" "+m[2]); err == nil {
			out.StatementAt = t.UTC() // the DGI prints Abidjan time, which is UTC
		}
	}
	if m := ciStmtNCC.FindStringSubmatch(text); m != nil {
		out.AccountNumber = m[1]
	}
	if m := ciStmtTax.FindStringSubmatch(text); m != nil {
		out.TaxLabel = strings.TrimSpace(m[1])
	}
	part := 0
	paymentsTotalSeen := false
	for _, line := range strings.Split(text, "\n") {
		if out.TaxpayerName == "" {
			if m := ciStmtName.FindStringSubmatch(line); m != nil {
				out.TaxpayerName = strings.TrimSpace(m[1])
			}
		}
		if m := ciStmtPart.FindStringSubmatch(line); m != nil {
			part, _ = strconv.Atoi(m[1])
			continue
		}
		switch {
		case strings.Contains(line, "TOTAL GENERAL DES EMISSIONS"):
			if a, ok := ciStmtRowAmounts(ciStmtTotals(line, "TOTAL GENERAL DES EMISSIONS")); ok {
				out.Totals = a
			} else {
				out.Issues = append(out.Issues, "total_unreadable")
			}
			continue
		case strings.Contains(line, "TOTAL GENERAL DES REGLEMENTS"):
			if a := ciStmtTotals(line, "TOTAL GENERAL DES REGLEMENTS"); len(a) >= 1 {
				out.PaymentsTotal, paymentsTotalSeen = a[0], true
			}
			continue
		case strings.Contains(line, "TOTAL GENERAL"):
			continue
		}
		f := ciStmtFields(line)
		if len(f) == 0 {
			continue
		}
		switch part {
		case 1:
			if r, ok := ciStmtRow(f); ok {
				out.Rows = append(out.Rows, r)
			}
		case 2:
			if p, ok := ciStmtPayment(f); ok {
				out.Payments = append(out.Payments, p)
			}
		case 3:
			if w, ok := ciStmtApplied(f); ok {
				out.Withholdings = append(out.Withholdings, w)
			}
		case 4:
			if w, ok := ciStmtUnapplied(f); ok {
				out.Withholdings = append(out.Withholdings, w)
			}
		}
	}
	if len(out.Rows) == 0 {
		out.Issues = append(out.Issues, "no_rows")
	}
	var rows taxdomain.StatementAmounts
	for _, r := range out.Rows {
		rows = rows.Add(r.Amounts)
	}
	if len(out.Rows) > 0 && len(rows.MismatchedColumns(out.Totals)) > 0 {
		out.Issues = append(out.Issues, "rows_total_mismatch")
	}
	var paid int64
	for _, p := range out.Payments {
		paid += p.Amount
	}
	if paymentsTotalSeen && paid != out.PaymentsTotal {
		out.Issues = append(out.Issues, "payments_total_mismatch")
	}
	for _, r := range out.Rows {
		if !r.Amounts.Consistent() {
			out.Issues = append(out.Issues, "row_inconsistent")
			break
		}
	}
	if out.StatementAt.IsZero() {
		out.Issues = append(out.Issues, "date_unreadable")
	}
	return out, nil
}
