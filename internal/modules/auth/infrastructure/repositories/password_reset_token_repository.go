package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	authsqlc "maagi/internal/modules/auth/infrastructure/sqlc"
	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// PasswordResetTokenRepository persists bcrypt-hashed reset tokens via sqlc on
// the superuser pgx pool. Password reset runs on public (pre-auth) routes, so
// queries use database.RunInSuperTx (bypasses RLS) — matching the retired GORM
// SuperDB path.
type PasswordResetTokenRepository struct {
	pool *pgxpool.Pool
}

// NewPasswordResetTokenRepository creates a new password reset token repository.
func NewPasswordResetTokenRepository(pool *pgxpool.Pool) interfaces.PasswordResetTokenRepository {
	return &PasswordResetTokenRepository{pool: pool}
}

// buildPasswordResetToken maps the (identical) generated row projections to domain.
func buildPasswordResetToken(
	id, tenantID, userID pgtype.UUID,
	tokenHash, email string,
	expiresAt, usedAt pgtype.Timestamptz,
	attempts, maxAttempts pgtype.Int4,
	ip string, ua pgtype.Text,
	createdAt, updatedAt pgtype.Timestamptz,
) *authDomain.PasswordResetToken {
	return &authDomain.PasswordResetToken{
		ID:          pgUUIDToID(id),
		TenantID:    pgUUIDToID(tenantID),
		UserID:      pgUUIDToID(userID),
		TokenHash:   tokenHash,
		Email:       email,
		ExpiresAt:   timeFromTz(expiresAt),
		UsedAt:      timePtrFromTz(usedAt),
		Attempts:    pgInt4Val(attempts),
		MaxAttempts: pgInt4Val(maxAttempts),
		IPAddress:   ip,
		UserAgent:   pgTextVal(ua),
		CreatedAt:   timeFromTz(createdAt),
		UpdatedAt:   timeFromTz(updatedAt),
	}
}

// Create persists a new password reset token.
func (r *PasswordResetTokenRepository) Create(ctx context.Context, token *authDomain.PasswordResetToken) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).CreatePasswordResetToken(ctx, authdb.CreatePasswordResetTokenParams{
			ID:          idToPgUUID(token.ID),
			TenantID:    idToPgUUID(token.TenantID),
			UserID:      idToPgUUID(token.UserID),
			TokenHash:   token.TokenHash,
			Email:       token.Email,
			ExpiresAt:   pgTimestamptz(token.ExpiresAt),
			UsedAt:      pgTimestamptzPtr(token.UsedAt),
			Attempts:    pgInt4(token.Attempts),
			MaxAttempts: pgInt4(token.MaxAttempts),
			Column10:    token.IPAddress,
			UserAgent:   pgTextPtrEmpty(token.UserAgent),
			CreatedAt:   pgTimestamptzOrNow(token.CreatedAt),
			UpdatedAt:   pgTimestamptzOrNow(token.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("failed to create password reset token: %w", err)
		}
		return nil
	})
}

// FindByID retrieves a token by its ID.
func (r *PasswordResetTokenRepository) FindByID(ctx context.Context, id domain.ID) (*authDomain.PasswordResetToken, error) {
	var out *authDomain.PasswordResetToken
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasswordResetTokenByID(ctx, idToPgUUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrPasswordResetTokenInvalid
			}
			return fmt.Errorf("failed to find password reset token by ID: %w", err)
		}
		out = buildPasswordResetToken(row.ID, row.TenantID, row.UserID, row.TokenHash, row.Email,
			row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
			row.CreatedAt, row.UpdatedAt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindByTokenHash retrieves a token by its bcrypt hash.
func (r *PasswordResetTokenRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*authDomain.PasswordResetToken, error) {
	var out *authDomain.PasswordResetToken
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasswordResetTokenByHash(ctx, tokenHash)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrPasswordResetTokenInvalid
			}
			return fmt.Errorf("failed to find password reset token by hash: %w", err)
		}
		out = buildPasswordResetToken(row.ID, row.TenantID, row.UserID, row.TokenHash, row.Email,
			row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
			row.CreatedAt, row.UpdatedAt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindActiveByUserID retrieves the most recent active token for a user.
func (r *PasswordResetTokenRepository) FindActiveByUserID(ctx context.Context, userID domain.ID) (*authDomain.PasswordResetToken, error) {
	var out *authDomain.PasswordResetToken
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetActivePasswordResetTokenByUser(ctx, authdb.GetActivePasswordResetTokenByUserParams{
			UserID:    idToPgUUID(userID),
			ExpiresAt: pgTimestamptz(time.Now().UTC()),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil // No active token found is not an error
			}
			return fmt.Errorf("failed to find active password reset token for user: %w", err)
		}
		out = buildPasswordResetToken(row.ID, row.TenantID, row.UserID, row.TokenHash, row.Email,
			row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
			row.CreatedAt, row.UpdatedAt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindRecentUnusedTokens retrieves recent unused tokens for validation.
func (r *PasswordResetTokenRepository) FindRecentUnusedTokens(ctx context.Context, limit int) ([]*authDomain.PasswordResetToken, error) {
	var out []*authDomain.PasswordResetToken
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListRecentUnusedPasswordResetTokens(ctx, authdb.ListRecentUnusedPasswordResetTokensParams{
			ExpiresAt: pgTimestamptz(time.Now().UTC()),
			Limit:     int32(limit),
		})
		if err != nil {
			return fmt.Errorf("failed to find recent unused tokens: %w", err)
		}
		for _, row := range rows {
			out = append(out, buildPasswordResetToken(row.ID, row.TenantID, row.UserID, row.TokenHash, row.Email,
				row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
				row.CreatedAt, row.UpdatedAt))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Update saves changes to an existing token.
func (r *PasswordResetTokenRepository) Update(ctx context.Context, token *authDomain.PasswordResetToken) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).UpdatePasswordResetToken(ctx, authdb.UpdatePasswordResetTokenParams{
			ID:          idToPgUUID(token.ID),
			TenantID:    idToPgUUID(token.TenantID),
			UserID:      idToPgUUID(token.UserID),
			TokenHash:   token.TokenHash,
			Email:       token.Email,
			ExpiresAt:   pgTimestamptz(token.ExpiresAt),
			UsedAt:      pgTimestamptzPtr(token.UsedAt),
			Attempts:    pgInt4(token.Attempts),
			MaxAttempts: pgInt4(token.MaxAttempts),
			Column10:    token.IPAddress,
			UserAgent:   pgTextPtrEmpty(token.UserAgent),
		}); err != nil {
			return fmt.Errorf("failed to update password reset token: %w", err)
		}
		return nil
	})
}

// MarkUsed marks a token as used.
func (r *PasswordResetTokenRepository) MarkUsed(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		affected, err := authsqlc.NewQuerier(tx).MarkPasswordResetTokenUsed(ctx, idToPgUUID(id))
		if err != nil {
			return fmt.Errorf("failed to mark password reset token as used: %w", err)
		}
		if affected == 0 {
			return authDomain.ErrPasswordResetTokenInvalid
		}
		return nil
	})
}

// InvalidateAllForUser marks all active tokens for a user as used.
func (r *PasswordResetTokenRepository) InvalidateAllForUser(ctx context.Context, userID domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).InvalidatePasswordResetTokensForUser(ctx, idToPgUUID(userID)); err != nil {
			return fmt.Errorf("failed to invalidate password reset tokens for user: %w", err)
		}
		return nil
	})
}

// CountByEmailInLastHour returns the number of reset tokens created for an email in the last hour.
func (r *PasswordResetTokenRepository) CountByEmailInLastHour(ctx context.Context, email string) (int64, error) {
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountPasswordResetTokensByEmailSince(ctx, authdb.CountPasswordResetTokensByEmailSinceParams{
			Email:     email,
			CreatedAt: pgTimestamptz(time.Now().UTC().Add(-1 * time.Hour)),
		})
		if err != nil {
			return fmt.Errorf("failed to count password reset tokens for email: %w", err)
		}
		count = c
		return nil
	})
	return count, err
}

// DeleteExpired removes all expired tokens (cleanup job).
func (r *PasswordResetTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	now := time.Now().UTC()
	var affected int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := authsqlc.NewQuerier(tx).DeleteExpiredPasswordResetTokens(ctx, authdb.DeleteExpiredPasswordResetTokensParams{
			ExpiresAt: pgTimestamptz(now),
			CreatedAt: pgTimestamptz(now.Add(-7 * 24 * time.Hour)),
		})
		if err != nil {
			return fmt.Errorf("failed to delete expired password reset tokens: %w", err)
		}
		affected = a
		return nil
	})
	return affected, err
}
