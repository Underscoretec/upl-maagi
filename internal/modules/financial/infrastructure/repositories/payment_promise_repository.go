package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PaymentPromiseRepository implements domain.PaymentPromiseRepository on plain
// pgx over the RLS-fenced pilot pool — hand-rolled SQL (a small single-table
// repo), mirroring ReceiptRepository. Money columns are JSONB (sharedDomain.Money
// implements driver.Valuer/sql.Scanner); every op runs in its own tenant-scoped
// tx (database.RunInTenantTx).
type PaymentPromiseRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentPromiseRepository creates a pgx-backed PaymentPromiseRepository.
func NewPaymentPromiseRepository(pilotPool *pgxpool.Pool) *PaymentPromiseRepository {
	return &PaymentPromiseRepository{pilotPool: pilotPool}
}

var _ domain.PaymentPromiseRepository = (*PaymentPromiseRepository)(nil)

const paymentPromiseColumns = `id, tenant_id, renter_id, lease_id, invoice_id,
	promised_amount, promised_date, status, outstanding_at_creation, channel,
	notes, resolved_at, created_at, updated_at, created_by, updated_by`

// scanPaymentPromise scans one row shaped like paymentPromiseColumns.
func scanPaymentPromise(row pgx.Row) (*domain.PaymentPromise, error) {
	var (
		p              domain.PaymentPromise
		id             string
		tenantID       string
		renterID       string
		leaseID        *string
		invoiceID      *string
		status         string
		channel        string
		outstandingRaw []byte
		createdBy      string
		updatedBy      string
	)
	if err := row.Scan(
		&id, &tenantID, &renterID, &leaseID, &invoiceID,
		&p.PromisedAmount, &p.PromisedDate, &status, &outstandingRaw, &channel,
		&p.Notes, &p.ResolvedAt, &p.CreatedAt, &p.UpdatedAt, &createdBy, &updatedBy,
	); err != nil {
		return nil, err
	}

	parsedID, err := sharedDomain.ParseID(id)
	if err != nil {
		return nil, fmt.Errorf("parse promise id: %w", err)
	}
	p.ID = parsedID
	if p.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
		return nil, fmt.Errorf("parse promise tenant_id: %w", err)
	}
	if p.RenterID, err = sharedDomain.ParseID(renterID); err != nil {
		return nil, fmt.Errorf("parse promise renter_id: %w", err)
	}
	if p.CreatedBy, err = sharedDomain.ParseID(createdBy); err != nil {
		return nil, fmt.Errorf("parse promise created_by: %w", err)
	}
	if p.UpdatedBy, err = sharedDomain.ParseID(updatedBy); err != nil {
		return nil, fmt.Errorf("parse promise updated_by: %w", err)
	}
	if leaseID != nil {
		v, err := sharedDomain.ParseID(*leaseID)
		if err != nil {
			return nil, fmt.Errorf("parse promise lease_id: %w", err)
		}
		p.LeaseID = &v
	}
	if invoiceID != nil {
		v, err := sharedDomain.ParseID(*invoiceID)
		if err != nil {
			return nil, fmt.Errorf("parse promise invoice_id: %w", err)
		}
		p.InvoiceID = &v
	}
	if len(outstandingRaw) > 0 {
		var m sharedDomain.Money
		if err := json.Unmarshal(outstandingRaw, &m); err != nil {
			return nil, fmt.Errorf("parse promise outstanding_at_creation: %w", err)
		}
		p.OutstandingAtCreation = &m
	}
	p.Status = domain.PromiseStatus(status)
	p.Channel = domain.PromiseChannel(channel)
	return &p, nil
}

// Create inserts a new promise in its own tenant-scoped tx.
func (r *PaymentPromiseRepository) Create(ctx context.Context, p *domain.PaymentPromise) error {
	return database.RunInTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO financial.payment_promises (
					id, tenant_id, renter_id, lease_id, invoice_id,
					promised_amount, promised_date, status, outstanding_at_creation, channel,
					notes, resolved_at, created_at, updated_at, created_by, updated_by
				) VALUES (
					$1, $2, $3, $4, $5,
					$6, $7, $8, $9, $10,
					$11, $12, $13, $14, $15, $16
				)`,
				p.ID.String(), p.TenantID.String(), p.RenterID.String(), idStrPtr(p.LeaseID), idStrPtr(p.InvoiceID),
				p.PromisedAmount, p.PromisedDate, string(p.Status), moneyPtrValue(p.OutstandingAtCreation), string(p.Channel),
				p.Notes, p.ResolvedAt, p.CreatedAt, p.UpdatedAt, p.CreatedBy.String(), p.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("failed to create payment promise: %w", err)
			}
			return nil
		})
}

// FindByID returns one promise scoped to the tenant, or (nil, nil) when absent.
func (r *PaymentPromiseRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentPromise, error) {
	var out *domain.PaymentPromise
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx, `SELECT `+paymentPromiseColumns+` FROM financial.payment_promises WHERE id = $1`, id.String())
			promise, err := scanPaymentPromise(row)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			out = promise
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to load payment promise %s: %w", id, err)
	}
	return out, nil
}

// ListByRenter returns a renter's promises (optionally filtered to statuses),
// newest first, plus the total matching count.
func (r *PaymentPromiseRepository) ListByRenter(ctx context.Context, tenantID, renterID sharedDomain.ID, statuses []domain.PromiseStatus, limit, offset int) ([]*domain.PaymentPromise, int64, error) {
	var (
		promises []*domain.PaymentPromise
		total    int64
	)
	var statusArg any
	if len(statuses) > 0 {
		ss := make([]string, len(statuses))
		for i, s := range statuses {
			ss[i] = string(s)
		}
		statusArg = ss
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM financial.payment_promises
				 WHERE renter_id = $1 AND ($2::text[] IS NULL OR status = ANY($2::text[]))`,
				renterID.String(), statusArg,
			).Scan(&total); err != nil {
				return fmt.Errorf("count promises: %w", err)
			}

			rows, err := tx.Query(ctx,
				`SELECT `+paymentPromiseColumns+` FROM financial.payment_promises
				 WHERE renter_id = $1 AND ($2::text[] IS NULL OR status = ANY($2::text[]))
				 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
				renterID.String(), statusArg, limit, offset)
			if err != nil {
				return fmt.Errorf("list promises: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				promise, err := scanPaymentPromise(rows)
				if err != nil {
					return err
				}
				promises = append(promises, promise)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list promises for renter %s: %w", renterID, err)
	}
	return promises, total, nil
}

// ListTenantsWithOpenPromises returns the tenants holding pending/partially_kept
// promises — the daily sweep's enumeration. Runs in a system (no-tenant) tx and
// reads through the SECURITY DEFINER function, which bypasses RLS at the call
// boundary (financial.payment_promises is RLS-forced, so a plain cross-tenant
// SELECT would see nothing for the non-BYPASSRLS runtime role in prod).
func (r *PaymentPromiseRepository) ListTenantsWithOpenPromises(ctx context.Context) ([]sharedDomain.ID, error) {
	var ids []sharedDomain.ID
	err := database.RunInSystemTx(ctx, r.pilotPool,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT tenant_id FROM financial.list_tenants_with_open_promises()`)
			if err != nil {
				return fmt.Errorf("list tenants with open promises: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var s string
				if err := rows.Scan(&s); err != nil {
					return err
				}
				id, err := sharedDomain.ParseID(s)
				if err != nil {
					return fmt.Errorf("parse tenant id: %w", err)
				}
				ids = append(ids, id)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// ListNonTerminal returns the tenant's pending/partially_kept promises (the sweep).
func (r *PaymentPromiseRepository) ListNonTerminal(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentPromise, error) {
	var promises []*domain.PaymentPromise
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT `+paymentPromiseColumns+` FROM financial.payment_promises
				 WHERE status IN ('pending', 'partially_kept')
				 ORDER BY promised_date ASC`)
			if err != nil {
				return fmt.Errorf("list non-terminal promises: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				promise, err := scanPaymentPromise(rows)
				if err != nil {
					return err
				}
				promises = append(promises, promise)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list non-terminal promises: %w", err)
	}
	return promises, nil
}

// Update persists a mutated promise's mutable columns.
func (r *PaymentPromiseRepository) Update(ctx context.Context, p *domain.PaymentPromise) error {
	return database.RunInTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			ct, err := tx.Exec(ctx, `
				UPDATE financial.payment_promises SET
					lease_id = $2, invoice_id = $3, promised_amount = $4, promised_date = $5,
					status = $6, outstanding_at_creation = $7, channel = $8, notes = $9,
					resolved_at = $10, updated_at = $11, updated_by = $12
				WHERE id = $1`,
				p.ID.String(), idStrPtr(p.LeaseID), idStrPtr(p.InvoiceID), p.PromisedAmount, p.PromisedDate,
				string(p.Status), moneyPtrValue(p.OutstandingAtCreation), string(p.Channel), p.Notes,
				p.ResolvedAt, p.UpdatedAt, p.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("failed to update payment promise: %w", err)
			}
			if ct.RowsAffected() == 0 {
				return fmt.Errorf("payment promise %s not found", p.ID)
			}
			return nil
		})
}

// moneyPtrValue maps a nullable Money pointer to a pgx arg (nil → SQL NULL).
func moneyPtrValue(m *sharedDomain.Money) any {
	if m == nil {
		return nil
	}
	return *m
}
