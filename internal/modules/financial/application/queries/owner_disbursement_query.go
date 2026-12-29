// Package queries provides parameterised SQL builders for the financial module.
// These functions are shared by two delivery paths that must stay in semantic
// sync:
//
//  1. The existing list endpoints (GET /owners/advances, GET /accounts/owners/:id/ledger)
//     backed by OwnerAdvanceRepository.List and LedgerRepository.GetEntries.
//  2. The detail-mode aggregator inside the agency rollup worker
//     (internal/modules/reporting/application/services/aggregators/owner_disbursements_aggregator.go).
//
// Design note: for mode=all the caller is responsible for executing both the
// advances query and the ledger query independently and UNIONing the results at
// the application layer.  These functions return single-table queries, not the
// UNION, because the two sources have different column shapes and the Union
// would obscure the type information the aggregator needs.
package queries

import (
	"fmt"

	"maagi/internal/shared/domain"
)

// OwnerAdvanceFilters captures every filter dimension for the owner_advances
// table shared between the list endpoint and the detail-mode rollup worker.
type OwnerAdvanceFilters struct {
	// TenantID is required — scoped through financial.owner_accounts.tenant_id.
	TenantID domain.ID

	// OwnerID limits results to a single property owner.
	OwnerID *domain.ID

	// PropertyID limits results to advances linked to a specific property.
	PropertyID *domain.ID

	// StartDate / EndDate are inclusive bounds on owner_advances.disbursed_at ("YYYY-MM-DD").
	StartDate *string
	EndDate   *string

	// Statuses filters by advance status values
	// (requested / approved / disbursed / fully_recouped / rejected / written_off).
	// An empty slice means "all statuses".
	// The rollup worker uses ['disbursed','fully_recouped']; the list endpoint uses
	// the value from the HTTP query param.
	Statuses []string

	// ImportJobID filters by source_id when the advance was imported from a batch.
	ImportJobID *domain.ID

	// Page and PageSize control LIMIT/OFFSET.  Zero values omit pagination.
	Page     int
	PageSize int

	// OrderBy is appended as-is to ORDER BY.  Empty → default "o.owner_code, oa.disbursed_at".
	OrderBy string
}

// OwnerLedgerFilters captures every filter dimension for the ledger_entries
// table shared between the owner-ledger list endpoint and the rollup worker.
type OwnerLedgerFilters struct {
	// TenantID is required.
	TenantID domain.ID

	// OwnerID limits results through the JOIN on financial.owner_accounts.
	OwnerID *domain.ID

	// AccountID limits results to a specific owner account (used by the list endpoint).
	AccountID *domain.ID

	// StartDate / EndDate are inclusive bounds on ledger_entries.occurred_at ("YYYY-MM-DD").
	StartDate *string
	EndDate   *string

	// EntryTypes filters by entry_type values (debit / credit / payment / …).
	// Empty slice means "all entry types".
	// The rollup worker uses ['debit','payment']; the list endpoint uses all.
	EntryTypes []string

	// ExcludeSourceTypes is a list of source_type values to exclude.
	// The rollup worker excludes 'owner_advance_disbursement'.
	ExcludeSourceTypes []string

	// Page and PageSize control LIMIT/OFFSET.  Zero values omit pagination.
	Page     int
	PageSize int

	// OrderBy is appended as-is.  Empty → default "o.owner_code, le.occurred_at".
	OrderBy string
}

// BuildOwnerAdvanceSelectSQL returns a parameterised SELECT query for the
// detail columns expected by the owner-disbursements aggregator, together with
// bound positional args.
//
// The returned SQL joins:
//
//	financial.owner_advances oa
//	JOIN financial.owner_accounts acc ON acc.id = oa.owner_account_id
//	JOIN owner.owners o ON o.id = oa.owner_id AND o.tenant_id = acc.tenant_id
//
// Column order matches the scan order used by the aggregator.
func BuildOwnerAdvanceSelectSQL(f OwnerAdvanceFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildOwnerAdvanceSelectSQL: TenantID is required")
	}

	where, args := buildOwnerAdvanceWhere(f)

	orderBy := f.OrderBy
	if orderBy == "" {
		orderBy = "o.owner_code, oa.disbursed_at"
	}

	q := `SELECT
    oa.id::text,
    'owner_advances'                                     AS source_table,
    oa.owner_id::text,
    COALESCE(o.owner_code, '')                           AS owner_code,
    CASE
        WHEN o.owner_type IN ('individual', 'individual_enterprise')
            THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
        ELSE COALESCE(o.company_name, '')
    END                                                  AS owner_name,
    oa.property_id::text,
    oa.disbursed_at::text,
    (oa.principal_amount->>'amount')::bigint             AS amount,
    COALESCE(oa.principal_amount->>'currency', 'XOF')   AS currency,
    oa.status,
    ''                                                   AS entry_type,
    oa.disbursement_transaction_id::text,
    'owner_advance'                                      AS source_type,
    oa.id::text                                          AS source_id,
    NULL::text                                           AS import_job_id
FROM financial.owner_advances oa
JOIN owner.owners o ON o.id = oa.owner_id AND o.tenant_id = oa.tenant_id` +
		where +
		"\nORDER BY " + orderBy

	if f.Page > 0 && f.PageSize > 0 {
		offset := (f.Page - 1) * f.PageSize
		q += fmt.Sprintf("\nLIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
		args = append(args, f.PageSize, offset)
	}

	return q, args, nil
}

// BuildOwnerAdvanceCountSQL returns a parameterised COUNT(*) for the same
// filter set.
func BuildOwnerAdvanceCountSQL(f OwnerAdvanceFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildOwnerAdvanceCountSQL: TenantID is required")
	}

	where, args := buildOwnerAdvanceWhere(f)

	q := `SELECT COUNT(*)
FROM financial.owner_advances oa
JOIN owner.owners o ON o.id = oa.owner_id AND o.tenant_id = oa.tenant_id` +
		where

	return q, args, nil
}

// BuildOwnerLedgerSelectSQL returns a parameterised SELECT for owner ledger
// detail rows expected by the aggregator and the list endpoint.
//
// The returned SQL joins:
//
//	financial.ledger_entries le
//	JOIN financial.owner_accounts acc ON acc.id = le.account_id
//	JOIN owner.owners o ON o.id = acc.owner_id AND o.tenant_id = le.tenant_id
func BuildOwnerLedgerSelectSQL(f OwnerLedgerFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildOwnerLedgerSelectSQL: TenantID is required")
	}

	where, args := buildOwnerLedgerWhere(f)

	orderBy := f.OrderBy
	if orderBy == "" {
		orderBy = "o.owner_code, le.occurred_at"
	}

	q := `SELECT
    le.id::text,
    'ledger_entries'                                       AS source_table,
    acc.owner_id::text,
    COALESCE(o.owner_code, '')                             AS owner_code,
    CASE
        WHEN o.owner_type IN ('individual', 'individual_enterprise')
            THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
        ELSE COALESCE(o.company_name, '')
    END                                                    AS owner_name,
    le.property_id::text,
    le.occurred_at::text,
    (le.amount->>'amount')::bigint                         AS amount,
    COALESCE(le.amount->>'currency', 'XOF')               AS currency,
    ''                                                     AS status,
    le.entry_type,
    le.transaction_id::text,
    le.source_type,
    le.source_id::text,
    NULL::text                                             AS import_job_id
FROM financial.ledger_entries le
JOIN financial.owner_accounts acc ON acc.id = le.account_id
JOIN owner.owners o ON o.id = acc.owner_id AND o.tenant_id = le.tenant_id` +
		where +
		"\nORDER BY " + orderBy

	if f.Page > 0 && f.PageSize > 0 {
		offset := (f.Page - 1) * f.PageSize
		q += fmt.Sprintf("\nLIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
		args = append(args, f.PageSize, offset)
	}

	return q, args, nil
}

// BuildOwnerLedgerCountSQL returns a parameterised COUNT(*) for the same
// filter set.
func BuildOwnerLedgerCountSQL(f OwnerLedgerFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildOwnerLedgerCountSQL: TenantID is required")
	}

	where, args := buildOwnerLedgerWhere(f)

	q := `SELECT COUNT(*)
FROM financial.ledger_entries le
JOIN financial.owner_accounts acc ON acc.id = le.account_id
JOIN owner.owners o ON o.id = acc.owner_id AND o.tenant_id = le.tenant_id` +
		where

	return q, args, nil
}

// ---------------------------------------------------------------------------
// Internal WHERE builders
// ---------------------------------------------------------------------------

func buildOwnerAdvanceWhere(f OwnerAdvanceFilters) (string, []any) {
	args := make([]any, 0, 8)
	i := 1

	// owner_advances has tenant_id directly — no need to bounce through
	// owner_accounts (and there is no oa.owner_account_id column to join on).
	clause := fmt.Sprintf(" WHERE oa.tenant_id = $%d", i)
	args = append(args, f.TenantID.String())
	i++

	if f.OwnerID != nil {
		clause += fmt.Sprintf(" AND oa.owner_id = $%d::uuid", i)
		args = append(args, f.OwnerID.String())
		i++
	}

	if f.PropertyID != nil {
		clause += fmt.Sprintf(" AND oa.property_id = $%d::uuid", i)
		args = append(args, f.PropertyID.String())
		i++
	}

	if f.StartDate != nil && *f.StartDate != "" {
		clause += fmt.Sprintf(" AND oa.disbursed_at >= $%d::date", i)
		args = append(args, *f.StartDate)
		i++
	}

	if f.EndDate != nil && *f.EndDate != "" {
		clause += fmt.Sprintf(" AND oa.disbursed_at <= $%d::date", i)
		args = append(args, *f.EndDate)
		i++
	}

	if len(f.Statuses) > 0 {
		clause += fmt.Sprintf(" AND oa.status = ANY($%d::text[])", i)
		args = append(args, arrayLiteral(f.Statuses))
		i++
	}

	if f.ImportJobID != nil {
		clause += fmt.Sprintf(" AND oa.source_id = $%d::uuid", i)
		args = append(args, f.ImportJobID.String())
		i++
	}

	_ = i
	return clause, args
}

func buildOwnerLedgerWhere(f OwnerLedgerFilters) (string, []any) {
	args := make([]any, 0, 8)
	i := 1

	clause := fmt.Sprintf(" WHERE le.tenant_id = $%d", i)
	args = append(args, f.TenantID.String())
	i++

	// Fixed structural predicates for the owner ledger context.
	clause += " AND le.account_type = 'owner'"

	if f.AccountID != nil {
		clause += fmt.Sprintf(" AND le.account_id = $%d::uuid", i)
		args = append(args, f.AccountID.String())
		i++
	}

	if f.OwnerID != nil {
		clause += fmt.Sprintf(" AND acc.owner_id = $%d::uuid", i)
		args = append(args, f.OwnerID.String())
		i++
	}

	if len(f.EntryTypes) > 0 {
		clause += fmt.Sprintf(" AND le.entry_type = ANY($%d::text[])", i)
		args = append(args, arrayLiteral(f.EntryTypes))
		i++
	}

	if len(f.ExcludeSourceTypes) > 0 {
		clause += fmt.Sprintf(" AND le.source_type <> ALL($%d::text[])", i)
		args = append(args, arrayLiteral(f.ExcludeSourceTypes))
		i++
	}

	if f.StartDate != nil && *f.StartDate != "" {
		clause += fmt.Sprintf(" AND le.occurred_at >= $%d::date", i)
		args = append(args, *f.StartDate)
		i++
	}

	if f.EndDate != nil && *f.EndDate != "" {
		clause += fmt.Sprintf(" AND le.occurred_at <= $%d::date", i)
		args = append(args, *f.EndDate)
		i++
	}

	_ = i
	return clause, args
}

// arrayLiteral converts a string slice to a PostgreSQL text-array literal
// compatible with $N::text[].  Values are joined without quoting; callers must
// only pass enum-like values with no special characters.
func arrayLiteral(ss []string) string {
	out := "{"
	for i, s := range ss {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out + "}"
}
