package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_link_repository.go — domain.PaymentLinkRepository and
// domain.RenterPaymentPreferenceRepository on sqlc/pgx over the RLS-fenced
// financial pool. Tenant-scoped calls run in database.RunInTenantTx; the public
// token lookup first resolves the tenant with the SECURITY DEFINER function
// financial.lookup_payment_link_by_hash, then re-reads under RLS.

// PaymentLinkRepository is the sqlc/pgx implementation.
type PaymentLinkRepository struct {
	pool *pgxpool.Pool
}

// NewPaymentLinkRepository binds the repository to the pilot pool.
func NewPaymentLinkRepository(pool *pgxpool.Pool) *PaymentLinkRepository {
	return &PaymentLinkRepository{pool: pool}
}

// Create inserts the link and revokes the lease's other active links, in one tx.
func (r *PaymentLinkRepository) Create(ctx context.Context, l *domain.PaymentLink) error {
	return database.RunInTenantTx(ctx, r.pool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			if err := q.RevokeActivePaymentLinksForLease(ctx, financialdb.RevokeActivePaymentLinksForLeaseParams{
				LeaseID: idToPgUUID(l.LeaseID), UpdatedAt: pgTimestamptzFromTime(l.CreatedAt),
			}); err != nil {
				return fmt.Errorf("revoke previous payment links (pgx): %w", err)
			}
			if err := q.CreatePaymentLink(ctx, financialdb.CreatePaymentLinkParams{
				ID: idToPgUUID(l.ID), TenantID: idToPgUUID(l.TenantID), LeaseID: idToPgUUID(l.LeaseID),
				RenterID: idToPgUUID(l.RenterID), TokenHash: l.TokenHash, Status: string(l.Status),
				ExpiresAt: pgTimestamptzFromTime(l.ExpiresAt), PaymentID: optionalPgUUID(l.PaymentID),
				Channel: l.Channel, UsedAt: pgTimestamptzFromPtr(l.UsedAt), CreatedBy: idToPgUUID(l.CreatedBy),
				CreatedAt: pgTimestamptzFromTime(l.CreatedAt), UpdatedAt: pgTimestamptzFromTime(l.UpdatedAt),
				SentTo: l.SentTo, StatementID: optionalPgUUID(l.StatementID),
			}); err != nil {
				return fmt.Errorf("create payment link (pgx): %w", err)
			}
			return nil
		})
}

// FindByTokenHash resolves a public token: SECURITY DEFINER lookup for the
// tenant, then the link read under that tenant's RLS scope.
func (r *PaymentLinkRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.PaymentLink, error) {
	var tenantID, linkID sharedDomain.ID
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		var t, l pgtype.UUID
		if err := tx.QueryRow(ctx,
			"SELECT tenant_id, link_id FROM financial.lookup_payment_link_by_hash($1)", tokenHash).Scan(&t, &l); err != nil {
			return err
		}
		tenantID, linkID = pgUUIDToID(t), pgUUIDToID(l)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("resolve payment link (pgx): %w", err)
	}

	var link *domain.PaymentLink
	err = database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPaymentLink(ctx, idToPgUUID(linkID))
			if err != nil {
				return err
			}
			link = paymentLinkFromRow(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load payment link (pgx): %w", err)
	}
	return link, nil
}

// Update saves the link's status, payment and used time.
func (r *PaymentLinkRepository) Update(ctx context.Context, l *domain.PaymentLink) error {
	return database.RunInTenantTx(ctx, r.pool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).UpdatePaymentLink(ctx, financialdb.UpdatePaymentLinkParams{
				ID: idToPgUUID(l.ID), Status: string(l.Status), PaymentID: optionalPgUUID(l.PaymentID),
				UsedAt: pgTimestamptzFromPtr(l.UsedAt), UpdatedAt: pgTimestamptzFromTime(l.UpdatedAt),
				SentTo: l.SentTo,
			})
		})
}

// MarkOpened records the first open (later opens keep the first time).
func (r *PaymentLinkRepository) MarkOpened(ctx context.Context, l *domain.PaymentLink, at time.Time) error {
	return database.RunInTenantTx(ctx, r.pool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).MarkPaymentLinkOpened(ctx, financialdb.MarkPaymentLinkOpenedParams{
				ID: idToPgUUID(l.ID), OpenedAt: pgTimestamptzFromTime(at),
			})
		})
}

// ListForLease returns the lease's links, newest first.
func (r *PaymentLinkRepository) ListForLease(ctx context.Context, tenantID, leaseID sharedDomain.ID, limit int) ([]*domain.PaymentLink, error) {
	var out []*domain.PaymentLink
	err := database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentLinksForLease(ctx, financialdb.ListPaymentLinksForLeaseParams{
				LeaseID: idToPgUUID(leaseID), Limit: int32(limit),
			})
			if err != nil {
				return err
			}
			out = make([]*domain.PaymentLink, 0, len(rows))
			for _, row := range rows {
				out = append(out, paymentLinkFromRow(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("list payment links (pgx): %w", err)
	}
	return out, nil
}

// Get loads one link by id under the tenant's RLS scope.
func (r *PaymentLinkRepository) Get(ctx context.Context, tenantID, linkID sharedDomain.ID) (*domain.PaymentLink, error) {
	var out *domain.PaymentLink
	err := database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPaymentLink(ctx, idToPgUUID(linkID))
			if err != nil {
				return err
			}
			out = paymentLinkFromRow(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get payment link (pgx): %w", err)
	}
	return out, nil
}

// FindByPayment returns the link a payment was made through, or
// ErrPaymentLinkNotFound.
func (r *PaymentLinkRepository) FindByPayment(ctx context.Context, tenantID, paymentID sharedDomain.ID) (*domain.PaymentLink, error) {
	var link *domain.PaymentLink
	err := database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPaymentLinkByPayment(ctx, idToPgUUID(paymentID))
			if err != nil {
				return err
			}
			link = paymentLinkFromRow(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find payment link by payment (pgx): %w", err)
	}
	return link, nil
}

// ExistsForStatement reports whether a link was already sent with the notice.
func (r *PaymentLinkRepository) ExistsForStatement(ctx context.Context, tenantID, statementID sharedDomain.ID) (bool, error) {
	var exists bool
	err := database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			e, err := financialsqlc.NewQuerier(tx).PaymentLinkExistsForStatement(ctx, idToPgUUID(statementID))
			exists = e
			return err
		})
	if err != nil {
		return false, fmt.Errorf("check payment link for statement (pgx): %w", err)
	}
	return exists, nil
}

func paymentLinkFromRow(row financialdb.FinancialPaymentLink) *domain.PaymentLink {
	l := &domain.PaymentLink{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), LeaseID: pgUUIDToID(row.LeaseID),
		RenterID: pgUUIDToID(row.RenterID), TokenHash: row.TokenHash, Status: domain.PaymentLinkStatus(row.Status),
		PaymentID: pgUUIDToIDPtr(row.PaymentID), Channel: row.Channel, UsedAt: pgTimestamptzPtr(row.UsedAt),
		SentTo: row.SentTo, OpenedAt: pgTimestamptzPtr(row.OpenedAt), StatementID: pgUUIDToIDPtr(row.StatementID),
		CreatedBy: pgUUIDToID(row.CreatedBy),
	}
	if t := pgTimestamptzPtr(row.ExpiresAt); t != nil {
		l.ExpiresAt = *t
	}
	if t := pgTimestamptzPtr(row.CreatedAt); t != nil {
		l.CreatedAt = *t
	}
	if t := pgTimestamptzPtr(row.UpdatedAt); t != nil {
		l.UpdatedAt = *t
	}
	return l
}

// ─── renter payment preferences ───────────────────────────────────────────────

// RenterPaymentPreferenceRepository is the sqlc/pgx implementation.
type RenterPaymentPreferenceRepository struct {
	pool *pgxpool.Pool
}

// NewRenterPaymentPreferenceRepository binds the repository to the pilot pool.
func NewRenterPaymentPreferenceRepository(pool *pgxpool.Pool) *RenterPaymentPreferenceRepository {
	return &RenterPaymentPreferenceRepository{pool: pool}
}

// Get returns the renter's preference, or nil when none was recorded.
func (r *RenterPaymentPreferenceRepository) Get(ctx context.Context, tenantID, renterID sharedDomain.ID) (*domain.RenterPaymentPreference, error) {
	var out *domain.RenterPaymentPreference
	err := database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRenterPaymentPreference(ctx, idToPgUUID(renterID))
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			out = &domain.RenterPaymentPreference{
				TenantID: pgUUIDToID(row.TenantID), RenterID: pgUUIDToID(row.RenterID),
				Provider: row.Provider, Phone: row.Phone, PISPIAlias: row.PispiAlias,
			}
			if t := pgTimestamptzPtr(row.UpdatedAt); t != nil {
				out.UpdatedAt = *t
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("get renter payment preference (pgx): %w", err)
	}
	return out, nil
}

// Upsert records the latest provider; an empty phone or alias keeps the stored one.
func (r *RenterPaymentPreferenceRepository) Upsert(ctx context.Context, p *domain.RenterPaymentPreference) error {
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = time.Now().UTC()
	}
	return database.RunInTenantTx(ctx, r.pool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).UpsertRenterPaymentPreference(ctx, financialdb.UpsertRenterPaymentPreferenceParams{
				TenantID: idToPgUUID(p.TenantID), RenterID: idToPgUUID(p.RenterID), Provider: p.Provider,
				Phone: p.Phone, PispiAlias: p.PISPIAlias, UpdatedAt: pgTimestamptzFromTime(p.UpdatedAt),
			})
		})
}
