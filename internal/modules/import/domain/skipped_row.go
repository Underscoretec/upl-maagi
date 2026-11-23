package domain

// SkippedRow is the per-row detail for an import row that was intentionally
// SKIPPED (a duplicate, a policy-resolved collision, or validate-only) rather
// than created or failed. Skips are not errors — they were previously only
// counted (ImportJob.SkippedRecords) with their reasons discarded. Persisting
// these lets the UI view/download skipped rows the same way it does failed ones.
type SkippedRow struct {
	// RowNumber is the 1-indexed source row (including the header), matching the
	// error-detail row numbering used elsewhere in the report.
	RowNumber int `json:"row_number"`
	// Identifier is a best-effort business identifier for the row (e.g. a
	// reference or email), when the processor can supply one; "" otherwise.
	Identifier string `json:"identifier,omitempty"`
	// Reason is why the row was skipped (e.g. "duplicate", "validate-only").
	Reason string `json:"reason"`
}
