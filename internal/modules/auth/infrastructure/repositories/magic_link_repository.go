package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	authDomain "maagi/internal/modules/auth/domain"
	authsqlc "maagi/internal/modules/auth/infrastructure/sqlc"
	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// PostgresMagicLinkRepository persists magic links via sqlc on the superuser pgx
// pool. Magic-link issuance/consumption runs on public (pre-auth) routes with no
// tenant context, so queries run under database.RunInSuperTx (bypasses RLS) —
// matching the retired GORM SuperDB path.
type PostgresMagicLinkRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresMagicLinkRepository creates a new PostgreSQL magic link repository.
func NewPostgresMagicLinkRepository(pool *pgxpool.Pool) *PostgresMagicLinkRepository {
	return &PostgresMagicLinkRepository{pool: pool}
}

func magicLinkToDomain(m authdb.IdentityMagicLink) *authDomain.MagicLink {
	return &authDomain.MagicLink{
		ID:        pgUUIDToID(m.ID),
		TenantID:  pgUUIDToIDPtr(m.TenantID),
		Email:     m.Email,
		Token:     m.Token,
		ExpiresAt: timeFromTimestamp(m.ExpiresAt),
		UsedAt:    timePtrFromTimestamp(m.UsedAt),
		UserAgent: pgTextVal(m.UserAgent),
		IPAddress: pgTextVal(m.IpAddress),
		CreatedAt: timeFromTimestamp(m.CreatedAt),
		UpdatedAt: timeFromTimestamp(m.UpdatedAt),
		CreatedBy: pgUUIDToID(m.CreatedBy),
		UpdatedBy: pgUUIDToID(m.UpdatedBy),
	}
}

// Save creates or updates a magic link (GORM Save upsert-by-PK semantics).
func (r *PostgresMagicLinkRepository) Save(ctx context.Context, link *authDomain.MagicLink) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).UpsertMagicLink(ctx, authdb.UpsertMagicLinkParams{
			ID:        idToPgUUID(link.ID),
			TenantID:  idPtrToPgUUID(link.TenantID),
			Email:     link.Email,
			Token:     link.Token,
			ExpiresAt: pgTimestamp(link.ExpiresAt),
			UsedAt:    pgTimestampPtr(link.UsedAt),
			UserAgent: pgTextPtrEmpty(link.UserAgent),
			IpAddress: pgTextPtrEmpty(link.IPAddress),
			CreatedAt: pgTimestampOrNow(link.CreatedAt),
			CreatedBy: idToPgUUID(link.CreatedBy),
			UpdatedBy: idToPgUUID(link.UpdatedBy),
		})
	})
}

// FindByToken finds a magic link by its token (unused and non-expired only).
func (r *PostgresMagicLinkRepository) FindByToken(ctx context.Context, token string) (*authDomain.MagicLink, error) {
	var out *authDomain.MagicLink
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetMagicLinkByToken(ctx, authdb.GetMagicLinkByTokenParams{
			Token:     token,
			ExpiresAt: pgTimestamp(time.Now().UTC()),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("magic_link", "magic link not found or expired")
			}
			return err
		}
		out = magicLinkToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindByEmailAndTenant finds all magic links for an email in a specific tenant.
func (r *PostgresMagicLinkRepository) FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*authDomain.MagicLink, error) {
	var out []*authDomain.MagicLink
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListMagicLinksByEmailAndTenant(ctx, authdb.ListMagicLinksByEmailAndTenantParams{
			Email:     email,
			TenantID:  idToPgUUID(tenantID),
			CreatedAt: pgTimestamp(time.Now().UTC().Add(-1 * time.Hour)),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, magicLinkToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindByEmail finds all magic links for an email across all tenants.
func (r *PostgresMagicLinkRepository) FindByEmail(ctx context.Context, email domain.Email) ([]*authDomain.MagicLink, error) {
	var out []*authDomain.MagicLink
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListMagicLinksByEmail(ctx, authdb.ListMagicLinksByEmailParams{
			Email:     email,
			CreatedAt: pgTimestamp(time.Now().UTC().Add(-1 * time.Hour)),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, magicLinkToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteExpired removes all expired magic links.
func (r *PostgresMagicLinkRepository) DeleteExpired(ctx context.Context) error {
	now := time.Now().UTC()
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).DeleteExpiredMagicLinks(ctx, authdb.DeleteExpiredMagicLinksParams{
			ExpiresAt: pgTimestamp(now),
			CreatedAt: pgTimestamp(now.Add(-24 * time.Hour)),
		})
	})
}

// Delete removes a magic link by ID.
func (r *PostgresMagicLinkRepository) Delete(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).DeleteMagicLink(ctx, idToPgUUID(id))
	})
}

// FindByID finds a magic link by ID and tenant (empty tenant ⇒ NULL tenant_id).
func (r *PostgresMagicLinkRepository) FindByID(ctx context.Context, id domain.ID, tenantID domain.ID) (*authDomain.MagicLink, error) {
	scopedTenant := pgtype.UUID{}
	if !tenantID.IsEmpty() {
		scopedTenant = idToPgUUID(tenantID)
	}
	var out *authDomain.MagicLink
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetMagicLinkByIDScoped(ctx, authdb.GetMagicLinkByIDScopedParams{
			ID:       idToPgUUID(id),
			TenantID: scopedTenant,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("magic_link", "magic link not found")
			}
			return err
		}
		out = magicLinkToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CountUnusedByEmail counts unused, non-expired magic links for an email in a tenant.
func (r *PostgresMagicLinkRepository) CountUnusedByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (int64, error) {
	now := time.Now().UTC()
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountUnusedMagicLinksByEmail(ctx, authdb.CountUnusedMagicLinksByEmailParams{
			Email:     email,
			TenantID:  idToPgUUID(tenantID),
			ExpiresAt: pgTimestamp(now),
			CreatedAt: pgTimestamp(now.Add(-1 * time.Hour)),
		})
		if err != nil {
			return err
		}
		count = c
		return nil
	})
	return count, err
}
