package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RenterListEnrichmentRepository provides optimised, read-only aggregate
// queries used to enrich the agency renter-list endpoint (GET /api/v1/renters)
// with each renter's current active lease + outstanding balance, plus a
// tenant-wide portfolio summary for KPI cards.
//
// Hand-rolled pgx (raw SQL) because the queries span the rental and property
// schemas, mirroring the established pattern in renter_portal_repo_dashboard.go.
// All queries run inside runInTenantTx on the pilot pool so RLS (the tenant
// GUC) is applied.
//
// This repository is deliberately separate from RenterProfileRepositoryImpl
// and wired into RenterProfileService as an optional dependency
// (RenterProfileService.SetListEnrichmentRepository) — nil-safe, so
// ListRenterProfilesEnriched degrades to omitting the enrichment fields when
// it isn't wired (e.g. in service unit tests that construct the service
// directly without a pgx pool).
type RenterListEnrichmentRepository struct {
	pool *pgxpool.Pool
}

// NewRenterListEnrichmentRepository creates a new RenterListEnrichmentRepository.
func NewRenterListEnrichmentRepository(pool *pgxpool.Pool) *RenterListEnrichmentRepository {
	return &RenterListEnrichmentRepository{pool: pool}
}

// RenterActiveLeaseSummary is the renter list's per-item "active_lease" view:
// the renter's most-recently-started active lease.
type RenterActiveLeaseSummary struct {
	LeaseID      domain.ID
	PropertyName string
	UnitLabel    string
	StartDate    time.Time
	EndDate      time.Time
	MonthlyRent  domain.Money
	// PaymentFrequency is the lease's effective payment cadence: monthly |
	// bimonthly | quarterly | quadrimonthly | semi_annually | annually.
	PaymentFrequency rentalDomain.PaymentFrequency
	// AmountDueNextCycle = MonthlyRent × PaymentFrequency.MonthsPerPeriod() —
	// what the renter actually owes for their next billing cycle (rent is not
	// always monthly).
	AmountDueNextCycle domain.Money
}

// RenterBalanceInfo is the renter list's per-item enrichment payload: the
// renter's current active lease (nil if none) and their outstanding balance
// summed across all active leases (zero if none/nothing owed).
type RenterBalanceInfo struct {
	ActiveLease *RenterActiveLeaseSummary
	Outstanding int64 // minor units, tenant currency
}

// RenterPortfolioSummary is the renter list's tenant-wide "summary" object,
// computed across ALL of the tenant's renters/active leases — independent of
// the current page.
type RenterPortfolioSummary struct {
	TotalRenters           int64
	ActiveRenters          int64
	FormerRenters          int64
	WithOutstanding        int64
	TotalOutstanding       int64 // minor units, tenant currency
	TotalMonthlyRentActive int64 // minor units, tenant currency
}

// GetRenterBalances returns active-lease + outstanding-balance info for the
// given renter IDs (typically one page of the renter list).
//
// The two halves are sourced independently and merged by renter ID:
//
//   - active_lease comes from rental.leases (unchanged): "most recently
//     started" picks the active lease with the latest start_date when a
//     renter (unusually) has more than one active lease. Renters with no
//     active lease simply get ActiveLease = nil.
//   - outstanding comes from financial.invoices (this system is
//     invoice-first — rental.rent_payments is not populated in production, so
//     summing it always yielded 0). See openInvoiceOutstandingByClientSQL's
//     doc comment for the query. A renter can have an outstanding balance
//     with no active lease
//     (e.g. a former renter with an unpaid invoice) — callers should not
//     assume ActiveLease != nil whenever Outstanding > 0.
//
// Renters absent from the returned map have neither an active lease nor any
// outstanding balance; callers should treat both as zero/nil.
func (r *RenterListEnrichmentRepository) GetRenterBalances(ctx context.Context, tenantID domain.ID, renterIDs []domain.ID) (map[domain.ID]RenterBalanceInfo, error) {
	result := make(map[domain.ID]RenterBalanceInfo, len(renterIDs))
	if len(renterIDs) == 0 {
		return result, nil
	}

	idStrs := make([]string, len(renterIDs))
	for i, id := range renterIDs {
		idStrs[i] = id.String()
	}

	type leaseRow struct {
		RenterID         string    `db:"renter_id"`
		LeaseID          string    `db:"lease_id"`
		PropertyName     string    `db:"property_name"`
		UnitLabel        string    `db:"unit_label"`
		StartDate        time.Time `db:"start_date"`
		EndDate          time.Time `db:"end_date"`
		RentAmount       int64     `db:"rent_amount"`
		RentCurrency     string    `db:"rent_currency"`
		PaymentFrequency string    `db:"payment_frequency"`
	}

	leaseSQL := `
		SELECT
			l.renter_id::text                                                   AS renter_id,
			l.id::text                                                          AS lease_id,
			COALESCE(p.title, p.property_code, '')                              AS property_name,
			COALESCE(u.unit_number, '')                                         AS unit_label,
			l.start_date,
			l.end_date,
			(COALESCE((l.monthly_rent->>'amount')::bigint, 0) +
			 COALESCE((SELECT SUM((fee->'amount'->>'amount')::bigint)
			           FROM jsonb_array_elements(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) fee), 0)
			)                                                                    AS rent_amount,
			COALESCE(l.monthly_rent->>'currency', l.currency, 'XOF')           AS rent_currency,
			-- Effective payment cadence: lease L3 override (config.entity_configs, CFG.C3.5 — the
			-- rental.leases.settings column was dropped) > lease terms > platform default. The store holds
			-- only a per-lease delta, so a lease that didn't override frequency yields NULL and falls through
			-- to terms, exactly as the old column path did (tenant-level override intentionally omitted here —
			-- not worth a join for a list-view label).
			COALESCE(
				(SELECT ec.overrides->>'billing.payment_schedule.frequency'
				   FROM config.entity_configs ec
				  WHERE ec.entity_type = 'lease' AND ec.entity_id = l.id),
				l.terms->>'payment_frequency', 'monthly') AS payment_frequency
		FROM rental.leases l
		JOIN property.properties p ON p.id = l.property_id
		LEFT JOIN property.units u ON u.id = l.unit_id
		WHERE l.renter_id::text = ANY(?)
		  AND l.tenant_id = ?
		  AND l.status = 'active'
		  AND l.deleted_at IS NULL
		ORDER BY l.renter_id, l.start_date DESC
	`

	type outstandingRow struct {
		RenterID    string `db:"renter_id"`
		Outstanding int64  `db:"outstanding"`
	}

	var leaseRows []leaseRow
	var outstandingRows []outstandingRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		if leaseRows, e = portalCollect[leaseRow](ctx, tx, leaseSQL, idStrs, tenantID); e != nil {
			return e
		}
		outstandingRows, e = portalCollect[outstandingRow](ctx, tx, openInvoiceOutstandingByClientSQL, idStrs, tenantID)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get renter balances: %w", err)
	}

	for _, row := range leaseRows {
		renterID, parseErr := domain.ParseID(row.RenterID)
		if parseErr != nil {
			continue
		}
		if _, exists := result[renterID]; exists {
			// Already populated from a previous (more recently started) row for
			// this renter — ORDER BY start_date DESC means the first row wins.
			continue
		}
		leaseID, _ := domain.ParseID(row.LeaseID)
		freq := rentalDomain.PaymentFrequency(row.PaymentFrequency)
		if !freq.IsValid() {
			freq = rentalDomain.PaymentFrequencyMonthly
		}
		result[renterID] = RenterBalanceInfo{
			ActiveLease: &RenterActiveLeaseSummary{
				LeaseID:          leaseID,
				PropertyName:     row.PropertyName,
				UnitLabel:        row.UnitLabel,
				StartDate:        row.StartDate,
				EndDate:          row.EndDate,
				MonthlyRent:      domain.Money{Amount: row.RentAmount, Currency: row.RentCurrency},
				PaymentFrequency: freq,
				AmountDueNextCycle: domain.Money{
					Amount:   row.RentAmount * int64(freq.MonthsPerPeriod()),
					Currency: row.RentCurrency,
				},
			},
		}
	}

	for _, row := range outstandingRows {
		renterID, parseErr := domain.ParseID(row.RenterID)
		if parseErr != nil {
			continue
		}
		info := result[renterID] // zero value (ActiveLease=nil) if absent — fine, merged below.
		info.Outstanding = row.Outstanding
		result[renterID] = info
	}

	return result, nil
}

// openInvoiceOutstandingByClientSQL sums financial.invoices.outstanding_amount
// (JSONB {amount, currency} minor units — the authoritative field; the legacy
// numeric total_amount/paid_amount/balance_amount columns are not populated in
// this invoice-first system) per renter, for "open" invoices only.
//
// client_id IS the renter-profile id (rental.renters.id), not a user id — see
// migration 20260924203749_backfill_invoice_client_id_to_renter_profile.sql —
// so this joins directly on the renter ID with no lease indirection needed
// (simpler and correct even for renters between leases).
//
// "Open" = sent | partial | overdue (excludes draft/paid/cancelled/refunded).
// Per-invoice outstanding is clamped to >= 0 before summing so a credit
// (over-paid) invoice never offsets another invoice's arrears, mirroring the
// clamping convention in renter_balances_aggregator.go.
const openInvoiceOutstandingByClientSQL = `
	SELECT
		i.client_id::text                                                AS renter_id,
		SUM(GREATEST(COALESCE((i.outstanding_amount->>'amount')::bigint, 0), 0)) AS outstanding
	FROM financial.invoices i
	WHERE i.client_id::text = ANY(?)
	  AND i.tenant_id = ?
	  AND i.status IN ('sent', 'partial', 'overdue')
	GROUP BY i.client_id
`

// GetPortfolioSummary returns tenant-wide renter/lease KPI aggregates,
// independent of any pagination — used to populate the renter list's
// "summary" object.
func (r *RenterListEnrichmentRepository) GetPortfolioSummary(ctx context.Context, tenantID domain.ID) (*RenterPortfolioSummary, error) {
	type summaryRow struct {
		TotalRenters           int64 `db:"total_renters"`
		ActiveRenters          int64 `db:"active_renters"`
		FormerRenters          int64 `db:"former_renters"`
		WithOutstanding        int64 `db:"with_outstanding"`
		TotalOutstanding       int64 `db:"total_outstanding"`
		TotalMonthlyRentActive int64 `db:"total_monthly_rent_active"`
	}

	// total_monthly_rent_active still sources from rental.leases (unchanged —
	// active-lease rent isn't invoice-derived). total_outstanding /
	// with_outstanding now source from financial.invoices' open invoices
	// (see openInvoiceOutstandingByClientSQL's doc comment for why: this system
	// is invoice-first and rental.rent_payments is not populated).
	sqlText := `
		WITH renter_counts AS (
			SELECT
				COUNT(*)                                     AS total_renters,
				COUNT(*) FILTER (WHERE status = 'active')    AS active_renters,
				COUNT(*) FILTER (WHERE status = 'former')    AS former_renters
			FROM rental.renters
			WHERE tenant_id = ?
		),
		active_lease_rent AS (
			SELECT
				COALESCE(SUM(
					COALESCE((l.monthly_rent->>'amount')::bigint, 0) +
					COALESCE((SELECT SUM((fee->'amount'->>'amount')::bigint)
					          FROM jsonb_array_elements(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) fee), 0)
				), 0) AS total_monthly_rent_active
			FROM rental.leases l
			WHERE l.tenant_id = ?
			  AND l.status = 'active'
			  AND l.deleted_at IS NULL
		),
		renter_outstanding AS (
			SELECT
				i.client_id AS renter_id,
				SUM(GREATEST(COALESCE((i.outstanding_amount->>'amount')::bigint, 0), 0)) AS outstanding
			FROM financial.invoices i
			WHERE i.tenant_id = ?
			  AND i.status IN ('sent', 'partial', 'overdue')
			  AND i.client_id IS NOT NULL
			GROUP BY i.client_id
		)
		SELECT
			rc.total_renters,
			rc.active_renters,
			rc.former_renters,
			COALESCE((SELECT COUNT(*) FROM renter_outstanding WHERE outstanding > 0), 0)  AS with_outstanding,
			COALESCE((SELECT SUM(outstanding) FROM renter_outstanding), 0)                AS total_outstanding,
			alr.total_monthly_rent_active
		FROM renter_counts rc, active_lease_rent alr
	`

	var row summaryRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		row, _, e = portalOne[summaryRow](ctx, tx, sqlText, tenantID, tenantID, tenantID)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get renter portfolio summary: %w", err)
	}

	return &RenterPortfolioSummary{
		TotalRenters:           row.TotalRenters,
		ActiveRenters:          row.ActiveRenters,
		FormerRenters:          row.FormerRenters,
		WithOutstanding:        row.WithOutstanding,
		TotalOutstanding:       row.TotalOutstanding,
		TotalMonthlyRentActive: row.TotalMonthlyRentActive,
	}, nil
}
