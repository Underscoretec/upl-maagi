package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	reportingServices "maagi/internal/modules/reporting/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PgxKPIReader is the production services.KPIReader. Every count/sum is
// tenant-scoped and run through database.InTenantTx (the queried tables — owner,
// property, rental, maintenance, financial — are RLS-fenced, so the tenant GUC
// must be set). Each metric runs in its own tenant tx so a query against a
// not-yet-migrated table degrades that metric to zero without poisoning the rest
// (matching the service's original per-query graceful behaviour).
type PgxKPIReader struct {
	pool *pgxpool.Pool
}

// NewPgxKPIReader constructs the reader over the RLS-fenced pool.
func NewPgxKPIReader(pool *pgxpool.Pool) *PgxKPIReader {
	return &PgxKPIReader{pool: pool}
}

// count runs a single COUNT/scalar query in its own tenant tx.
func (r *PgxKPIReader) count(ctx context.Context, tenantID sharedDomain.ID, sql string, args ...any) (int64, error) {
	var n int64
	fullArgs := append([]any{tenantID.String()}, args...)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, sql, fullArgs...).Scan(&n)
		})
	if err != nil {
		return 0, err
	}
	return n, nil
}

// countOrZero is count with per-metric error tolerance (for the dashboard).
func (r *PgxKPIReader) countOrZero(ctx context.Context, tenantID sharedDomain.ID, sql string, args ...any) int64 {
	n, err := r.count(ctx, tenantID, sql, args...)
	if err != nil {
		return 0
	}
	return n
}

func (r *PgxKPIReader) CountOwnersExcludingDeleted(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID,
		`SELECT COUNT(*) FROM owner.owners WHERE tenant_id = $1::uuid AND status != 'deleted'`)
}

func (r *PgxKPIReader) CountProperties(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID) (int64, error) {
	if ownerID != nil {
		return r.count(ctx, tenantID,
			`SELECT COUNT(*) FROM property.properties WHERE tenant_id = $1::uuid AND owner_id = $2::uuid`,
			ownerID.String())
	}
	return r.count(ctx, tenantID,
		`SELECT COUNT(*) FROM property.properties WHERE tenant_id = $1::uuid`)
}

func (r *PgxKPIReader) CountActiveRenters(ctx context.Context, tenantID sharedDomain.ID, propertyID *sharedDomain.ID) (int64, error) {
	if propertyID != nil {
		return r.count(ctx, tenantID,
			`SELECT COUNT(*) FROM rental.leases
			 WHERE tenant_id = $1::uuid AND status IN ('active','pending') AND property_id = $2::uuid`,
			propertyID.String())
	}
	return r.count(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.leases
		 WHERE tenant_id = $1::uuid AND status IN ('active','pending')`)
}

func (r *PgxKPIReader) CountMaintenanceByStatus(ctx context.Context, tenantID sharedDomain.ID, status string) (int64, error) {
	return r.count(ctx, tenantID,
		`SELECT COUNT(*) FROM maintenance.maintenance_requests WHERE tenant_id = $1::uuid AND status = $2`,
		status)
}

func (r *PgxKPIReader) SumPaidRevenueForMonth(ctx context.Context, tenantID sharedDomain.ID, month string) (int64, string, error) {
	var amount int64
	var currency string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(total_amount), 0), COALESCE(MAX(currency), 'XOF')
				FROM financial.invoices
				WHERE tenant_id = $1::uuid AND status = 'paid'
				  AND DATE_TRUNC('month', due_date) = $2::date`,
				tenantID.String(), month+"-01").Scan(&amount, &currency)
		})
	if err != nil {
		return 0, "", err
	}
	return amount, currency, nil
}

// SumActiveLeaseRentForPeriod sums rental.leases.monthly_rent (a JSONB
// {amount,currency} money field — see
// internal/modules/rental/infrastructure/repositories/lease_pgx_queries.go's
// GetLeaseStats for the same (monthly_rent->>'amount')::bigint cast pattern)
// for leases ACTIVE during [periodFrom, periodTo]: status='active' AND the
// lease's [start_date, end_date] overlaps the window. Backs the Financial
// Control Center's ExpectedIncome (Fix 2,
// finance-control-center-and-clearance.md) — "expected rent this month from
// the active portfolio", not a sum of invoices actually issued.
func (r *PgxKPIReader) SumActiveLeaseRentForPeriod(ctx context.Context, tenantID sharedDomain.ID, periodFrom, periodTo time.Time) (int64, string, error) {
	var amount int64
	var currency string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(SUM((monthly_rent->>'amount')::bigint), 0),
				       COALESCE(MAX(monthly_rent->>'currency'), 'XOF')
				FROM rental.leases
				WHERE tenant_id = $1::uuid
				  AND status = 'active'
				  AND start_date <= $3::date AND end_date >= $2::date`,
				tenantID.String(), periodFrom, periodTo).Scan(&amount, &currency)
		})
	if err != nil {
		return 0, "", err
	}
	return amount, currency, nil
}

func (r *PgxKPIReader) DashboardCounts(ctx context.Context, tenantID sharedDomain.ID) (*reportingServices.KPIDashboardCounts, error) {
	c := &reportingServices.KPIDashboardCounts{RevenueCurrency: "XOF"}

	c.OwnerCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM owner.owners WHERE tenant_id = $1::uuid AND status != 'deleted'`)
	// Active/inactive owners are derived from the ENGAGEMENT PORTFOLIO, not the
	// stored owner.owners.status flag — the flag drifts (an owner defaulted to
	// 'active' at import but holding no active engagement inflated this count;
	// see the 92-vs-91 drift in the status-model design note). "Active" = the
	// owner has ≥1 active engagement (the same rule the ledger's owner lifecycle
	// projection uses), so the dashboard and the Owner Trust Ledgers tab agree.
	c.ActiveOwnerCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM owner.owners o
		 WHERE o.tenant_id = $1::uuid AND o.status != 'deleted'
		   AND EXISTS (SELECT 1 FROM engagement.engagements e
		               WHERE e.owner_id = o.id AND e.tenant_id = o.tenant_id
		                 AND e.status = 'active')`)
	c.InactiveOwnerCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM owner.owners o
		 WHERE o.tenant_id = $1::uuid AND o.status != 'deleted'
		   AND NOT EXISTS (SELECT 1 FROM engagement.engagements e
		                   WHERE e.owner_id = o.id AND e.tenant_id = o.tenant_id
		                     AND e.status = 'active')`)

	// Managed properties (exclude terminated/inactive/sold).
	c.ManagedPropertyCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM property.properties
		 WHERE tenant_id = $1::uuid AND property_status NOT IN ('terminated','inactive','sold')`)
	c.PropertiesWithLeases = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM property.properties p
		 WHERE p.tenant_id = $1::uuid AND p.property_status NOT IN ('terminated','inactive','sold')
		   AND EXISTS (SELECT 1 FROM rental.leases l
		               WHERE l.property_id = p.id AND l.status IN ('active','pending') AND l.tenant_id = p.tenant_id)`)

	c.RenterCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.leases WHERE tenant_id = $1::uuid AND status IN ('active','pending')`)

	c.MaintenancePending = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM maintenance.maintenance_requests
		 WHERE tenant_id = $1::uuid AND status IN ('submitted','reviewing','assessing')`)
	c.MaintenanceInProgress = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM maintenance.maintenance_requests
		 WHERE tenant_id = $1::uuid AND status IN ('approved','assigned','scheduled','in_progress','on_hold','follow_up')`)

	startOfMonth := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -time.Now().Day()+1)
	c.MaintenanceCompleted = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM maintenance.maintenance_requests
		 WHERE tenant_id = $1::uuid AND status = 'completed' AND completed_at >= $2`,
		startOfMonth)

	// Revenue (current month) — graceful.
	currentMonth := time.Now().Format("2006-01")
	if amount, currency, err := r.SumPaidRevenueForMonth(ctx, tenantID, currentMonth); err == nil {
		c.RevenueAmount = amount
		c.RevenueCurrency = currency
	}

	c.ArrearsCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM financial.renter_accounts WHERE tenant_id = $1::uuid AND status = 'in_arrears'`)
	c.LeaseCount = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.leases WHERE tenant_id = $1::uuid AND status = 'active'`)

	return c, nil
}

// OverviewCounts backs the agency-wide Home/Overview aggregation
// (KPITrackerService.GetAgencyOverview). Every metric runs in its own tenant
// tx via countOrZero, so a query against a not-yet-migrated table degrades
// that metric to zero without poisoning the rest.
func (r *PgxKPIReader) OverviewCounts(ctx context.Context, tenantID sharedDomain.ID) (*reportingServices.OverviewCounts, error) {
	c := &reportingServices.OverviewCounts{}

	// Active prospects — still in the pipeline (not converted/rejected/closed).
	c.ActiveProspects = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.prospects
		 WHERE tenant_id = $1::uuid AND status IN ('prospect','applicant','in_vetting','approved','visiting')`)

	// Viewings scheduled in the next 7 days.
	c.ViewingsThisWeek = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM property.property_viewings
		 WHERE tenant_id = $1::uuid AND status NOT IN ('cancelled')
		   AND scheduled_at >= now() AND scheduled_at < now() + interval '7 days'`)

	// Applications formally submitted and awaiting a vetting decision.
	c.ApplicationsUnderReview = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.prospects
		 WHERE tenant_id = $1::uuid AND status IN ('applicant','in_vetting')`)

	// Planned move-ins — prospects past lease signature/payment, pipelined
	// toward a physical move-in but not yet handed the keys.
	c.PlannedMoveIns = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.prospects
		 WHERE tenant_id = $1::uuid AND status IN ('payment_received','pre_delivery','delivering')`)

	// Active leases ending within 60 days — COUNT variant of
	// LeaseRepository.FindExpiringLeases(60, tenantID).
	c.LeasesExpiring60d = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.leases
		 WHERE tenant_id = $1::uuid AND status = 'active' AND end_date <= now() + interval '60 days'`)

	// "Available soon" — no dedicated unit status exists yet, so this is
	// derived as active leases ending within 30 days (their unit will become
	// vacant soon).
	c.AvailableSoonUnits = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM rental.leases
		 WHERE tenant_id = $1::uuid AND status = 'active'
		   AND end_date BETWEEN now() AND now() + interval '30 days'`)

	// Payments stuck in pending/processing beyond the reconciliation
	// sweeper's default MinAge (15 minutes) — mirrors
	// financial.list_stuck_pending_payments' criteria, tenant-scoped.
	c.TransactionsToReconcile = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM financial.payments
		 WHERE tenant_id = $1::uuid AND status IN ('pending','processing')
		   AND created_at < now() - interval '15 minutes'`)

	// Open maintenance requests at the top priority level. Priority is what
	// staff and renters set; the urgency column stays at its 'normal' default.
	c.UrgentMaintenance = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM maintenance.maintenance_requests
		 WHERE tenant_id = $1::uuid AND priority = 'urgent'
		   AND status NOT IN ('completed','rejected','cancelled')`)

	// New maintenance requests nobody has picked up yet.
	c.NewMaintenance = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM maintenance.maintenance_requests
		 WHERE tenant_id = $1::uuid AND status = 'submitted'`)

	// Owner statements awaiting a reviewer/owner decision.
	c.OwnerDecisionsPending = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM owner.owner_statements
		 WHERE tenant_id = $1::uuid AND status = 'pending_review'`)

	// Owner statements that are finalized/issued but not yet sent to the owner.
	c.StatementsNotDistributed = r.countOrZero(ctx, tenantID,
		`SELECT COUNT(*) FROM owner.owner_statements
		 WHERE tenant_id = $1::uuid AND status IN ('finalized','issued') AND sent_date IS NULL`)

	return c, nil
}

// RecentMaintenanceRequests returns the newest maintenance requests as
// recent-activity items, with the requester's name, the request title and its
// unit/property for the client to word the line.
func (r *PgxKPIReader) RecentMaintenanceRequests(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]reportingServices.ActivityFeedItem, error) {
	items := []reportingServices.ActivityFeedItem{}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT m.title, m.created_at,
				        COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), ''),
				        COALESCE(un.unit_number, ''), COALESCE(p.title, '')
				 FROM maintenance.maintenance_requests m
				 LEFT JOIN identity.users u ON u.id = m.requestor_id
				 LEFT JOIN property.units un ON un.id = m.unit_id
				 LEFT JOIN property.properties p ON p.id = m.property_id
				 WHERE m.tenant_id = $1::uuid
				 ORDER BY m.created_at DESC
				 LIMIT $2`, tenantID.String(), limit)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var title, requester, unit, property string
				var at time.Time
				if err := rows.Scan(&title, &at, &requester, &unit, &property); err != nil {
					return err
				}
				items = append(items, reportingServices.ActivityFeedItem{
					Type:    "maintenance",
					Summary: maintenanceActivitySummary(requester, title, unit, property),
					At:      at,
					Code:    reportingServices.ActivityCodeMaintenanceRequestCreated,
					Params: map[string]string{
						"requester": requester,
						"title":     title,
						"unit":      unit,
						"property":  property,
					},
				})
			}
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// maintenanceActivitySummary is the English fallback line for a new request.
func maintenanceActivitySummary(requester, title, unit, property string) string {
	who := requester
	if who == "" {
		who = "Someone"
	}
	where := property
	if unit != "" {
		where = "Unit " + unit
	}
	if where == "" {
		return fmt.Sprintf("%s reported '%s'", who, title)
	}
	return fmt.Sprintf("%s reported '%s', %s", who, title, where)
}
