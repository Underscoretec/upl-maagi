package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	authsqlc "maagi/internal/modules/auth/infrastructure/sqlc"
	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// SessionRepository persists user sessions (refresh tokens) via sqlc on the
// superuser pgx pool. The /auth/refresh endpoint is public (no tenant context),
// so these queries run under database.RunInSuperTx which bypasses RLS — matching
// the retired GORM SuperDB path.
type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) interfaces.SessionRepository {
	return &SessionRepository{pool: pool}
}

func sessionToDomain(m authdb.IdentitySession) *authDomain.Session {
	return &authDomain.Session{
		Entity: domain.Entity{
			ID:        pgUUIDToID(m.ID),
			CreatedAt: timeFromTz(m.CreatedAt),
			UpdatedAt: timeFromTz(m.UpdatedAt),
			CreatedBy: pgUUIDToID(m.CreatedBy),
			UpdatedBy: pgUUIDToID(m.UpdatedBy),
			TenantID:  pgUUIDToID(m.TenantID),
		},
		UserID:       pgUUIDToID(m.UserID),
		SessionID:    m.SessionID,
		RefreshToken: m.RefreshToken,
		ExpiresAt:    timeFromTz(m.ExpiresAt),
		IsActive:     pgBoolVal(m.IsActive),
		UserAgent:    pgTextVal(m.UserAgent),
		IPAddress:    pgTextVal(m.IpAddress),
		LastUsedAt:   timeFromTz(m.LastUsedAt),
	}
}

func (r *SessionRepository) FindByID(ctx context.Context, id domain.ID) (*authDomain.Session, error) {
	var out *authDomain.Session
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetSessionByID(ctx, idToPgUUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("session not found")
			}
			return fmt.Errorf("failed to find session: %w", err)
		}
		out = sessionToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SessionRepository) FindByToken(ctx context.Context, token string) (*authDomain.Session, error) {
	var out *authDomain.Session
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetSessionByRefreshToken(ctx, token)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("session not found")
			}
			return fmt.Errorf("failed to find session by token: %w", err)
		}
		out = sessionToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SessionRepository) FindByUserID(ctx context.Context, userID domain.ID) ([]*authDomain.Session, error) {
	var out []*authDomain.Session
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListSessionsByUser(ctx, idToPgUUID(userID))
		if err != nil {
			return fmt.Errorf("failed to find sessions by user: %w", err)
		}
		for _, row := range rows {
			out = append(out, sessionToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SessionRepository) Create(ctx context.Context, session *authDomain.Session) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).CreateSession(ctx, authdb.CreateSessionParams{
			ID:           idToPgUUID(session.ID),
			TenantID:     idToPgUUID(session.TenantID),
			UserID:       idToPgUUID(session.UserID),
			SessionID:    session.SessionID,
			RefreshToken: session.RefreshToken,
			ExpiresAt:    pgTimestamptz(session.ExpiresAt),
			IsActive:     pgBool(session.IsActive),
			UserAgent:    pgTextPtrEmpty(session.UserAgent),
			IpAddress:    pgTextPtrEmpty(session.IPAddress),
			LastUsedAt:   pgTimestamptzOrNow(session.LastUsedAt),
			CreatedAt:    pgTimestamptzOrNow(session.CreatedAt),
			UpdatedAt:    pgTimestamptzOrNow(session.UpdatedAt),
			CreatedBy:    idToPgUUID(session.CreatedBy),
			UpdatedBy:    idToPgUUID(session.UpdatedBy),
		}); err != nil {
			return fmt.Errorf("failed to create session: %w", err)
		}
		return nil
	})
}

func (r *SessionRepository) Update(ctx context.Context, session *authDomain.Session) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).UpdateSession(ctx, authdb.UpdateSessionParams{
			ID:           idToPgUUID(session.ID),
			TenantID:     idToPgUUID(session.TenantID),
			UserID:       idToPgUUID(session.UserID),
			SessionID:    session.SessionID,
			RefreshToken: session.RefreshToken,
			ExpiresAt:    pgTimestamptz(session.ExpiresAt),
			IsActive:     pgBool(session.IsActive),
			UserAgent:    pgTextPtrEmpty(session.UserAgent),
			IpAddress:    pgTextPtrEmpty(session.IPAddress),
			LastUsedAt:   pgTimestamptzOrNow(session.LastUsedAt),
			UpdatedBy:    idToPgUUID(session.UpdatedBy),
		}); err != nil {
			return fmt.Errorf("failed to update session: %w", err)
		}
		return nil
	})
}

func (r *SessionRepository) Delete(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		affected, err := authsqlc.NewQuerier(tx).DeleteSession(ctx, idToPgUUID(id))
		if err != nil {
			return fmt.Errorf("failed to delete session: %w", err)
		}
		if affected == 0 {
			return fmt.Errorf("session not found")
		}
		return nil
	})
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, userID domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).DeleteSessionsByUser(ctx, idToPgUUID(userID)); err != nil {
			return fmt.Errorf("failed to delete sessions by user: %w", err)
		}
		return nil
	})
}

// DeleteByTenantID ends every session of a tenant (used when the tenant is suspended or
// deactivated) and returns how many were removed.
func (r *SessionRepository) DeleteByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	var removed int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := authsqlc.NewQuerier(tx).DeleteSessionsByTenant(ctx, idToPgUUID(tenantID))
		if err != nil {
			return fmt.Errorf("failed to delete sessions by tenant: %w", err)
		}
		removed = n
		return nil
	})
	return removed, err
}

func (r *SessionRepository) DeleteExpired(ctx context.Context) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).DeleteExpiredSessions(ctx, pgTimestamptz(time.Now())); err != nil {
			return fmt.Errorf("failed to delete expired sessions: %w", err)
		}
		return nil
	})
}

func (r *SessionRepository) FindActiveSessions(ctx context.Context, userID domain.ID) ([]*authDomain.Session, error) {
	var out []*authDomain.Session
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListActiveSessionsByUser(ctx, authdb.ListActiveSessionsByUserParams{
			UserID:    idToPgUUID(userID),
			ExpiresAt: pgTimestamptz(time.Now()),
		})
		if err != nil {
			return fmt.Errorf("failed to find active sessions: %w", err)
		}
		for _, row := range rows {
			out = append(out, sessionToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SessionRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountSessions(ctx)
		if err != nil {
			return fmt.Errorf("failed to count sessions: %w", err)
		}
		count = c
		return nil
	})
	return count, err
}

func (r *SessionRepository) CountByUserID(ctx context.Context, userID domain.ID) (int64, error) {
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountSessionsByUser(ctx, idToPgUUID(userID))
		if err != nil {
			return fmt.Errorf("failed to count sessions by user: %w", err)
		}
		count = c
		return nil
	})
	return count, err
}
