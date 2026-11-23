package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ReceiptRepository implements domain.ReceiptRepository (and the issuer's
// ReceiptPgxWriter) on plain pgx over the RLS-fenced pilot pool — hand-rolled
// SQL rather than generated sqlc, mirroring internal/shared/numbering's
// PgxRepository (a small, single-table repo has no need for sqlc's query
// generation). Reads run standalone (database.RunInTenantTx); the write path
// (FindByPaymentIDCtx + Create) is ctx-only and enlists in the caller's
// unit-of-work via database.InTenantTx, exactly like RenterStatementRepository.
type ReceiptRepository struct {
	pilotPool *pgxpool.Pool
}

// NewReceiptRepository creates a new pgx-backed ReceiptRepository.
func NewReceiptRepository(pilotPool *pgxpool.Pool) *ReceiptRepository {
	return &ReceiptRepository{pilotPool: pilotPool}
}

// Compile-time proof this repo satisfies both the domain interface and the
// issuer's write-path port.
var (
	_ domain.ReceiptRepository = (*ReceiptRepository)(nil)
)

const receiptColumns = `id, tenant_id, receipt_number, payment_id, client_id, lease_id,
	invoice_id, property_id, amount, payment_method, provider, issued_at,
	document_id, created_at, updated_at, created_by, updated_by`

// scanReceipt scans one row shaped like receiptColumns into a domain.Receipt.
func scanReceipt(row pgx.Row) (*domain.Receipt, error) {
	var (
		r          domain.Receipt
		id         string
		tenantID   string
		paymentID  string
		clientID   *string
		leaseID    *string
		invoiceID  *string
		propertyID *string
		documentID *string
		createdBy  string
		updatedBy  string
	)
	if err := row.Scan(
		&id, &tenantID, &r.ReceiptNumber, &paymentID, &clientID, &leaseID,
		&invoiceID, &propertyID, &r.Amount, &r.PaymentMethod, &r.Provider, &r.IssuedAt,
		&documentID, &r.CreatedAt, &r.UpdatedAt, &createdBy, &updatedBy,
	); err != nil {
		return nil, err
	}

	parsedID, err := sharedDomain.ParseID(id)
	if err != nil {
		return nil, fmt.Errorf("parse receipt id: %w", err)
	}
	r.ID = parsedID
	if r.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
		return nil, fmt.Errorf("parse receipt tenant_id: %w", err)
	}
	if r.PaymentID, err = sharedDomain.ParseID(paymentID); err != nil {
		return nil, fmt.Errorf("parse receipt payment_id: %w", err)
	}
	if r.CreatedBy, err = sharedDomain.ParseID(createdBy); err != nil {
		return nil, fmt.Errorf("parse receipt created_by: %w", err)
	}
	if r.UpdatedBy, err = sharedDomain.ParseID(updatedBy); err != nil {
		return nil, fmt.Errorf("parse receipt updated_by: %w", err)
	}
	if clientID != nil {
		v, err := sharedDomain.ParseID(*clientID)
		if err != nil {
			return nil, fmt.Errorf("parse receipt client_id: %w", err)
		}
		r.ClientID = &v
	}
	if leaseID != nil {
		v, err := sharedDomain.ParseID(*leaseID)
		if err != nil {
			return nil, fmt.Errorf("parse receipt lease_id: %w", err)
		}
		r.LeaseID = &v
	}
	if invoiceID != nil {
		v, err := sharedDomain.ParseID(*invoiceID)
		if err != nil {
			return nil, fmt.Errorf("parse receipt invoice_id: %w", err)
		}
		r.InvoiceID = &v
	}
	if propertyID != nil {
		v, err := sharedDomain.ParseID(*propertyID)
		if err != nil {
			return nil, fmt.Errorf("parse receipt property_id: %w", err)
		}
		r.PropertyID = &v
	}
	if documentID != nil {
		v, err := sharedDomain.ParseID(*documentID)
		if err != nil {
			return nil, fmt.Errorf("parse receipt document_id: %w", err)
		}
		r.DocumentID = &v
	}
	return &r, nil
}

// FindByID returns a single issued receipt scoped to the tenant, or a nil
// receipt with no error when not found.
func (r *ReceiptRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Receipt, error) {
	var out *domain.Receipt
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx, `SELECT `+receiptColumns+` FROM financial.receipts WHERE id = $1`, id.String())
			receipt, err := scanReceipt(row)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			out = receipt
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to load receipt %s: %w", id, err)
	}
	return out, nil
}

// FindByPaymentID returns the receipt issued for a payment, or (nil, nil) when
// none exists. Standalone read — opens its own tenant-scoped tx.
func (r *ReceiptRepository) FindByPaymentID(ctx context.Context, paymentID, tenantID sharedDomain.ID) (*domain.Receipt, error) {
	var out *domain.Receipt
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			receipt, err := r.findByPaymentIDOnTx(ctx, tx, paymentID)
			if err != nil {
				return err
			}
			out = receipt
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to load receipt for payment %s: %w", paymentID, err)
	}
	return out, nil
}

// findByPaymentIDOnTx is the shared probe body for both the standalone read
// (FindByPaymentID) and the ctx-only write-path probe (FindByPaymentIDCtx).
func (r *ReceiptRepository) findByPaymentIDOnTx(ctx context.Context, tx pgx.Tx, paymentID sharedDomain.ID) (*domain.Receipt, error) {
	row := tx.QueryRow(ctx, `SELECT `+receiptColumns+` FROM financial.receipts WHERE payment_id = $1`, paymentID.String())
	receipt, err := scanReceipt(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

// FindByPaymentIDCtx is the ctx-only idempotency probe of the write path
// (satisfies services.ReceiptPgxWriter). It enlists in the caller's
// unit-of-work when ctx already carries a transaction (inside a
// TxManager.WithinTenantTx), otherwise opens its own tenant-scoped tx — so the
// issuer's probe + number reservation + persist all commit (or roll back) on
// ONE transaction.
func (r *ReceiptRepository) FindByPaymentIDCtx(ctx context.Context, paymentID sharedDomain.ID) (*domain.Receipt, error) {
	var out *domain.Receipt
	err := database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			receipt, err := r.findByPaymentIDOnTx(ctx, tx, paymentID)
			if err != nil {
				return err
			}
			out = receipt
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListForClient lists a renter's own issued receipts, newest first.
func (r *ReceiptRepository) ListForClient(ctx context.Context, tenantID, clientID sharedDomain.ID, limit, offset int) ([]*domain.Receipt, int64, error) {
	var (
		receipts []*domain.Receipt
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM financial.receipts WHERE client_id = $1`, clientID.String(),
			).Scan(&total); err != nil {
				return fmt.Errorf("count: %w", err)
			}

			rows, err := tx.Query(ctx,
				`SELECT `+receiptColumns+` FROM financial.receipts WHERE client_id = $1
				 ORDER BY issued_at DESC LIMIT $2 OFFSET $3`,
				clientID.String(), limit, offset)
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				receipt, err := scanReceipt(rows)
				if err != nil {
					return err
				}
				receipts = append(receipts, receipt)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list receipts for client %s: %w", clientID, err)
	}
	return receipts, total, nil
}

// SetDocumentID records the id of a lazily-rendered receipt PDF. Ctx-only —
// enlists in the caller's unit-of-work when present, else opens its own
// tenant-scoped tx (this is a standalone cache write from an HTTP handler, not
// part of the issuance transaction).
func (r *ReceiptRepository) SetDocumentID(ctx context.Context, receiptID, tenantID, documentID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`UPDATE financial.receipts SET document_id = $1, updated_at = NOW() WHERE id = $2`,
				documentID.String(), receiptID.String())
			if err != nil {
				return fmt.Errorf("failed to set receipt document_id: %w", err)
			}
			return nil
		})
}

// --- sqlc-pilot-style WRITE path (mirrors RenterStatementRepository.Create) ---

// Create is the ctx-only receipt insert of the write path (satisfies
// services.ReceiptPgxWriter). Enlists in the caller's WithinTenantTx
// transaction when present, else opens its own — so the number reservation +
// persist stay atomic on one tx.
func (r *ReceiptRepository) Create(ctx context.Context, receipt *domain.Receipt) error {
	return database.InTenantTx(ctx, r.pilotPool, receipt.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.createOnTx(ctx, tx, receipt)
		})
}

func (r *ReceiptRepository) createOnTx(ctx context.Context, tx pgx.Tx, receipt *domain.Receipt) error {
	clientID := idStrPtr(receipt.ClientID)
	leaseID := idStrPtr(receipt.LeaseID)
	invoiceID := idStrPtr(receipt.InvoiceID)
	propertyID := idStrPtr(receipt.PropertyID)
	documentID := idStrPtr(receipt.DocumentID)

	_, err := tx.Exec(ctx, `
		INSERT INTO financial.receipts (
			id, tenant_id, receipt_number, payment_id, client_id, lease_id,
			invoice_id, property_id, amount, payment_method, provider, issued_at,
			document_id, created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17
		)`,
		receipt.ID.String(), receipt.TenantID.String(), receipt.ReceiptNumber, receipt.PaymentID.String(), clientID, leaseID,
		invoiceID, propertyID, receipt.Amount, receipt.PaymentMethod, receipt.Provider, receipt.IssuedAt,
		documentID, receipt.CreatedAt, receipt.UpdatedAt, receipt.CreatedBy.String(), receipt.UpdatedBy.String(),
	)
	if err != nil {
		return fmt.Errorf("failed to create receipt: %w", err)
	}
	return nil
}

// idStrPtr maps a nullable domain ID pointer to a nullable string for a pgx arg.
func idStrPtr(id *sharedDomain.ID) *string {
	if id == nil || id.IsEmpty() {
		return nil
	}
	s := id.String()
	return &s
}
