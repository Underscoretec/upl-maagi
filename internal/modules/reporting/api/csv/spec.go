// Package csv defines the canonical CSV schema for agency-wide roll-up reports
// and the spec-driven writer that produces them.
//
// Two consumers share this package:
//
//   - The async report writer (internal/modules/reporting/application/services/result_writer.go)
//     when a job is submitted with format=csv.
//   - The frontend "Export CSV" button on the JSON result view, indirectly: it
//     submits a new format=csv job rather than building the file client-side,
//     so this remains the single source of truth.
//
// See docs/proposals/agency/reporting/csv-export-consistency.md for the
// design rationale and resolved decisions.
package csv

import (
	reportingDomain "maagi/internal/modules/reporting/domain"
)

// ScopeYear / ScopeLeaseTotal / ScopeRenterTotal etc. are the values written
// to the `scope` discriminator column. Using string constants instead of an
// enum keeps the writer trivial and matches the wire format users see in the
// CSV — there is no internal-only encoding step.
const (
	ScopeYear         = "year"
	ScopeLeaseTotal   = "lease_total"
	ScopeRenterTotal  = "renter_total"
	ScopeOwnerTotal   = "owner_total"
	ScopeYearCategory = "year_category"
	ScopeBearerTotal  = "bearer_total"
	// Detail mode emits one row per source record; no scope column.
)

// Align controls the visual alignment of a column. Only used by downstream
// consumers (e.g. xlsx export) — CSV is alignment-agnostic, but the metadata
// is captured here so a future xlsx writer can reuse the same spec.
type Align string

const (
	AlignLeft   Align = "left"
	AlignRight  Align = "right"
	AlignCenter Align = "center"
)

// Column describes one column in a CSV report.
//
// Key is the stable identifier emitted as header row 1. It MUST be stable
// across locales and across releases (tools join on it).
//
// LabelKey is the i18n key resolved at write time against the tenant's
// preferred language and emitted as header row 2. If LabelKey is empty the
// label cell falls back to the key (rare — only for columns that have no
// natural translation, e.g. a constant report_kind which we don't currently
// expose).
type Column struct {
	Key      string
	LabelKey string
	Align    Align
}

// Spec is the per-(report_type, granularity) column specification.
//
// ReportKind is written to the preamble (`# report_type=...`) and is NOT a
// column — it's a constant for the whole file so duplicating it on every row
// would just waste bytes (decision applied 2026-05-09).
type Spec struct {
	ReportType  reportingDomain.AgencyRollupReportType
	Granularity reportingDomain.AgencyRollupGranularity
	Columns     []Column
}

// SpecFor returns the canonical spec for the given (report_type, granularity)
// tuple. The returned slice MUST NOT be mutated by callers.
func SpecFor(rt reportingDomain.AgencyRollupReportType, g reportingDomain.AgencyRollupGranularity) (Spec, bool) {
	specs := allSpecs()
	for _, s := range specs {
		if s.ReportType == rt && s.Granularity == g {
			return s, true
		}
	}
	return Spec{}, false
}

// allSpecs is the registry of every (report_type, granularity) → Spec pair.
// One concentrated place keeps schema drift impossible: adding a new report
// type or granularity requires editing one slice, and the writer + tests
// both walk it.
func allSpecs() []Spec {
	return []Spec{
		// =================================================================
		// renter_balances
		// =================================================================
		{
			ReportType:  reportingDomain.RollupTypeRenterBalances,
			Granularity: reportingDomain.GranularityRollup,
			Columns: []Column{
				{Key: "renter_name", LabelKey: "reports.renter_balances.col_renter", Align: AlignLeft},
				{Key: "renter_code", LabelKey: "reports.renter_balances.col_renter_code", Align: AlignLeft},
				{Key: "lease_number", LabelKey: "reports.renter_balances.csv_lease_number", Align: AlignLeft},
				{Key: "scope", LabelKey: "reports.renter_balances.csv_scope", Align: AlignLeft},
				{Key: "year", LabelKey: "reports.renter_balances.col_year", Align: AlignRight},
				{Key: "due", LabelKey: "reports.renter_balances.col_due", Align: AlignRight},
				{Key: "paid", LabelKey: "reports.renter_balances.col_paid", Align: AlignRight},
				{Key: "outstanding", LabelKey: "reports.renter_balances.col_outstanding", Align: AlignRight},
			},
		},
		{
			ReportType:  reportingDomain.RollupTypeRenterBalances,
			Granularity: reportingDomain.GranularityDetail,
			Columns: []Column{
				{Key: "renter_name", LabelKey: "reports.renter_balances.col_renter", Align: AlignLeft},
				{Key: "renter_code", LabelKey: "reports.renter_balances.col_renter_code", Align: AlignLeft},
				{Key: "lease_number", LabelKey: "reports.renter_balances.csv_lease_number", Align: AlignLeft},
				{Key: "period_start", LabelKey: "reports.renter_balances.csv_period_start", Align: AlignLeft},
				{Key: "period_end", LabelKey: "reports.renter_balances.csv_period_end", Align: AlignLeft},
				{Key: "due_date", LabelKey: "reports.renter_balances.csv_due_date", Align: AlignLeft},
				{Key: "total_amount", LabelKey: "reports.renter_balances.csv_total_amount", Align: AlignRight},
				{Key: "paid_amount", LabelKey: "reports.renter_balances.csv_paid_amount", Align: AlignRight},
				{Key: "balance", LabelKey: "reports.renter_balances.csv_balance", Align: AlignRight},
				{Key: "late_fee", LabelKey: "reports.renter_balances.csv_late_fee", Align: AlignRight},
				{Key: "status", LabelKey: "reports.renter_balances.csv_status", Align: AlignLeft},
				{Key: "source", LabelKey: "reports.renter_balances.csv_source", Align: AlignLeft},
			},
		},

		// =================================================================
		// owner_disbursements
		// =================================================================
		{
			ReportType:  reportingDomain.RollupTypeOwnerDisbursements,
			Granularity: reportingDomain.GranularityRollup,
			Columns: []Column{
				{Key: "owner_name", LabelKey: "reports.owner_disbursements.col_owner", Align: AlignLeft},
				{Key: "owner_code", LabelKey: "reports.owner_disbursements.csv_owner_code", Align: AlignLeft},
				{Key: "properties", LabelKey: "reports.owner_disbursements.col_properties", Align: AlignRight},
				{Key: "scope", LabelKey: "reports.owner_disbursements.csv_scope", Align: AlignLeft},
				{Key: "year", LabelKey: "reports.owner_disbursements.col_year", Align: AlignRight},
				{Key: "disbursed", LabelKey: "reports.owner_disbursements.col_disbursed", Align: AlignRight},
				{Key: "advances", LabelKey: "reports.owner_disbursements.col_advances", Align: AlignRight},
				{Key: "ledger_debits", LabelKey: "reports.owner_disbursements.col_ledger_debits", Align: AlignRight},
			},
		},
		{
			ReportType:  reportingDomain.RollupTypeOwnerDisbursements,
			Granularity: reportingDomain.GranularityDetail,
			Columns: []Column{
				{Key: "owner_name", LabelKey: "reports.owner_disbursements.col_owner", Align: AlignLeft},
				{Key: "owner_code", LabelKey: "reports.owner_disbursements.csv_owner_code", Align: AlignLeft},
				{Key: "source_table", LabelKey: "reports.owner_disbursements.csv_source_table", Align: AlignLeft},
				{Key: "occurred_at", LabelKey: "reports.owner_disbursements.csv_occurred_at", Align: AlignLeft},
				{Key: "amount", LabelKey: "reports.owner_disbursements.csv_amount", Align: AlignRight},
				{Key: "status", LabelKey: "reports.owner_disbursements.csv_status", Align: AlignLeft},
				{Key: "entry_type", LabelKey: "reports.owner_disbursements.csv_entry_type", Align: AlignLeft},
				{Key: "source_type", LabelKey: "reports.owner_disbursements.csv_source_type", Align: AlignLeft},
			},
		},

		// =================================================================
		// expenses_by_bearer
		// =================================================================
		{
			ReportType:  reportingDomain.RollupTypeExpensesByBearer,
			Granularity: reportingDomain.GranularityRollup,
			Columns: []Column{
				{Key: "bearer_name", LabelKey: "reports.expenses_by_bearer.col_bearer", Align: AlignLeft},
				{Key: "bearer_type", LabelKey: "reports.expenses_by_bearer.col_type", Align: AlignLeft},
				{Key: "category", LabelKey: "reports.expenses_by_bearer.col_category", Align: AlignLeft},
				{Key: "scope", LabelKey: "reports.expenses_by_bearer.csv_scope", Align: AlignLeft},
				{Key: "year", LabelKey: "reports.expenses_by_bearer.col_year", Align: AlignRight},
				{Key: "amount", LabelKey: "reports.expenses_by_bearer.col_amount", Align: AlignRight},
			},
		},
		{
			ReportType:  reportingDomain.RollupTypeExpensesByBearer,
			Granularity: reportingDomain.GranularityDetail,
			Columns: []Column{
				{Key: "bearer_name", LabelKey: "reports.expenses_by_bearer.col_bearer", Align: AlignLeft},
				{Key: "bearer_type", LabelKey: "reports.expenses_by_bearer.col_type", Align: AlignLeft},
				{Key: "bearer_label", LabelKey: "reports.expenses_by_bearer.csv_bearer_label", Align: AlignLeft},
				{Key: "vendor_name", LabelKey: "reports.expenses_by_bearer.csv_vendor_name", Align: AlignLeft},
				{Key: "category", LabelKey: "reports.expenses_by_bearer.col_category", Align: AlignLeft},
				{Key: "description", LabelKey: "reports.expenses_by_bearer.csv_description", Align: AlignLeft},
				{Key: "amount", LabelKey: "reports.expenses_by_bearer.col_amount", Align: AlignRight},
				{Key: "tax_amount", LabelKey: "reports.expenses_by_bearer.csv_tax_amount", Align: AlignRight},
				{Key: "total_amount", LabelKey: "reports.expenses_by_bearer.csv_total_amount", Align: AlignRight},
				{Key: "incurred_date", LabelKey: "reports.expenses_by_bearer.csv_incurred_date", Align: AlignLeft},
				{Key: "paid_date", LabelKey: "reports.expenses_by_bearer.csv_paid_date", Align: AlignLeft},
				{Key: "status", LabelKey: "reports.expenses_by_bearer.csv_status", Align: AlignLeft},
				{Key: "source_type", LabelKey: "reports.expenses_by_bearer.csv_source_type", Align: AlignLeft},
			},
		},
	}
}
