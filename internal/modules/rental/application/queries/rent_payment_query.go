// Package queries provides parameterised SQL builders for the rental module.
// These functions are shared by two delivery paths that must stay in semantic
// sync:
//
//  1. The existing list endpoints (e.g. GET /api/v1/rental/payments) backed by
//     RentPaymentRepositoryImpl.List and the search methods in the same repo.
//  2. The detail-mode aggregator inside the agency rollup worker
//     (internal/modules/reporting/application/services/aggregators/renter_balances_aggregator.go).
//
// Rule: any change to which rows are considered "active", which statuses are
// valid, or how date bounds are applied must be made here — not duplicated in
// the aggregator or the repository.
package queries

import (
	"fmt"

	"maagi/internal/shared/domain"
)

// RentPaymentFilters captures every filter dimension supported across both the
// list endpoint and the detail-mode rollup worker.  All pointer fields are
// optional; a nil value means "no filter on this field".
type RentPaymentFilters struct {
	// TenantID is required — every query must be tenant-scoped.
	TenantID domain.ID

	// LeaseID limits results to a single lease.
	LeaseID *domain.ID

	// RenterID filters via the JOIN rental.leases l ON l.renter_id = RenterID.
	RenterID *domain.ID

	// StartDate / EndDate are inclusive bounds on rent_payments.due_date ("YYYY-MM-DD").
	StartDate *string
	EndDate   *string

	// Statuses filters by payment status values (pending / partial / paid / overdue / waived).
	// An empty slice means "all statuses".
	Statuses []string

	// Source filters by the origination channel (manual / import / api).
	Source *string

	// BillingMode, when set, restricts to leases in that ledger feeder mode
	// ("schedule" / "invoice"). Used by the renter-balances detail re-source
	// (IF-7) to take only schedule-mode leases from rent_payments; invoice-mode
	// leases are sourced from the invoice ledger instead.
	BillingMode string

	// ImportJobID filters by import_job_id — useful when the rollup worker scopes
	// a report to a single import batch.
	ImportJobID *domain.ID

	// MinOutstanding filters to payments where balance >= MinOutstanding minor units.
	// NOTE: this is a post-DB filter applied by the caller for rollup mode; it IS
	// pushed to SQL for detail mode (the SQL clause is included in the built query).
	MinOutstanding *int64

	// Page and PageSize control LIMIT/OFFSET in BuildRentPaymentSelectSQL.
	// Pass Page=0 or PageSize=0 to omit pagination (useful for rollup mode and
	// any caller that handles pagination externally).
	Page     int
	PageSize int

	// OrderBy is the ORDER BY clause (e.g. "r.renter_code, rp.lease_id, rp.due_date").
	// When empty, BuildRentPaymentSelectSQL applies the default detail order:
	//   r.renter_code, rp.lease_id, rp.due_date
	// and BuildRentPaymentCountSQL omits ORDER BY.
	OrderBy string
}

// BuildRentPaymentSelectSQL returns a parameterised SELECT for the detail
// columns described in the agency rollup proposal, together with the bound
// positional args.  The caller appends LIMIT/OFFSET by calling with non-zero
// Page/PageSize.
//
// The returned SQL joins:
//
//	rental.rent_payments rp
//	JOIN rental.leases l ON l.id = rp.lease_id
//	LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = rp.tenant_id
//
// All columns match the scan order expected by the renter_balances detail
// aggregator.
func BuildRentPaymentSelectSQL(f RentPaymentFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildRentPaymentSelectSQL: TenantID is required")
	}

	where, args := buildRentPaymentWhere(f)

	orderBy := f.OrderBy
	if orderBy == "" {
		orderBy = "r.renter_code, rp.lease_id, rp.due_date"
	}

	q := `SELECT
    rp.id                                        AS payment_id,
    rp.lease_id,
    COALESCE(l.lease_number, '')                 AS lease_number,
    l.renter_id                             AS renter_id,
    COALESCE(r.renter_code, '')                  AS renter_code,
    COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '') AS renter_name,
    l.property_id,
    l.unit_id,
    rp.period_start::text,
    rp.period_end::text,
    rp.due_date::text,
    COALESCE((rp.amount_due->>'amount')::bigint, 0)                                                AS total_amount,
    COALESCE((rp.amount_paid->>'amount')::bigint, 0)                                               AS paid_amount,
    COALESCE((rp.amount_due->>'amount')::bigint - (rp.amount_paid->>'amount')::bigint, 0)          AS balance,
    COALESCE((rp.late_fee_amount->>'amount')::bigint, 0)                                           AS late_fee,
    rp.status,
    COALESCE(rp.source, '')                                                                        AS source,
    rp.import_job_id,
    COALESCE(rp.amount_due->>'currency', 'XOF')                                                    AS currency
FROM rental.rent_payments rp
JOIN rental.leases l ON l.id = rp.lease_id
LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = rp.tenant_id` +
		where +
		"\nORDER BY " + orderBy

	if f.Page > 0 && f.PageSize > 0 {
		offset := (f.Page - 1) * f.PageSize
		q += fmt.Sprintf("\nLIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
		args = append(args, f.PageSize, offset)
	}

	return q, args, nil
}

// BuildRentPaymentCountSQL returns a parameterised COUNT(*) for the same
// filter set.  Use this to retrieve the total row count before calling
// BuildRentPaymentSelectSQL for the data page.
func BuildRentPaymentCountSQL(f RentPaymentFilters) (string, []any, error) {
	if f.TenantID.IsEmpty() {
		return "", nil, fmt.Errorf("BuildRentPaymentCountSQL: TenantID is required")
	}

	where, args := buildRentPaymentWhere(f)

	q := `SELECT COUNT(*)
FROM rental.rent_payments rp
JOIN rental.leases l ON l.id = rp.lease_id
LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = rp.tenant_id` +
		where

	return q, args, nil
}

// buildRentPaymentWhere constructs the shared WHERE clause and arg slice.
// Positional placeholders start at $1.
func buildRentPaymentWhere(f RentPaymentFilters) (string, []any) {
	args := make([]any, 0, 8)
	i := 1

	clause := fmt.Sprintf(" WHERE rp.tenant_id = $%d", i)
	args = append(args, f.TenantID.String())
	i++

	if f.LeaseID != nil {
		clause += fmt.Sprintf(" AND rp.lease_id = $%d::uuid", i)
		args = append(args, f.LeaseID.String())
		i++
	}

	if f.StartDate != nil && *f.StartDate != "" {
		clause += fmt.Sprintf(" AND rp.due_date >= $%d::date", i)
		args = append(args, *f.StartDate)
		i++
	}

	if f.EndDate != nil && *f.EndDate != "" {
		clause += fmt.Sprintf(" AND rp.due_date <= $%d::date", i)
		args = append(args, *f.EndDate)
		i++
	}

	if f.ImportJobID != nil {
		clause += fmt.Sprintf(" AND rp.import_job_id = $%d::uuid", i)
		args = append(args, f.ImportJobID.String())
		i++
	}

	if f.Source != nil && *f.Source != "" {
		clause += fmt.Sprintf(" AND rp.source = $%d", i)
		args = append(args, *f.Source)
		i++
	}

	if len(f.Statuses) > 0 {
		clause += fmt.Sprintf(" AND rp.status = ANY($%d::text[])", i)
		args = append(args, arrayLiteral(f.Statuses))
		i++
	}

	if f.RenterID != nil {
		clause += fmt.Sprintf(" AND l.renter_id = $%d::uuid", i)
		args = append(args, f.RenterID.String())
		i++
	}

	if f.MinOutstanding != nil && *f.MinOutstanding > 0 {
		clause += fmt.Sprintf(" AND ((rp.amount_due->>'amount')::bigint - (rp.amount_paid->>'amount')::bigint) >= $%d", i)
		args = append(args, *f.MinOutstanding)
		i++
	}

	if f.BillingMode != "" {
		clause += fmt.Sprintf(" AND l.billing_mode = $%d", i)
		args = append(args, f.BillingMode)
		i++
	}

	_ = i // suppress "declared and not used" if no more clauses are added
	return clause, args
}

// arrayLiteral converts a string slice to a PostgreSQL text-array literal
// compatible with $N::text[].  Values are joined without quoting because all
// callers pass enum-like values (status strings, source strings) that contain
// no special characters.  If a caller ever needs to handle arbitrary strings,
// pass a []string driver value instead.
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
