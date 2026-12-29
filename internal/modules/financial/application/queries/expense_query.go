// Package queries — expense query builder.
// This builder is shared by two delivery paths:
//
//  1. The existing list endpoint (GET /api/v1/expenses) backed by
//     ExpenseRepository.List which uses GORM filter chaining.
//  2. The detail-mode aggregator inside the agency rollup worker
//     (internal/modules/reporting/application/services/aggregators/expenses_by_bearer_aggregator.go).
//
// Any change to which expense statuses, bearer types, or date fields constitute
// "active" records must be made here to propagate to both delivery channels.
package queries

import (
	"fmt"

	"maagi/internal/shared/domain"
)

// ExpenseFilters captures every filter dimension for expenses shared between
// the list endpoint and the detail-mode rollup worker.
type ExpenseFilters struct {
	// TenantID is required.
	TenantID domain.ID

	// BearerType filters by the expense bearer (owner / renter / agency / vendor).
	BearerType *string

	// BearerID limits results to a specific bearer entity.
	BearerID *domain.ID

	// PropertyID limits results to a specific property.
	PropertyID *domain.ID

	// VendorID limits results to a specific vendor.
	// Used by the list endpoint; not used by the rollup aggregator.
	VendorID *domain.ID

	// Category filters by a slice of expense category values.
	// Empty slice means "all categories".
	Category []string

	// Statuses filters by expense status values
	// (draft / pending_approval / approved / paid / rejected / voided).
	// Empty slice means "all statuses".
	Statuses []string

	// SourceType filters by origination channel (manual / import / api / …).
	SourceType *string

	// ImportJobID filters by source_id when expenses were imported as a batch.
	ImportJobID *domain.ID

	// StartDate / EndDate are inclusive bounds on expenses.incurred_date ("YYYY-MM-DD").
	StartDate *string
	EndDate   *string

	// Page and PageSize control LIMIT/OFFSET.  Zero values omit pagination.
	Page     int
	PageSize int

	// OrderBy is appended as-is.  Empty → default "e.bearer_type, bearer_label, e.incurred_date".
	// The list endpoint may override this with its own sort column.
	OrderBy string
}

// BuildExpenseSelectSQL returns a parameterised SELECT for the detail columns
// expected by the expenses-by-bearer aggregator (with vendor and bearer label
// hydration), together with bound positional args.
//
// The returned SQL joins:
//
//	financial.expenses e
//	LEFT JOIN owner.owners o ON o.id = e.bearer_id AND e.bearer_type = 'owner' AND o.tenant_id = e.tenant_id
//	LEFT JOIN rental.renters r ON r.id = e.bearer_id AND e.bearer_type = 'renter' AND r.tenant_id = e.tenant_id
//	LEFT JOIN financial.vendors v ON v.id = e.vendor_id AND v.tenant_id = e.tenant_id
//
// Column order matches the scan order used in the aggregator.
func BuildExpenseSelectSQL(f ExpenseFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildExpenseSelectSQL: TenantID is required")
	}

	where, args := buildExpenseWhere(f)

	orderBy := f.OrderBy
	if orderBy == "" {
		orderBy = "e.bearer_type, bearer_label, e.incurred_date"
	}

	q := `SELECT
    e.id::text,
    e.bearer_type,
    e.bearer_id::text,
    CASE e.bearer_type
        WHEN 'owner'  THEN COALESCE(o.owner_code, '')
        WHEN 'renter' THEN COALESCE(r.renter_code, '')
        ELSE e.bearer_type
    END                                                   AS bearer_label,
    CASE e.bearer_type
        WHEN 'owner'  THEN
            CASE
                WHEN o.owner_type IN ('individual', 'individual_enterprise')
                    THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
                ELSE COALESCE(o.company_name, '')
            END
        WHEN 'renter' THEN
            CASE
                WHEN r.renter_type NOT IN ('individual', 'individual_enterprise')
                     AND COALESCE(NULLIF(TRIM(r.company_name), ''), '') <> ''
                    THEN r.company_name
                ELSE TRIM(BOTH ' ' FROM COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, ''))
            END
        ELSE e.bearer_type
    END                                                   AS bearer_name,
    e.property_id::text,
    e.vendor_id::text,
    COALESCE(v.display_name, '')                          AS vendor_name,
    COALESCE(e.category, ''),
    COALESCE(e.description, ''),
    (e.amount->>'amount')::bigint,
    COALESCE((e.tax_amount->>'amount')::bigint, 0),
    (e.total_amount->>'amount')::bigint,
    COALESCE(e.total_amount->>'currency', 'XOF')          AS currency,
    e.incurred_date::text,
    COALESCE(e.paid_date::text, ''),
    e.status,
    e.source_type,
    e.source_id::text,
    NULL::text                                            AS import_job_id
FROM financial.expenses e
LEFT JOIN owner.owners o
    ON o.id = e.bearer_id AND e.bearer_type = 'owner' AND o.tenant_id = e.tenant_id
LEFT JOIN rental.renters r
    ON r.id = e.bearer_id AND e.bearer_type = 'renter' AND r.tenant_id = e.tenant_id
LEFT JOIN financial.vendors v ON v.id = e.vendor_id AND v.tenant_id = e.tenant_id` +
		where +
		"\nORDER BY " + orderBy

	if f.Page > 0 && f.PageSize > 0 {
		offset := (f.Page - 1) * f.PageSize
		q += fmt.Sprintf("\nLIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
		args = append(args, f.PageSize, offset)
	}

	return q, args, nil
}

// BuildExpenseCountSQL returns a parameterised COUNT(*) for the same filter
// set.  No JOINs are required for counting when all filter predicates live on
// the expenses table itself; the vendor/owner/renter JOINs are left-joins and
// do not restrict the result set.
func BuildExpenseCountSQL(f ExpenseFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildExpenseCountSQL: TenantID is required")
	}

	where, args := buildExpenseWhere(f)

	// The LEFT JOINs on owner/renter/vendor are needed only if a filter predicate
	// references those tables (e.g. bearer_id with a bearer_type join).
	// For the current filter set all predicates are on the expenses table itself,
	// so we include the same JOINs for correctness in case caller adds join-based
	// filters in the future.
	q := `SELECT COUNT(*)
FROM financial.expenses e
LEFT JOIN owner.owners o
    ON o.id = e.bearer_id AND e.bearer_type = 'owner' AND o.tenant_id = e.tenant_id
LEFT JOIN rental.renters r
    ON r.id = e.bearer_id AND e.bearer_type = 'renter' AND r.tenant_id = e.tenant_id
LEFT JOIN financial.vendors v ON v.id = e.vendor_id AND v.tenant_id = e.tenant_id` +
		where

	return q, args, nil
}

// buildExpenseWhere constructs the shared WHERE clause.
func buildExpenseWhere(f ExpenseFilters) (string, []any) {
	args := make([]any, 0, 10)
	i := 1

	clause := fmt.Sprintf(" WHERE e.tenant_id = $%d", i)
	args = append(args, f.TenantID.String())
	i++

	if f.BearerType != nil && *f.BearerType != "" {
		clause += fmt.Sprintf(" AND e.bearer_type = $%d", i)
		args = append(args, *f.BearerType)
		i++
	}

	if f.BearerID != nil {
		clause += fmt.Sprintf(" AND e.bearer_id = $%d::uuid", i)
		args = append(args, f.BearerID.String())
		i++
	}

	if f.PropertyID != nil {
		clause += fmt.Sprintf(" AND e.property_id = $%d::uuid", i)
		args = append(args, f.PropertyID.String())
		i++
	}

	if f.VendorID != nil {
		clause += fmt.Sprintf(" AND e.vendor_id = $%d::uuid", i)
		args = append(args, f.VendorID.String())
		i++
	}

	if f.SourceType != nil && *f.SourceType != "" {
		clause += fmt.Sprintf(" AND e.source_type = $%d", i)
		args = append(args, *f.SourceType)
		i++
	}

	if f.ImportJobID != nil {
		clause += fmt.Sprintf(" AND e.source_id = $%d::uuid", i)
		args = append(args, f.ImportJobID.String())
		i++
	}

	if f.StartDate != nil && *f.StartDate != "" {
		clause += fmt.Sprintf(" AND e.incurred_date >= $%d::date", i)
		args = append(args, *f.StartDate)
		i++
	}

	if f.EndDate != nil && *f.EndDate != "" {
		clause += fmt.Sprintf(" AND e.incurred_date <= $%d::date", i)
		args = append(args, *f.EndDate)
		i++
	}

	if len(f.Category) > 0 {
		clause += fmt.Sprintf(" AND e.category = ANY($%d::text[])", i)
		args = append(args, arrayLiteral(f.Category))
		i++
	}

	if len(f.Statuses) > 0 {
		clause += fmt.Sprintf(" AND e.status = ANY($%d::text[])", i)
		args = append(args, arrayLiteral(f.Statuses))
		i++
	}

	_ = i
	return clause, args
}
