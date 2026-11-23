package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// RenterActivationRepositoryImpl is the sqlc/pgx implementation of
// RenterActivationRepository over the RLS-fenced pilot pool. rental.renter_activations
// is FORCE RLS; every method runs inside runInTenantTx. Save persists the
// activation + domain events atomically via the pgx outbox path.
//
// The repository persists ONLY the columns the domain cleanly maps (the core
// activation/security-code flow). The delivery/security-tracking fields on the
// aggregate are gorm:"-" (no matching Goose columns) and are not written — see
// the RenterActivation struct doc. status is a pg enum in prod (varchar under the
// AutoMigrate test harness); passing a Go string works for both via pgx's
// parameter-type inference. activation_ip is inet (read back via ::text).
type RenterActivationRepositoryImpl struct {
	pool        *pgxpool.Pool
	outboxStore *outbox.OutboxStore
}

func NewRenterActivationRepository(pool *pgxpool.Pool, outboxStore *outbox.OutboxStore) rentalDomain.RenterActivationRepository {
	return &RenterActivationRepositoryImpl{pool: pool, outboxStore: outboxStore}
}

// renterActivationCols is the explicit projection (read order matches scanRenterActivation).
const renterActivationCols = `id::text, tenant_id::text, renter_profile_id::text, user_id::text,
	activation_code_hash, expires_at, max_attempts, attempt_count, status::text, activated_at,
	activation_ip::text, activation_user_agent, created_by::text, updated_by::text, created_at, updated_at`

func scanRenterActivation(row pgx.Row) (*rentalDomain.RenterActivation, error) {
	var (
		idStr, tenantIDStr, renterProfileIDStr, userIDStr string
		createdByStr, updatedByStr                        string
		a                                                 rentalDomain.RenterActivation
		status                                            string
		activatedAt                                       *time.Time
		activationIP, userAgent                           *string
	)
	if err := row.Scan(&idStr, &tenantIDStr, &renterProfileIDStr, &userIDStr,
		&a.ActivationCodeHash, &a.ExpiresAt, &a.MaxAttempts, &a.AttemptCount, &status, &activatedAt,
		&activationIP, &userAgent, &createdByStr, &updatedByStr, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	var err error
	if a.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if a.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if a.RenterProfileID, err = domain.ParseID(renterProfileIDStr); err != nil {
		return nil, err
	}
	if a.UserID, err = domain.ParseID(userIDStr); err != nil {
		return nil, err
	}
	if a.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if a.UpdatedBy, err = domain.ParseID(updatedByStr); err != nil {
		return nil, err
	}
	a.Status = rentalDomain.ActivationStatus(status)
	a.ActivatedAt = activatedAt
	a.ActivationIP = activationIP
	a.UserAgent = userAgent
	return &a, nil
}

func (r *RenterActivationRepositoryImpl) execUpsert(ctx context.Context, tx pgx.Tx, a *rentalDomain.RenterActivation, onConflict bool) error {
	updatedBy := a.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = a.CreatedBy
	}
	conflict := ""
	if onConflict {
		conflict = ` ON CONFLICT (id) DO UPDATE SET
			renter_profile_id = EXCLUDED.renter_profile_id, user_id = EXCLUDED.user_id,
			activation_code_hash = EXCLUDED.activation_code_hash, expires_at = EXCLUDED.expires_at,
			max_attempts = EXCLUDED.max_attempts, attempt_count = EXCLUDED.attempt_count,
			status = EXCLUDED.status, activated_at = EXCLUDED.activated_at,
			activation_ip = EXCLUDED.activation_ip, activation_user_agent = EXCLUDED.activation_user_agent,
			updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO rental.renter_activations
			(id, tenant_id, renter_profile_id, user_id, activation_code_hash, expires_at,
			 max_attempts, attempt_count, status, activated_at, activation_ip,
			 activation_user_agent, created_by, updated_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`+conflict,
		a.ID.String(), a.TenantID.String(), a.RenterProfileID.String(), a.UserID.String(),
		a.ActivationCodeHash, a.ExpiresAt, a.MaxAttempts, a.AttemptCount, string(a.Status), a.ActivatedAt,
		a.ActivationIP, a.UserAgent, a.CreatedBy.String(), updatedBy.String(),
		a.CreatedAt, a.UpdatedAt)
	return err
}

func (r *RenterActivationRepositoryImpl) Create(ctx context.Context, activation *rentalDomain.RenterActivation) error {
	if activation.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if activation.CreatedAt.IsZero() {
		activation.CreatedAt = time.Now().UTC()
	}
	if activation.UpdatedAt.IsZero() {
		activation.UpdatedAt = time.Now().UTC()
	}
	return runInTenantTx(ctx, r.pool, activation.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return r.execUpsert(ctx, tx, activation, false)
	})
}

func (r *RenterActivationRepositoryImpl) Update(ctx context.Context, activation *rentalDomain.RenterActivation) error {
	if activation.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	activation.UpdatedAt = time.Now().UTC()
	return runInTenantTx(ctx, r.pool, activation.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return r.execUpsert(ctx, tx, activation, true)
	})
}

func (r *RenterActivationRepositoryImpl) Save(ctx context.Context, activation *rentalDomain.RenterActivation) error {
	if activation.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if activation.CreatedAt.IsZero() {
		activation.CreatedAt = time.Now().UTC()
	}
	activation.UpdatedAt = time.Now().UTC()
	return runInTenantTx(ctx, r.pool, activation.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if err := r.execUpsert(ctx, tx, activation, true); err != nil {
			return fmt.Errorf("failed to save renter activation: %w", err)
		}
		for _, event := range activation.GetEvents() {
			if err := r.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		activation.ClearEvents()
		return nil
	})
}

func (r *RenterActivationRepositoryImpl) one(ctx context.Context, tenant, where string, args ...interface{}) (*rentalDomain.RenterActivation, error) {
	var out *rentalDomain.RenterActivation
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		a, e := scanRenterActivation(tx.QueryRow(ctx, "SELECT "+renterActivationCols+" FROM rental.renter_activations WHERE "+where, args...))
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return domain.NewNotFoundError("RenterActivation", "")
			}
			return e
		}
		out = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RenterActivationRepositoryImpl) many(ctx context.Context, tenant, sqlText string, args ...interface{}) ([]*rentalDomain.RenterActivation, error) {
	var out []*rentalDomain.RenterActivation
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sqlText, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			a, e := scanRenterActivation(rows)
			if e != nil {
				return e
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return out, err
}

func (r *RenterActivationRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RenterActivation, error) {
	return r.one(ctx, database.TenantFromContext(ctx), "id = $1", id.String())
}

func (r *RenterActivationRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RenterActivation, error) {
	return r.one(ctx, tenantID.String(), "id = $1 AND tenant_id = $2", id.String(), tenantID.String())
}

func (r *RenterActivationRepositoryImpl) FindByCode(ctx context.Context, code string, tenantID domain.ID) (*rentalDomain.RenterActivation, error) {
	return nil, fmt.Errorf("FindByCode is not supported - activation codes are hashed. Use FindByCodeHash or validate after retrieval")
}

func (r *RenterActivationRepositoryImpl) FindByCodeHash(ctx context.Context, codeHash string, tenantID domain.ID) (*rentalDomain.RenterActivation, error) {
	return r.one(ctx, tenantID.String(), "activation_code_hash = $1 AND tenant_id = $2", codeHash, tenantID.String())
}

func (r *RenterActivationRepositoryImpl) FindByRenterProfileID(ctx context.Context, renterProfileID, tenantID domain.ID) (*rentalDomain.RenterActivation, error) {
	return r.one(ctx, tenantID.String(),
		"renter_profile_id = $1 AND tenant_id = $2 ORDER BY created_at DESC LIMIT 1",
		renterProfileID.String(), tenantID.String())
}

func (r *RenterActivationRepositoryImpl) FindPendingActivations(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterActivation, error) {
	return r.many(ctx, tenantID.String(),
		"SELECT "+renterActivationCols+" FROM rental.renter_activations WHERE tenant_id = $1 AND status::text = ANY($2::text[]) AND expires_at > $3 ORDER BY created_at ASC",
		tenantID.String(),
		[]string{string(rentalDomain.ActivationStatusPending), string(rentalDomain.ActivationStatusDelivered), string(rentalDomain.ActivationStatusAttempted)},
		time.Now())
}

func (r *RenterActivationRepositoryImpl) FindExpiredActivations(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterActivation, error) {
	return r.many(ctx, tenantID.String(),
		"SELECT "+renterActivationCols+" FROM rental.renter_activations WHERE tenant_id = $1 AND status::text <> ALL($2::text[]) AND expires_at < $3 ORDER BY expires_at ASC",
		tenantID.String(),
		[]string{string(rentalDomain.ActivationStatusCompleted), string(rentalDomain.ActivationStatusExpired), string(rentalDomain.ActivationStatusCancelled)},
		time.Now())
}

func (r *RenterActivationRepositoryImpl) MarkAsActivated(ctx context.Context, id domain.ID, ipAddress, userAgent string) error {
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE rental.renter_activations
			SET status = $2, activated_at = now(), activation_ip = $3, activation_user_agent = $4, updated_at = now()
			WHERE id = $1`,
			id.String(), string(rentalDomain.ActivationStatusCompleted), ipAddress, userAgent)
		return err
	})
}

func (r *RenterActivationRepositoryImpl) MarkAsExpired(ctx context.Context, id domain.ID) error {
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			"UPDATE rental.renter_activations SET status = $2, updated_at = now() WHERE id = $1",
			id.String(), string(rentalDomain.ActivationStatusExpired))
		return err
	})
}

func (r *RenterActivationRepositoryImpl) DeleteExpired(ctx context.Context, tenantID domain.ID) error {
	expiredThreshold := time.Now().AddDate(0, 0, -90)
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			"DELETE FROM rental.renter_activations WHERE tenant_id = $1 AND status = $2 AND expires_at < $3",
			tenantID.String(), string(rentalDomain.ActivationStatusExpired), expiredThreshold)
		return err
	})
}

func (r *RenterActivationRepositoryImpl) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RenterActivation, error) {
	sqlText := "SELECT " + renterActivationCols + " FROM rental.renter_activations WHERE tenant_id = $1 ORDER BY created_at DESC"
	args := []interface{}{tenantID.String()}
	if limit > 0 {
		args = append(args, limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if offset > 0 {
		args = append(args, offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	return r.many(ctx, tenantID.String(), sqlText, args...)
}

func (r *RenterActivationRepositoryImpl) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	var n int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM rental.renter_activations WHERE tenant_id = $1", tenantID.String()).Scan(&n)
	})
	return n, err
}
