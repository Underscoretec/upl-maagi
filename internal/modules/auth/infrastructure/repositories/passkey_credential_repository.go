package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	authsqlc "maagi/internal/modules/auth/infrastructure/sqlc"
	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// PasskeyCredentialRepository persists WebAuthn credentials via sqlc on the
// superuser pgx pool. Passkey login/registration runs on public (pre-auth)
// routes, so queries run under database.RunInSuperTx (bypasses RLS) — matching
// the retired GORM SuperDB path.
type PasskeyCredentialRepository struct {
	pool *pgxpool.Pool
}

// NewPasskeyCredentialRepository creates a new passkey credential repository.
func NewPasskeyCredentialRepository(pool *pgxpool.Pool) interfaces.PasskeyCredentialRepository {
	return &PasskeyCredentialRepository{pool: pool}
}

func passkeyCredentialToDomain(m authdb.IdentityPasskeyCredential) *authDomain.PasskeyCredential {
	var transport domain.JSONMap
	_ = unmarshalJSON(m.Transport, &transport)
	return &authDomain.PasskeyCredential{
		ID:              pgUUIDToID(m.ID),
		UserID:          pgUUIDToID(m.UserID),
		TenantID:        pgUUIDToID(m.TenantID),
		CredentialID:    m.CredentialID,
		PublicKey:       m.PublicKey,
		AttestationType: m.AttestationType,
		Transport:       transport,
		SignCount:       uint32(m.SignCount),
		AAGUID:          m.Aaguid,
		CloneWarning:    m.CloneWarning,
		BackupEligible:  m.BackupEligible,
		BackupState:     m.BackupState,
		Name:            pgTextVal(m.Name),
		CreatedAt:       timeFromTz(m.CreatedAt),
		UpdatedAt:       timeFromTz(m.UpdatedAt),
		LastUsedAt:      timePtrFromTz(m.LastUsedAt),
		CreatedBy:       pgUUIDToIDPtr(m.CreatedBy),
		UpdatedBy:       pgUUIDToIDPtr(m.UpdatedBy),
		IsActive:        m.IsActive,
	}
}

func (r *PasskeyCredentialRepository) FindByID(ctx context.Context, id domain.ID) (*authDomain.PasskeyCredential, error) {
	var out *authDomain.PasskeyCredential
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasskeyCredentialByID(ctx, idToPgUUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrCredentialNotFound
			}
			return fmt.Errorf("failed to find passkey credential: %w", err)
		}
		out = passkeyCredentialToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeyCredentialRepository) FindByCredentialID(ctx context.Context, credentialID []byte) (*authDomain.PasskeyCredential, error) {
	var out *authDomain.PasskeyCredential
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := authsqlc.NewQuerier(tx).GetPasskeyCredentialByCredentialID(ctx, credentialID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return authDomain.ErrCredentialNotFound
			}
			return fmt.Errorf("failed to find passkey credential by credential ID: %w", err)
		}
		out = passkeyCredentialToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeyCredentialRepository) FindByUserID(ctx context.Context, userID domain.ID) ([]*authDomain.PasskeyCredential, error) {
	var out []*authDomain.PasskeyCredential
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListPasskeyCredentialsByUser(ctx, idToPgUUID(userID))
		if err != nil {
			return fmt.Errorf("failed to find passkey credentials by user ID: %w", err)
		}
		for _, row := range rows {
			out = append(out, passkeyCredentialToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeyCredentialRepository) FindActiveByUserID(ctx context.Context, userID domain.ID) ([]*authDomain.PasskeyCredential, error) {
	var out []*authDomain.PasskeyCredential
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListActivePasskeyCredentialsByUser(ctx, idToPgUUID(userID))
		if err != nil {
			return fmt.Errorf("failed to find active passkey credentials: %w", err)
		}
		for _, row := range rows {
			out = append(out, passkeyCredentialToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeyCredentialRepository) FindByUserAndTenant(ctx context.Context, userID domain.ID, tenantID domain.ID) ([]*authDomain.PasskeyCredential, error) {
	var out []*authDomain.PasskeyCredential
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListPasskeyCredentialsByUserAndTenant(ctx, authdb.ListPasskeyCredentialsByUserAndTenantParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return fmt.Errorf("failed to find passkey credentials by user and tenant: %w", err)
		}
		for _, row := range rows {
			out = append(out, passkeyCredentialToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PasskeyCredentialRepository) Create(ctx context.Context, credential *authDomain.PasskeyCredential) error {
	transport, err := marshalJSON(credential.Transport)
	if err != nil {
		return fmt.Errorf("failed to marshal transport: %w", err)
	}
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).CreatePasskeyCredential(ctx, authdb.CreatePasskeyCredentialParams{
			ID:              idToPgUUID(credential.ID),
			UserID:          idToPgUUID(credential.UserID),
			TenantID:        idToPgUUID(credential.TenantID),
			CredentialID:    credential.CredentialID,
			PublicKey:       credential.PublicKey,
			AttestationType: credential.AttestationType,
			Transport:       transport,
			SignCount:       int32(credential.SignCount),
			Aaguid:          credential.AAGUID,
			CloneWarning:    credential.CloneWarning,
			Name:            pgTextPtrEmpty(credential.Name),
			CreatedAt:       pgTimestamptzOrNow(credential.CreatedAt),
			UpdatedAt:       pgTimestamptzOrNow(credential.UpdatedAt),
			LastUsedAt:      pgTimestamptzPtr(credential.LastUsedAt),
			CreatedBy:       idPtrToPgUUID(credential.CreatedBy),
			UpdatedBy:       idPtrToPgUUID(credential.UpdatedBy),
			IsActive:        credential.IsActive,
			BackupEligible:  credential.BackupEligible,
			BackupState:     credential.BackupState,
		}); err != nil {
			return fmt.Errorf("failed to create passkey credential: %w", err)
		}
		return nil
	})
}

func (r *PasskeyCredentialRepository) Update(ctx context.Context, credential *authDomain.PasskeyCredential) error {
	transport, err := marshalJSON(credential.Transport)
	if err != nil {
		return fmt.Errorf("failed to marshal transport: %w", err)
	}
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := authsqlc.NewQuerier(tx).UpdatePasskeyCredential(ctx, authdb.UpdatePasskeyCredentialParams{
			ID:              idToPgUUID(credential.ID),
			UserID:          idToPgUUID(credential.UserID),
			TenantID:        idToPgUUID(credential.TenantID),
			CredentialID:    credential.CredentialID,
			PublicKey:       credential.PublicKey,
			AttestationType: credential.AttestationType,
			Transport:       transport,
			SignCount:       int32(credential.SignCount),
			Aaguid:          credential.AAGUID,
			CloneWarning:    credential.CloneWarning,
			Name:            pgTextPtrEmpty(credential.Name),
			LastUsedAt:      pgTimestamptzPtr(credential.LastUsedAt),
			UpdatedBy:       idPtrToPgUUID(credential.UpdatedBy),
			IsActive:        credential.IsActive,
			BackupEligible:  credential.BackupEligible,
			BackupState:     credential.BackupState,
		}); err != nil {
			return fmt.Errorf("failed to update passkey credential: %w", err)
		}
		return nil
	})
}

func (r *PasskeyCredentialRepository) Delete(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		affected, err := authsqlc.NewQuerier(tx).DeletePasskeyCredential(ctx, idToPgUUID(id))
		if err != nil {
			return fmt.Errorf("failed to delete passkey credential: %w", err)
		}
		if affected == 0 {
			return authDomain.ErrCredentialNotFound
		}
		return nil
	})
}

func (r *PasskeyCredentialRepository) Deactivate(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		affected, err := authsqlc.NewQuerier(tx).DeactivatePasskeyCredential(ctx, idToPgUUID(id))
		if err != nil {
			return fmt.Errorf("failed to deactivate passkey credential: %w", err)
		}
		if affected == 0 {
			return authDomain.ErrCredentialNotFound
		}
		return nil
	})
}

func (r *PasskeyCredentialRepository) CountByUserID(ctx context.Context, userID domain.ID) (int64, error) {
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountPasskeyCredentialsByUser(ctx, idToPgUUID(userID))
		if err != nil {
			return fmt.Errorf("failed to count passkey credentials: %w", err)
		}
		count = c
		return nil
	})
	return count, err
}

func (r *PasskeyCredentialRepository) CountActiveByUserID(ctx context.Context, userID domain.ID) (int64, error) {
	var count int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		c, err := authsqlc.NewQuerier(tx).CountActivePasskeyCredentialsByUser(ctx, idToPgUUID(userID))
		if err != nil {
			return fmt.Errorf("failed to count active passkey credentials: %w", err)
		}
		count = c
		return nil
	})
	return count, err
}
