package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PaymentBatchSummaryReader computes the aggregates PaymentBatchService needs to
// build a payout batch summary. It replaces the service's former
// s.db.WithContext(ctx).Raw(...) GORM reads so the application service stays
// driver-free. Each aggregate runs in its own tenant-scoped read tx: a failure
// on one (e.g. a schema not present in a given deployment) yields 0 for that
// value instead of poisoning the others — mirroring the service's original
// warn-and-default-to-0 behaviour.
type PaymentBatchSummaryReader struct {
	pilotPool *pgxpool.Pool
	logger    sharedDomain.Logger
}

// NewPaymentBatchSummaryReader builds a reader over the RLS-fenced pool.
func NewPaymentBatchSummaryReader(pool *pgxpool.Pool, logger sharedDomain.Logger) *PaymentBatchSummaryReader {
	return &PaymentBatchSummaryReader{pilotPool: pool, logger: logger}
}

// BatchSummaryTotals returns, for the tenant over [monthStart, monthEnd]:
//   - invoiceModeLeases: count of invoice-mode leases (the caller fences on this)
//   - totalOwners:       distinct active owners
//   - totalProperties:   distinct properties paid in the window
//   - totalRent:         SUM(paid_amount) in the window (minor units)
//   - totalComm:         SUM(commission_amount) in the window
//   - totalExp:          SUM(total_amount->>'amount') for approved/paid expenses
//
// invoiceModeLeases is returned even on query error (defaulting to 0) so the
// caller's fence still runs; the other aggregates default to 0 with a warn.
func (r *PaymentBatchSummaryReader) BatchSummaryTotals(
	ctx context.Context,
	tenantID sharedDomain.ID,
	monthStart, monthEnd time.Time,
) (invoiceModeLeases, totalOwners, totalProperties, totalRent, totalComm, totalExp int64, err error) {
	tenant := tenantID.String()
	role := database.UserRoleFromContext(ctx)

	scan := func(label, sql string, args ...any) int64 {
		var v int64
		qErr := database.InTenantTx(ctx, r.pilotPool, tenant, role,
			func(ctx context.Context, tx pgx.Tx) error {
				return tx.QueryRow(ctx, sql, args...).Scan(&v)
			})
		if qErr != nil {
			r.logger.Warn("calculateBatchSummary: query failed, using 0",
				sharedDomain.Field{Key: "query", Value: label},
				sharedDomain.Field{Key: "error", Value: qErr.Error()})
			return 0
		}
		return v
	}

	// IF-11 G4 (fence): invoice-mode leases have no rental.rent_payments rows, so
	// the collected-rent aggregates below would under-count. The caller refuses to
	// build a summary when this is > 0.
	invoiceModeLeases = scan("invoice_mode_leases",
		`SELECT COUNT(*) FROM rental.leases
		 WHERE tenant_id = $1::uuid AND billing_mode = 'invoice' AND deleted_at IS NULL`,
		tenant)

	totalOwners = scan("owner_count",
		`SELECT COUNT(DISTINCT id) FROM owner.owners
		 WHERE tenant_id = $1::uuid AND status = 'active'`,
		tenant)

	// property_id lives on rental.leases, not rental.rent_payments (the service's
	// former query referenced rp.property_id, which does not exist — it silently
	// warned and returned 0; this reads the property off the lease join instead).
	totalProperties = scan("property_count",
		`SELECT COUNT(DISTINCT l.property_id)
		 FROM rental.rent_payments rp
		 JOIN rental.leases l ON l.id = rp.lease_id
		 WHERE l.tenant_id = $1::uuid
		   AND rp.payment_date BETWEEN $2 AND $3
		   AND l.property_id IS NOT NULL`,
		tenant, monthStart, monthEnd)

	totalRent = scan("rent_sum",
		`SELECT COALESCE(SUM(rp.paid_amount::bigint), 0)
		 FROM rental.rent_payments rp
		 JOIN rental.leases l ON l.id = rp.lease_id
		 WHERE l.tenant_id = $1::uuid
		   AND rp.payment_date BETWEEN $2 AND $3`,
		tenant, monthStart, monthEnd)

	totalComm = scan("commissions_sum",
		`SELECT COALESCE(SUM(commission_amount), 0)
		 FROM financial.commissions
		 WHERE tenant_id = $1::uuid
		   AND calculated_at BETWEEN $2 AND $3`,
		tenant, monthStart, monthEnd)

	// financial.expenses stores Money as JSONB {"amount": <int64 minor-units>}.
	totalExp = scan("expenses_sum",
		`SELECT COALESCE(SUM((total_amount->>'amount')::bigint), 0)
		 FROM financial.expenses
		 WHERE tenant_id = $1::uuid
		   AND incurred_date BETWEEN $2 AND $3
		   AND status IN ('approved', 'paid')`,
		tenant, monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"))

	return invoiceModeLeases, totalOwners, totalProperties, totalRent, totalComm, totalExp, nil
}
