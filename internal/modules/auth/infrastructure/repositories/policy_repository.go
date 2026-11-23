package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// PolicyRepository is the PBAC policy store. NOTE: identity.policies does
// NOT currently exist in the schema or live DB — the authorization service's sole
// consumer (checkPolicies → FindByResource) fail-OPENS on error, so the policy
// path is effectively a no-op today (superseded by Casbin). This is a raw-pgx
// (not sqlc) implementation ON PURPOSE: sqlc cannot generate against a
// non-existent table. It is behavior-preserving — every query errors at runtime
// exactly as the retired GORM version did. Scheduled for resolution in the auth
// GORM-exit Phase 2 (Casbin/authz consolidation), where it is likely removed.
//
// It runs on the superuser pool via RunInSuperTx (bypasses RLS), matching the
// other auth-owned repos.
type PolicyRepository struct {
	pool *pgxpool.Pool
}

func NewPolicyRepository(pool *pgxpool.Pool) interfaces.PolicyRepository {
	return &PolicyRepository{pool: pool}
}

const policySelectColumns = `id, tenant_id, name, description, effect, rules, conditions, is_active, created_at, updated_at, created_by, updated_by`

func scanPolicy(row pgx.Row) (*userDomain.Policy, error) {
	var (
		id, tenantID, createdBy, updatedBy pgtype.UUID
		name, description, effect          string
		rules, conditions                  []byte
		isActive                           pgtype.Bool
		createdAt, updatedAt               pgtype.Timestamptz
	)
	if err := row.Scan(&id, &tenantID, &name, &description, &effect, &rules, &conditions,
		&isActive, &createdAt, &updatedAt, &createdBy, &updatedBy); err != nil {
		return nil, err
	}
	p := &userDomain.Policy{
		Name:        name,
		Description: description,
		Effect:      userDomain.PolicyEffect(effect),
		IsActive:    pgBoolVal(isActive),
	}
	p.ID = pgUUIDToID(id)
	p.TenantID = pgUUIDToID(tenantID)
	p.CreatedAt = timeFromTz(createdAt)
	p.UpdatedAt = timeFromTz(updatedAt)
	p.CreatedBy = pgUUIDToID(createdBy)
	p.UpdatedBy = pgUUIDToID(updatedBy)
	_ = unmarshalJSON(rules, &p.Rules)
	_ = unmarshalJSON(conditions, &p.Conditions)
	return p, nil
}

func (r *PolicyRepository) queryPolicies(ctx context.Context, where string, args ...any) ([]*userDomain.Policy, error) {
	var out []*userDomain.Policy
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT "+policySelectColumns+" FROM identity.policies "+where, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			p, err := scanPolicy(rows)
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PolicyRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.Policy, error) {
	var out *userDomain.Policy
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row := tx.QueryRow(ctx, "SELECT "+policySelectColumns+" FROM identity.policies WHERE id = $1", id.String())
		p, err := scanPolicy(row)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("policy not found")
			}
			return fmt.Errorf("failed to find policy: %w", err)
		}
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PolicyRepository) FindByResource(ctx context.Context, resource string) ([]*userDomain.Policy, error) {
	policies, err := r.queryPolicies(ctx, "WHERE resource = $1", resource)
	if err != nil {
		return nil, fmt.Errorf("failed to find policies by resource: %w", err)
	}
	return policies, nil
}

func (r *PolicyRepository) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Policy, error) {
	policies, err := r.queryPolicies(ctx, "WHERE tenant_id = $1", tenantID.String())
	if err != nil {
		return nil, fmt.Errorf("failed to find policies by tenant: %w", err)
	}
	return policies, nil
}

func (r *PolicyRepository) Create(ctx context.Context, policy *userDomain.Policy) error {
	rules, _ := marshalJSON(policy.Rules)
	conditions, _ := marshalJSON(policy.Conditions)
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO identity.policies (id, tenant_id, name, description, effect, rules, conditions, is_active, created_at, updated_at, created_by, updated_by)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now(), $9, $10)`,
			idToPgUUID(policy.ID), idToPgUUID(policy.TenantID), policy.Name, policy.Description,
			string(policy.Effect), rules, conditions, policy.IsActive,
			idToPgUUID(policy.CreatedBy), idToPgUUID(policy.UpdatedBy))
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to create policy: %w", err)
	}
	return nil
}

func (r *PolicyRepository) Update(ctx context.Context, policy *userDomain.Policy) error {
	rules, _ := marshalJSON(policy.Rules)
	conditions, _ := marshalJSON(policy.Conditions)
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE identity.policies SET tenant_id = $2, name = $3, description = $4, effect = $5,
			 rules = $6, conditions = $7, is_active = $8, updated_at = now(), updated_by = $9 WHERE id = $1`,
			idToPgUUID(policy.ID), idToPgUUID(policy.TenantID), policy.Name, policy.Description,
			string(policy.Effect), rules, conditions, policy.IsActive, idToPgUUID(policy.UpdatedBy))
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update policy: %w", err)
	}
	return nil
}

func (r *PolicyRepository) Delete(ctx context.Context, id domain.ID) error {
	return runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM identity.policies WHERE id = $1", id.String())
		if err != nil {
			return fmt.Errorf("failed to delete policy: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("policy not found")
		}
		return nil
	})
}

func (r *PolicyRepository) List(ctx context.Context, limit, offset int) ([]*userDomain.Policy, error) {
	policies, err := r.queryPolicies(ctx, "LIMIT $1 OFFSET $2", limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list policies: %w", err)
	}
	return policies, nil
}

func (r *PolicyRepository) FindGlobalPolicies(ctx context.Context) ([]*userDomain.Policy, error) {
	policies, err := r.queryPolicies(ctx, "WHERE tenant_id IS NULL")
	if err != nil {
		return nil, fmt.Errorf("failed to find global policies: %w", err)
	}
	return policies, nil
}

func (r *PolicyRepository) FindByEffect(ctx context.Context, effect userDomain.PolicyEffect) ([]*userDomain.Policy, error) {
	policies, err := r.queryPolicies(ctx, "WHERE effect = $1", string(effect))
	if err != nil {
		return nil, fmt.Errorf("failed to find policies by type: %w", err)
	}
	return policies, nil
}
