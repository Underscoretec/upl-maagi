package domain

import "time"

// statement_reading.go — reading a DGI account statement from its file (property tax redesign P0.5d). A statement
// downloaded from the DGI's portal is a PDF with a text layer; the country pack's reader turns its text into the four
// parts the agent then reviews and records. A scan has no text and stays typed by hand (P1.0 reads scans).

// ParsedStatement is a statement read from its text, ready to become a draft's content.
type ParsedStatement struct {
	StatementAt   time.Time
	AccountNumber string
	TaxpayerName  string
	TaxLabel      string
	Totals        StatementAmounts
	Rows          []StatementRowInput
	Payments      []StatementPaymentInput
	Withholdings  []StatementWithholdingInput
	// PaymentsTotal is Part 2's total row as printed.
	PaymentsTotal int64
	// Issues are codes for what the reader noticed (rows_total_mismatch, payments_total_mismatch, no_rows, ...).
	Issues []string
}

// StatementReader reads a country's account statement layout.
type StatementReader interface {
	ParseStatement(text string) (ParsedStatement, error)
}
