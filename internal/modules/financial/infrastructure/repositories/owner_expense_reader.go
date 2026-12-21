package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerExpenseReader implements aggregator.ExpenseReader by reading directly
// from financial.expenses under the caller's RLS context, on sqlc/pgx.
//
// RLS: financial.expenses AND property.properties both carry the same
// tenant_isolation policy keyed off app.current_tenant(); the read runs through
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id) so both tables
// are tenant-scoped by the ambient RLS connection — see the sqlc body in
// owner_expense_reader_sqlc_reader.go. (The former GORM fallback was removed once
// the pilot pool became mandatory — the app now fails to start without it.)
type OwnerExpenseReader struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerExpenseReader constructs an OwnerExpenseReader over the RLS-fenced
// sqlc/pgx pilot pool (always injected; the app does not start without it).
func NewOwnerExpenseReader(pilotPool *pgxpool.Pool) aggregator.ExpenseReader {
	return &OwnerExpenseReader{pilotPool: pilotPool}
}

// ownerExpenseProjection is the minimal column set needed by the aggregator.
type ownerExpenseProjection struct {
	ID           string
	PropertyID   *string
	VendorName   string
	Category     string
	Description  string
	IncurredDate string // formatted DD/MM/YYYY by SQL
	TotalAmount  int64
	Status       string

	Purpose       string
	FundedBy      string
	Channel       string
	ChannelDetail string
	RecipientName string
}

// ListByOwnerInPeriod returns approved or paid expenses attributed to ownerID
// for the closed [period.Start, period.End] interval. Attribution covers:
//
//   - bearer_type = 'owner' AND bearer_id = ownerID  (owner-direct expenses)
//   - property_id IN (SELECT id FROM property.properties WHERE owner_id = ownerID)
//     (property-linked expenses whose cost bearer is not explicitly the owner)
//
// incurred_date is the accounting anchor. Status filter: approved, paid only.
func (r *OwnerExpenseReader) ListByOwnerInPeriod(
	ctx context.Context,
	tenantID, ownerID sharedDomain.ID,
	period aggregator.Period,
) ([]aggregator.FinancialExpenseRow, error) {
	return r.listByOwnerInPeriodSQLC(ctx, tenantID, ownerID, period)
}

// ownerExpenseProjectionsToRows maps the shared ownerExpenseProjection shape
// onto the aggregator's FinancialExpenseRow DTO, preserving the
// skip-unparseable-ID-rather-than-fail semantics.
func ownerExpenseProjectionsToRows(rows []ownerExpenseProjection) []aggregator.FinancialExpenseRow {
	result := make([]aggregator.FinancialExpenseRow, 0, len(rows))
	for _, row := range rows {
		id, err := sharedDomain.ParseID(row.ID)
		if err != nil {
			// Skip rows with unparseable IDs rather than failing the whole call.
			continue
		}
		var propID *sharedDomain.ID
		if row.PropertyID != nil && *row.PropertyID != "" {
			parsed, parseErr := sharedDomain.ParseID(*row.PropertyID)
			if parseErr == nil {
				propID = &parsed
			}
		}
		result = append(result, aggregator.FinancialExpenseRow{
			ID:            id,
			PropertyID:    propID,
			VendorName:    row.VendorName,
			Category:      row.Category,
			Description:   row.Description,
			IncurredDate:  row.IncurredDate,
			TotalAmount:   row.TotalAmount,
			Status:        row.Status,
			Purpose:       row.Purpose,
			FundedBy:      row.FundedBy,
			Channel:       row.Channel,
			ChannelDetail: row.ChannelDetail,
			RecipientName: row.RecipientName,
		})
	}
	return result
}
