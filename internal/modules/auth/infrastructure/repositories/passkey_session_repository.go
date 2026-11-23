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

// PasskeySessionRepository persists in-flight WebAuthn challenge sessions via
// sqlc on the superuser pgx pool. Runs on public (pre-auth) routes, so queries
// use database.RunInSuperTx (bypasses RLS) — matching the retired GORM SuperDB
// path.
type PasskeySessionRepository struct {
	pool *pgxpool.Pool
}

// NewPasskeySessionRepository creates a new passkey session repository.
func NewPasskeySessionRepository(pool *pgxpool.Pool) interfaces.PasskeySessionRepository {
	return &PasskeySessionRepository{pool: pool}
}

func passkeySessionToDomain(m authdb.IdentityPasskeySession) *authDomain.PasskeySession {
	var sd domain.JSONMap
	_ = unmarshalJSON(m.SessionData, &sd)
	return &authDomain.PasskeySession{
		ID:              pgUUIDToID(m.ID),
		UserID:          pgUUIDToIDPtr(m.UserID),
		Email:           pgTextVal(m.Email),
		TenantID:        pgUUIDToIDPtr(m.TenantID),
		Challenge:       m.Challenge,
		SessionData:     sd,
		Operation:       authDomain.PasskeyOperation(m.Operation),
		InvitationToken: pgTextVal(m.InvitationToken),
		FirstName:       pgTextVal(m.FirstName),
		LastName:        pgTextVal(m.LastName),
		ExpiresAt:       timeFromTz(m.ExpiresAt),
		CreatedAt:       timeFromTz(m.CreatedAt),
	}
}

func (r *PasskeySessionRepository) FindByID(ctx context.Context, id domain.ID) (*authDomain.PasskeySession, error) {
	var out *authDomain.PasskeySession
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasskeySessionByID(ctx, idToPgUUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrSessionNotFound
			}
			return fmt.Errorf("failed to find passkey session: %w", err)
		}
		out = passkeySessionToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeySessionRepository) FindByChallenge(ctx context.Context, challenge string) (*authDomain.PasskeySession, error) {
	var out *authDomain.PasskeySession
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasskeySessionByChallenge(ctx, challenge)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrSessionNotFound
			}
			return fmt.Errorf("failed to find passkey session by challenge: %w", err)
		}
		out = passkeySessionToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeySessionRepository) FindByInvitationToken(ctx context.Context, token string) (*authDomain.PasskeySession, error) {
	var out *authDomain.PasskeySession
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasskeySessionByInvitationToken(ctx, authdb.GetPasskeySessionByInvitationTokenParams{
			InvitationToken: pgText(token),
			Operation:       string(authDomain.PasskeyOperationRegistration),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrSessionNotFound
			}
			return fmt.Errorf("failed to find passkey session by invitation token: %w", err)
		}
		out = passkeySessionToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeySessionRepository) FindByEmail(ctx context.Context, email string) ([]*authDomain.PasskeySession, error) {
	var out []*authDomain.PasskeySession
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListPasskeySessionsByEmail(ctx, pgText(email))
		if err != nil {
			return fmt.Errorf("failed to find passkey sessions by email: %w", err)
		}
		for _, row := range rows {
			out = append(out, passkeySessionToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeySessionRepository) Create(ctx context.Context, session *authDomain.PasskeySession) error {
	sessionData, err := marshalJSON(session.SessionData)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).CreatePasskeySession(ctx, authdb.CreatePasskeySessionParams{
			ID:              idToPgUUID(session.ID),
			UserID:          idPtrToPgUUID(session.UserID),
			Email:           pgTextPtrEmpty(session.Email),
			TenantID:        idPtrToPgUUID(session.TenantID),
			Challenge:       session.Challenge,
			SessionData:     sessionData,
			Operation:       string(session.Operation),
			InvitationToken: pgTextPtrEmpty(session.InvitationToken),
			FirstName:       pgTextPtrEmpty(session.FirstName),
			LastName:        pgTextPtrEmpty(session.LastName),
			ExpiresAt:       pgTimestamptz(session.ExpiresAt),
			CreatedAt:       pgTimestamptzOrNow(session.CreatedAt),
		}); err != nil {
			return fmt.Errorf("failed to create passkey session: %w", err)
		}
		return nil
	})
}

func (r *PasskeySessionRepository) Delete(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		affected, err := authsqlc.NewQuerier(tx).DeletePasskeySession(ctx, idToPgUUID(id))
		if err != nil {
			return fmt.Errorf("failed to delete passkey session: %w", err)
		}
		if affected == 0 {
			return authDomain.ErrSessionNotFound
		}
		return nil
	})
}

func (r *PasskeySessionRepository) DeleteByChallenge(ctx context.Context, challenge string) error {
	// Idempotent: no error when no rows match (matches the retired GORM behavior).
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).DeletePasskeySessionByChallenge(ctx, challenge); err != nil {
			return fmt.Errorf("failed to delete passkey session by challenge: %w", err)
		}
		return nil
	})
}

func (r *PasskeySessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	var affected int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := authsqlc.NewQuerier(tx).DeleteExpiredPasskeySessions(ctx, pgTimestamptz(time.Now().UTC()))
		if err != nil {
			return fmt.Errorf("failed to delete expired passkey sessions: %w", err)
		}
		affected = a
		return nil
	})
	return affected, err
}

func (r *PasskeySessionRepository) DeleteByInvitationToken(ctx context.Context, token string) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).DeletePasskeySessionsByInvitationToken(ctx, pgText(token)); err != nil {
			return fmt.Errorf("failed to delete passkey sessions by invitation token: %w", err)
		}
		return nil
	})
}
