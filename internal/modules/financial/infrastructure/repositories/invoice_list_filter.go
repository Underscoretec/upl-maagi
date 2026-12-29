package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// ListByFilter pages the tenant's invoices that match EVERY filter that is set
// (status, client, type, search on client name or number, issue date range, both
// ends inclusive and either end optional). Hand-written pgx like the search
// reader: a COUNT and a page of ids under one RLS tx, then each id is hydrated
// through FindByID so the row and item mapping is shared.
func (r *InvoiceRepository) ListByFilter(ctx context.Context, tenantID sharedDomain.ID, f domain.InvoiceListFilter, limit, offset int) ([]*domain.Invoice, int64, error) {
	where, args := invoiceListWhere(tenantID, f)

	var (
		ids   []sharedDomain.ID
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM financial.invoices WHERE "+where, args...).Scan(&total); err != nil {
				return fmt.Errorf("count invoices: %w", err)
			}
			pageArgs := append(append([]any{}, args...), limit, offset)
			rows, err := tx.Query(ctx,
				fmt.Sprintf("SELECT id::text FROM financial.invoices WHERE %s ORDER BY created_at DESC, id LIMIT $%d OFFSET $%d",
					where, len(args)+1, len(args)+2), pageArgs...)
			if err != nil {
				return fmt.Errorf("list invoices: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var s string
				if err := rows.Scan(&s); err != nil {
					return err
				}
				if id, perr := sharedDomain.ParseID(s); perr == nil {
					ids = append(ids, id)
				}
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, err
	}

	result := make([]*domain.Invoice, 0, len(ids))
	for _, id := range ids {
		inv, ferr := r.FindByID(ctx, tenantID, id)
		if ferr != nil {
			return nil, 0, ferr
		}
		if inv != nil {
			result = append(result, inv)
		}
	}
	return result, total, nil
}

// invoiceListWhere builds the WHERE clause and its arguments for a filter.
func invoiceListWhere(tenantID sharedDomain.ID, f domain.InvoiceListFilter) (string, []any) {
	conds := []string{"tenant_id = $1::uuid"}
	args := []any{tenantID.String()}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if f.Status != "" {
		add("status = ?", string(f.Status))
	}
	if f.ClientID != nil {
		add("client_id = ?::uuid", f.ClientID.String())
	}
	if f.Type != "" {
		add("invoice_type = ?", f.Type)
	}
	if f.Search != "" {
		args = append(args, f.Search)
		conds = append(conds, searchsql.AnyContains([]string{"client_name", "invoice_number"}, fmt.Sprintf("$%d", len(args))))
	}
	if f.From != nil {
		add("issue_date >= ?::date", f.From.Format("2006-01-02"))
	}
	if f.To != nil {
		add("issue_date <= ?::date", f.To.Format("2006-01-02"))
	}
	return strings.Join(conds, " AND "), args
}
