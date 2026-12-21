package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// getByIDSQLC mirrors getByIDGORM over the pilot pool. Tenant scoping comes
// from database.TenantFromContext(ctx) since GetByID carries no tenantID
// parameter on the domain interface (matching the transaction/commission
// readers' GetByID convention).
func (r *InvoiceRepository) getByIDSQLC(ctx context.Context, id sharedDomain.ID) (*domain.Invoice, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	// InTenantTx (not RunInTenantTx): an import runs the whole job in one ambient
	// tx; a read-by-id issued right after an inline upsert must see that
	// same-tx (uncommitted) invoice. Enlists via savepoint when an ambient tx is
	// present; falls back to a fresh tx for normal API reads.
	err := database.InTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			inv, err := r.loadInvoiceAggregateOnTx(ctx, tx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = inv
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}
	return result, nil
}

// findByIDSQLC mirrors findByIDGORM over the pilot pool. Returns (nil, nil)
// when no matching record exists, matching the GORM path. The GORM body's
// "AND tenant_id = ?" is redundant with the RLS the RunInTenantTx(tenantID, …)
// connection already enforces, so the query itself is identical to GetByID's.
func (r *InvoiceRepository) findByIDSQLC(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	// InTenantTx: see getByIDSQLC — the import settle path (CorrelatePayment →
	// FindByID) must observe an invoice upserted earlier in the same ambient tx.
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			inv, err := r.loadInvoiceAggregateOnTx(ctx, tx, idToPgUUID(invoiceID))
			if err != nil {
				return err
			}
			result = inv
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find invoice by id: %w", err)
	}
	return result, nil
}

// getByNumberSQLC mirrors getByNumberGORM over the pilot pool.
func (r *InvoiceRepository) getByNumberSQLC(ctx context.Context, invoiceNumber string, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetInvoiceByNumber(ctx, invoiceNumber)
			if err != nil {
				return err
			}
			inv := invoiceRowToDomain(row)
			items, err := financialsqlc.NewQuerier(tx).GetInvoiceItemsByInvoiceID(ctx, row.ID)
			if err != nil {
				return err
			}
			inv.Items = invoiceItemRowsToDomain(items)
			if err := fillInvoiceClientSalutations(ctx, financialsqlc.NewQuerier(tx), inv.TenantID, inv); err != nil {
				return err
			}
			result = inv
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice by number: %w", err)
	}
	return result, nil
}

// findByNumberSQLC mirrors findByNumberGORM over the pilot pool. Returns
// (nil, nil) when no matching record exists, matching the GORM path. The GORM
// body never preloads Items, so this is an invoice-row-only read (no aggregate
// assembly) — reuses the same GetInvoiceByNumber query as getByNumberSQLC.
func (r *InvoiceRepository) findByNumberSQLC(ctx context.Context, tenantID sharedDomain.ID, invoiceNumber string) (*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetInvoiceByNumber(ctx, invoiceNumber)
			if err != nil {
				return err
			}
			result = invoiceRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find invoice by number: %w", err)
	}
	return result, nil
}

// findByExternalIDSQLC mirrors findByExternalIDGORM over the pilot pool.
// Returns (nil, nil) when no matching record exists, matching the GORM path.
func (r *InvoiceRepository) findByExternalIDSQLC(ctx context.Context, tenantID sharedDomain.ID, externalID string) (*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	// InTenantTx, like the by-number and by-lease-period lookups: the import's
	// idempotency and collision checks must see invoices created earlier in the same
	// job (one ambient tx, uncommitted). On a separate connection they missed them and
	// the import tried to create the invoice again (uq_invoice_lease_role_period).
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).FindInvoiceByExternalID(ctx, pgText(externalID))
			if err != nil {
				return err
			}
			inv := invoiceRowToDomain(row)
			items, err := financialsqlc.NewQuerier(tx).GetInvoiceItemsByInvoiceID(ctx, row.ID)
			if err != nil {
				return err
			}
			inv.Items = invoiceItemRowsToDomain(items)
			if err := fillInvoiceClientSalutations(ctx, financialsqlc.NewQuerier(tx), inv.TenantID, inv); err != nil {
				return err
			}
			result = inv
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find invoice by external id: %w", err)
	}
	return result, nil
}

// getByDocumentIDSQLC mirrors getByDocumentIDGORM over the pilot pool.
func (r *InvoiceRepository) getByDocumentIDSQLC(ctx context.Context, documentID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetInvoiceByDocumentID(ctx, documentID.String())
			if err != nil {
				return err
			}
			inv := invoiceRowToDomain(row)
			items, err := financialsqlc.NewQuerier(tx).GetInvoiceItemsByInvoiceID(ctx, row.ID)
			if err != nil {
				return err
			}
			inv.Items = invoiceItemRowsToDomain(items)
			if err := fillInvoiceClientSalutations(ctx, financialsqlc.NewQuerier(tx), inv.TenantID, inv); err != nil {
				return err
			}
			result = inv
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found for document")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice by document ID: %w", err)
	}
	return result, nil
}

// findRecurringInvoiceForLeasePeriodSQLC mirrors
// findRecurringInvoiceForLeasePeriodGORM over the pilot pool. Returns
// (nil, nil) when no matching record exists, matching the GORM path. The GORM
// body never preloads Items, so this is an invoice-row-only read.
func (r *InvoiceRepository) findRecurringInvoiceForLeasePeriodSQLC(ctx context.Context, tenantID, leaseID sharedDomain.ID, periodStart time.Time) (*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Invoice
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).FindRecurringInvoiceForLeasePeriod(ctx, financialdb.FindRecurringInvoiceForLeasePeriodParams{
				LeaseID: idToPgUUID(leaseID),
				Column2: pgTimestamptzFromTime(periodStart),
			})
			if err != nil {
				return err
			}
			result = invoiceRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find recurring invoice for lease %s period %s: %w", leaseID, periodStart.Format("2006-01"), err)
	}
	return result, nil
}

// loadInvoiceAggregateOnTx loads one invoice row by id plus its items, on an
// already-open tx — the shared aggregate-assembly body for GetByID/FindByID
// (the two reads that key on id alone).
func (r *InvoiceRepository) loadInvoiceAggregateOnTx(ctx context.Context, tx pgx.Tx, id pgtype.UUID) (*domain.Invoice, error) {
	q := financialsqlc.NewQuerier(tx)
	row, err := q.GetInvoiceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	inv := invoiceRowToDomain(row)
	items, err := q.GetInvoiceItemsByInvoiceID(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	inv.Items = invoiceItemRowsToDomain(items)
	if err := fillInvoiceClientSalutations(ctx, q, inv.TenantID, inv); err != nil {
		return nil, err
	}
	return inv, nil
}
