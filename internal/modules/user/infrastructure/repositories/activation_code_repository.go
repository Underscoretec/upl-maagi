package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ActivationCodeRepositoryImpl is the sqlc-on-pgx implementation.
// identity.activation_codes is FORCE row-level security; tenant-scoped
// methods run inside runInTenantTx via usersqlc.NewQuerier(tx). FindByCodeHash
// uses the identity.lookup_activation_code SECURITY DEFINER function
// (public activation endpoint — no tenant context yet), run in a system tx with
// raw pgx (sqlc cannot type the function's RETURNS TABLE(...) shape).
type ActivationCodeRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewActivationCodeRepository creates a sqlc-on-pgx activation code repository.
func NewActivationCodeRepository(pool *pgxpool.Pool) *ActivationCodeRepositoryImpl {
	return &ActivationCodeRepositoryImpl{pool: pool}
}

// activationCodeFromParts builds a domain ActivationCode from the (identical)
// column set shared by the sqlc activation-code query rows.
func activationCodeFromParts(
	id, tenantID pgtype.UUID,
	userEmail domain.Email,
	codeHash string,
	expiresAt, usedAt pgtype.Timestamptz,
	status string,
	attemptCount int32,
	metadata []byte,
	createdAt, updatedAt pgtype.Timestamptz,
	createdBy, updatedBy pgtype.UUID,
	version int32,
) (*userDomain.ActivationCode, error) {
	ac := &userDomain.ActivationCode{
		UserEmail:    userEmail,
		CodeHash:     codeHash,
		TenantID:     pgUUIDToID(tenantID),
		ExpiresAt:    timeFromPg(expiresAt),
		UsedAt:       timePtrFromTz(usedAt),
		Status:       userDomain.ActivationStatus(status),
		AttemptCount: int(attemptCount),
	}
	ac.ID = pgUUIDToID(id)
	ac.CreatedAt = timeFromPg(createdAt)
	ac.UpdatedAt = timeFromPg(updatedAt)
	ac.CreatedBy = pgUUIDToID(createdBy)
	ac.UpdatedBy = pgUUIDToID(updatedBy)
	ac.Version = int(version)
	if err := unmarshalJSON(metadata, &ac.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return ac, nil
}

func activationCodeSaveParams(ac *userDomain.ActivationCode) (userdb.SaveActivationCodeParams, error) {
	createdAt := ac.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := ac.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	metadata, err := marshalJSON(ac.Metadata)
	if err != nil {
		return userdb.SaveActivationCodeParams{}, fmt.Errorf("metadata: %w", err)
	}
	return userdb.SaveActivationCodeParams{
		ID:           idToPgUUID(ac.ID),
		TenantID:     idToPgUUID(ac.TenantID),
		CreatedAt:    pgTimestamptz(createdAt),
		UpdatedAt:    pgTimestamptz(updatedAt),
		CreatedBy:    idToPgUUID(ac.CreatedBy),
		UpdatedBy:    idToPgUUID(ac.UpdatedBy),
		Version:      int32(ac.Version),
		UserEmail:    ac.UserEmail,
		CodeHash:     ac.CodeHash,
		ExpiresAt:    pgTimestamptz(ac.ExpiresAt),
		UsedAt:       pgTimestamptzPtr(ac.UsedAt),
		Status:       string(ac.Status),
		AttemptCount: int32(ac.AttemptCount),
		Metadata:     metadata,
	}, nil
}

// Save upserts by primary key (GORM Save semantics).
func (r *ActivationCodeRepositoryImpl) Save(ctx context.Context, activationCode *userDomain.ActivationCode) error {
	if activationCode == nil {
		return fmt.Errorf("activation code cannot be nil")
	}
	params, err := activationCodeSaveParams(activationCode)
	if err != nil {
		return err
	}
	err = runInTenantTx(ctx, r.pool, activationCode.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).SaveActivationCode(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to save activation code: %w", err)
	}
	return nil
}

func (r *ActivationCodeRepositoryImpl) FindByUserEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.ActivationCode, error) {
	var out *userDomain.ActivationCode
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindActivationCodeByUserEmail(ctx, userdb.FindActivationCodeByUserEmailParams{
			UserEmail: email,
			TenantID:  idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			row := rows[0]
			out, e = activationCodeFromParts(row.ID, row.TenantID, row.UserEmail, row.CodeHash, row.ExpiresAt, row.UsedAt, row.Status, row.AttemptCount, row.Metadata, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy, row.Version)
		}
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find activation code by user email: %w", err)
	}
	if out == nil {
		return nil, domain.NewNotFoundError("activation_code", "activation code not found for user")
	}
	return out, nil
}

// FindByCodeHash uses the SECURITY DEFINER lookup (bypasses RLS) — activation is a
// public endpoint before any tenant context, so run it in a system tx. sqlc
// cannot type the function's RETURNS TABLE(...) shape, so this reads with raw pgx.
func (r *ActivationCodeRepositoryImpl) FindByCodeHash(ctx context.Context, codeHash string) (*userDomain.ActivationCode, error) {
	var out *userDomain.ActivationCode
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT id, tenant_id, user_email, code_hash, expires_at, used_at, status,
			attempt_count, metadata, created_at, updated_at, created_by, updated_by, version
			FROM identity.lookup_activation_code($1)`, codeHash)
		if e != nil {
			return e
		}
		defer rows.Close()
		if rows.Next() {
			var (
				id, tenantID, createdBy, updatedBy pgtype.UUID
				userEmail                          domain.Email
				code                               string
				expiresAt, usedAt                  pgtype.Timestamptz
				createdAt, updatedAt               pgtype.Timestamptz
				status                             string
				attemptCount, version              int32
				metadata                           []byte
			)
			if e := rows.Scan(&id, &tenantID, &userEmail, &code, &expiresAt, &usedAt, &status,
				&attemptCount, &metadata, &createdAt, &updatedAt, &createdBy, &updatedBy, &version); e != nil {
				return e
			}
			out, e = activationCodeFromParts(id, tenantID, userEmail, code, expiresAt, usedAt, status,
				attemptCount, metadata, createdAt, updatedAt, createdBy, updatedBy, version)
			if e != nil {
				return e
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find activation code by hash: %w", err)
	}
	if out == nil {
		return nil, domain.NewNotFoundError("activation_code", "activation code not found")
	}
	return out, nil
}

// DeleteExpired removes expired/terminal activation codes for the ctx tenant.
func (r *ActivationCodeRepositoryImpl) DeleteExpired(ctx context.Context) error {
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).DeleteExpiredActivationCodes(ctx, pgTimestamptz(time.Now()))
	})
	if err != nil {
		return fmt.Errorf("failed to delete expired activation codes: %w", err)
	}
	return nil
}

func (r *ActivationCodeRepositoryImpl) FindActiveByTenantID(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*userDomain.ActivationCode, error) {
	var out []*userDomain.ActivationCode
	params := userdb.FindActiveActivationCodesByTenantParams{
		TenantID: idToPgUUID(tenantID),
		Status:   string(userDomain.ActivationStatusActive),
		Now:      pgTimestamptz(time.Now()),
	}
	if limit > 0 {
		params.Lim = pgInt4(limit)
	}
	if offset > 0 {
		params.Off = pgInt4(offset)
	}
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindActiveActivationCodesByTenant(ctx, params)
		if e != nil {
			return e
		}
		for _, row := range rows {
			ac, me := activationCodeFromParts(row.ID, row.TenantID, row.UserEmail, row.CodeHash, row.ExpiresAt, row.UsedAt, row.Status, row.AttemptCount, row.Metadata, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy, row.Version)
			if me != nil {
				return me
			}
			out = append(out, ac)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find active activation codes: %w", err)
	}
	return out, nil
}

func (r *ActivationCodeRepositoryImpl) CountActiveByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	var count int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		c, e := usersqlc.NewQuerier(tx).CountActiveActivationCodesByTenant(ctx, userdb.CountActiveActivationCodesByTenantParams{
			TenantID:  idToPgUUID(tenantID),
			Status:    string(userDomain.ActivationStatusActive),
			ExpiresAt: pgTimestamptz(time.Now()),
		})
		count = c
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count active activation codes: %w", err)
	}
	return count, nil
}
