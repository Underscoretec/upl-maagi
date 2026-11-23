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
)

// OTPRepository implements OTP persistence via sqlc on the superuser pgx pool.
// OTP verification happens on public (pre-auth) routes, so it runs under
// database.RunInSuperTx (bypasses RLS) — matching the retired GORM SuperDB path.
type OTPRepository struct {
	pool *pgxpool.Pool
}

// NewOTPRepository creates a new OTP repository.
func NewOTPRepository(pool *pgxpool.Pool) interfaces.OTPRepository {
	return &OTPRepository{pool: pool}
}

// buildOTP maps the (identical) generated OTP row projections to the domain type.
func buildOTP(
	id, tenantID pgtype.UUID,
	phone, code, sessionID, purpose string,
	expiresAt, usedAt pgtype.Timestamptz,
	attempts, maxAttempts pgtype.Int4,
	ip string, ua pgtype.Text,
	createdAt, updatedAt pgtype.Timestamptz,
) *authDomain.OTP {
	return &authDomain.OTP{
		ID:          pgUUIDToID(id),
		TenantID:    pgUUIDToIDPtr(tenantID),
		PhoneNumber: phone,
		Code:        code,
		SessionID:   sessionID,
		Purpose:     authDomain.OTPPurpose(purpose),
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

// Create persists a new OTP code.
func (r *OTPRepository) Create(ctx context.Context, otp *authDomain.OTP) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).CreateOtp(ctx, authdb.CreateOtpParams{
			ID:          idToPgUUID(otp.ID),
			TenantID:    idPtrToPgUUID(otp.TenantID),
			PhoneNumber: otp.PhoneNumber,
			Code:        otp.Code,
			SessionID:   otp.SessionID,
			Purpose:     string(otp.Purpose),
			ExpiresAt:   pgTimestamptz(otp.ExpiresAt),
			UsedAt:      pgTimestamptzPtr(otp.UsedAt),
			Attempts:    pgInt4(otp.Attempts),
			MaxAttempts: pgInt4(otp.MaxAttempts),
			Column11:    otp.IPAddress,
			UserAgent:   pgTextPtrEmpty(otp.UserAgent),
			CreatedAt:   pgTimestamptzOrNow(otp.CreatedAt),
			UpdatedAt:   pgTimestamptzOrNow(otp.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("failed to create OTP: %w", err)
		}
		return nil
	})
}

// FindBySessionID retrieves an OTP by its session ID.
func (r *OTPRepository) FindBySessionID(ctx context.Context, sessionID string) (*authDomain.OTP, error) {
	var out *authDomain.OTP
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetOtpBySessionID(ctx, sessionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrOTPInvalidCode
			}
			return fmt.Errorf("failed to find OTP by session ID: %w", err)
		}
		out = buildOTP(row.ID, row.TenantID, row.PhoneNumber, row.Code, row.SessionID, row.Purpose,
			row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
			row.CreatedAt, row.UpdatedAt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindByPhoneAndCode retrieves an OTP by phone number and code (for validation).
func (r *OTPRepository) FindByPhoneAndCode(ctx context.Context, phoneNumber, code string) (*authDomain.OTP, error) {
	var out *authDomain.OTP
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetOtpByPhoneAndCode(ctx, authdb.GetOtpByPhoneAndCodeParams{
			PhoneNumber: phoneNumber,
			Code:        code,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrOTPInvalidCode
			}
			return fmt.Errorf("failed to find OTP by phone and code: %w", err)
		}
		out = buildOTP(row.ID, row.TenantID, row.PhoneNumber, row.Code, row.SessionID, row.Purpose,
			row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
			row.CreatedAt, row.UpdatedAt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindLatestByPhone retrieves the most recent OTP for a phone number.
func (r *OTPRepository) FindLatestByPhone(ctx context.Context, phoneNumber string) (*authDomain.OTP, error) {
	var out *authDomain.OTP
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetLatestOtpByPhone(ctx, phoneNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil // No OTP found is not an error for this method
			}
			return fmt.Errorf("failed to find latest OTP by phone: %w", err)
		}
		out = buildOTP(row.ID, row.TenantID, row.PhoneNumber, row.Code, row.SessionID, row.Purpose,
			row.ExpiresAt, row.UsedAt, row.Attempts, row.MaxAttempts, row.IpAddress, row.UserAgent,
			row.CreatedAt, row.UpdatedAt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Update saves changes to an existing OTP (e.g., increment attempts, mark used).
func (r *OTPRepository) Update(ctx context.Context, otp *authDomain.OTP) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).UpdateOtp(ctx, authdb.UpdateOtpParams{
			ID:          idToPgUUID(otp.ID),
			TenantID:    idPtrToPgUUID(otp.TenantID),
			PhoneNumber: otp.PhoneNumber,
			Code:        otp.Code,
			SessionID:   otp.SessionID,
			Purpose:     string(otp.Purpose),
			ExpiresAt:   pgTimestamptz(otp.ExpiresAt),
			UsedAt:      pgTimestamptzPtr(otp.UsedAt),
			Attempts:    pgInt4(otp.Attempts),
			MaxAttempts: pgInt4(otp.MaxAttempts),
			Column11:    otp.IPAddress,
			UserAgent:   pgTextPtrEmpty(otp.UserAgent),
		}); err != nil {
			return fmt.Errorf("failed to update OTP: %w", err)
		}
		return nil
	})
}

// CountByPhoneInLastHour returns the number of OTPs sent to a phone in the last hour.
func (r *OTPRepository) CountByPhoneInLastHour(ctx context.Context, phoneNumber string) (int64, error) {
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountOtpByPhoneSince(ctx, authdb.CountOtpByPhoneSinceParams{
			PhoneNumber: phoneNumber,
			CreatedAt:   pgTimestamptz(time.Now().UTC().Add(-1 * time.Hour)),
		})
		if err != nil {
			return fmt.Errorf("failed to count OTPs for phone: %w", err)
		}
		count = c
		return nil
	})
	return count, err
}

// DeleteExpired removes all expired and used OTPs (cleanup).
func (r *OTPRepository) DeleteExpired(ctx context.Context) (int64, error) {
	now := time.Now().UTC()
	oneDayAgo := now.Add(-24 * time.Hour)
	var affected int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := authsqlc.NewQuerier(tx).DeleteExpiredOtp(ctx, authdb.DeleteExpiredOtpParams{
			ExpiresAt: pgTimestamptz(now),
			CreatedAt: pgTimestamptz(oneDayAgo),
		})
		if err != nil {
			return fmt.Errorf("failed to delete expired OTPs: %w", err)
		}
		affected = a
		return nil
	})
	return affected, err
}
