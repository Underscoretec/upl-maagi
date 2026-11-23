package modules

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	reportingServices "maagi/internal/modules/reporting/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// proformaApprovalWorkItems implements reportingServices.WorkItemApprovalReader: proformas waiting for
// the agency owner's decision, shown in My Work (agency queue) and linking to the prospect.
type proformaApprovalWorkItems struct{ pool *pgxpool.Pool }

var _ reportingServices.WorkItemApprovalReader = proformaApprovalWorkItems{}

func (r proformaApprovalWorkItems) ListPendingApprovals(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]reportingServices.WorkApprovalItem, error) {
	out := []reportingServices.WorkApprovalItem{}
	if r.pool == nil {
		return out, nil
	}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT pf.id::text, pf.prospect_id::text, pf.version, pf.valid_until, pf.total_minor, pf.currency,
			       COALESCE(p.first_name, ''), COALESCE(p.last_name, '')
			FROM rental.prospect_proformas pf
			JOIN rental.prospects p ON p.id = pf.prospect_id
			WHERE pf.tenant_id = $1 AND pf.status = 'pending_approval'
			ORDER BY pf.valid_until NULLS LAST
			LIMIT $2`, tenantID.String(), limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, prospectID, currency, first, last string
			var version int
			var validUntil *time.Time
			var total *int64
			if err := rows.Scan(&id, &prospectID, &version, &validUntil, &total, &currency, &first, &last); err != nil {
				return err
			}
			subtitle := strings.TrimSpace(first + " " + last)
			if total != nil {
				subtitle = fmt.Sprintf("%s · %d %s", subtitle, *total, currency)
			}
			out = append(out, reportingServices.WorkApprovalItem{
				ID: id, Kind: "lease_terms_approval",
				Title:      fmt.Sprintf("Approve proforma v%d", version),
				Subtitle:   subtitle,
				LinkEntity: "prospect", LinkID: prospectID, DueAt: validUntil,
			})
		}
		return rows.Err()
	})
	return out, err
}
