package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// CommissionRuleRepository is the pgx repository over financial.commission_rules,
// running on the RLS-fenced pilot pool via database.InTenantTx. It implements the
// resolver's read port (InEffectRules) and supports Create for seeding/overrides.
type CommissionRuleRepository struct {
	pilotPool *pgxpool.Pool
}

// NewCommissionRuleRepository constructs the repository over the pilot pgx pool.
func NewCommissionRuleRepository(pool *pgxpool.Pool) *CommissionRuleRepository {
	return &CommissionRuleRepository{pilotPool: pool}
}

const commissionRuleCols = `id::text, tenant_id::text, scope, scope_id::text, kind, calc_type, ` +
	`COALESCE(rate_bp, 0), amount_json, tiers_json, tier_mode, basis, trigger, effective_from, effective_to, ` +
	`COALESCE(notes, ''), created_at, updated_at, version`

type commissionRuleRow interface {
	Scan(dest ...any) error
}

func scanCommissionRule(s commissionRuleRow) (*domain.CommissionRule, error) {
	var r domain.CommissionRule
	var scope, kind, calc, tierMode, basis, trig string
	var scopeID *string
	var amountRaw, tiersRaw []byte
	if err := s.Scan(
		&r.ID, &r.TenantID, &scope, &scopeID, &kind, &calc,
		&r.RateBP, &amountRaw, &tiersRaw, &tierMode, &basis, &trig, &r.EffectiveFrom, &r.EffectiveTo,
		&r.Notes, &r.CreatedAt, &r.UpdatedAt, &r.Version,
	); err != nil {
		return nil, err
	}
	r.Scope = domain.CommissionScope(scope)
	r.Kind = domain.CommissionKind(kind)
	r.CalcType = domain.CommissionCalcType(calc)
	r.TierMode = domain.CommissionTierMode(tierMode)
	r.Basis = domain.CommissionBasis(basis)
	r.Trigger = trig
	if scopeID != nil && *scopeID != "" {
		id, err := sharedDomain.ParseID(*scopeID)
		if err != nil {
			return nil, fmt.Errorf("commission rule scope_id: %w", err)
		}
		r.ScopeID = &id
	}
	if len(amountRaw) > 0 && string(amountRaw) != "null" {
		var m sharedDomain.Money
		if err := json.Unmarshal(amountRaw, &m); err != nil {
			return nil, fmt.Errorf("commission rule amount_json: %w", err)
		}
		r.Amount = &m
	}
	if len(tiersRaw) > 0 && string(tiersRaw) != "null" {
		if err := json.Unmarshal(tiersRaw, &r.Tiers); err != nil {
			return nil, fmt.Errorf("commission rule tiers_json: %w", err)
		}
	}
	return &r, nil
}

// tiersJSON marshals the rule's tiers to JSON for persistence, or nil for a
// non-tiered rule so the (calc_type, value) check constraint holds.
func tiersJSON(rule *domain.CommissionRule) ([]byte, error) {
	if rule.CalcType != domain.CommissionCalcTiered || len(rule.Tiers) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(rule.Tiers)
	if err != nil {
		return nil, fmt.Errorf("marshal commission tiers: %w", err)
	}
	return b, nil
}

// tierModeOrDefault is the stored tier mode: flat_by_band unless the rule says otherwise.
func tierModeOrDefault(rule *domain.CommissionRule) string {
	if rule.TierMode == "" {
		return string(domain.CommissionTierFlatByBand)
	}
	return string(rule.TierMode)
}

// InEffectRules returns the tenant's commission rules for the kind whose effective
// window covers asOf and whose scope is on the given chain (tenant scope always
// qualifies). The resolver still picks the most specific; this filter just narrows
// the read. The chain's non-nil ids are matched by scope_id = ANY(...) — entity
// ids are globally unique, so there's no cross-scope collision, and the resolver's
// Matches re-checks the scope↔id pairing defensively.
func (r *CommissionRuleRepository) InEffectRules(ctx context.Context, tenantID sharedDomain.ID, chain domain.CommissionScopeChain, kind domain.CommissionKind, asOf time.Time) ([]*domain.CommissionRule, error) {
	chainIDs := make([]string, 0, 4)
	for _, id := range []*sharedDomain.ID{chain.LeaseID, chain.UnitID, chain.PropertyID, chain.EngagementID} {
		if id != nil {
			chainIDs = append(chainIDs, id.String())
		}
	}
	var out []*domain.CommissionRule
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT `+commissionRuleCols+` FROM financial.commission_rules`+
					` WHERE tenant_id = $1 AND kind = $2`+
					`   AND (effective_from IS NULL OR effective_from <= $3)`+
					`   AND (effective_to   IS NULL OR $3 <= effective_to)`+
					`   AND (scope = 'tenant' OR scope_id::text = ANY($4))`,
				tenantID.String(), string(kind), asOf, chainIDs)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				rule, err := scanCommissionRule(rows)
				if err != nil {
					return err
				}
				out = append(out, rule)
			}
			return rows.Err()
		})
	return out, err
}

// Create persists a commission rule.
func (r *CommissionRuleRepository) Create(ctx context.Context, rule *domain.CommissionRule) error {
	var amountJSON []byte
	if rule.Amount != nil {
		b, err := json.Marshal(rule.Amount)
		if err != nil {
			return fmt.Errorf("marshal commission amount: %w", err)
		}
		amountJSON = b
	}
	tiersRaw, err := tiersJSON(rule)
	if err != nil {
		return err
	}
	var scopeID *string
	if rule.ScopeID != nil {
		s := rule.ScopeID.String()
		scopeID = &s
	}
	if rule.ID.IsEmpty() {
		rule.ID = sharedDomain.NewID() // so the caller can return the created resource
	}
	now := time.Now().UTC()
	rule.CreatedAt, rule.UpdatedAt = now, now
	return database.InTenantTx(ctx, r.pilotPool, rule.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`INSERT INTO financial.commission_rules
					(id, tenant_id, scope, scope_id, kind, calc_type, rate_bp, amount_json, tiers_json,
					 basis, trigger, effective_from, effective_to, notes, created_at, updated_at, tier_mode)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$15,$16)`,
				rule.ID.String(), rule.TenantID.String(), string(rule.Scope), scopeID, string(rule.Kind),
				string(rule.CalcType), nullableRateBP(rule), amountJSON, tiersRaw,
				string(rule.Basis), rule.Trigger, rule.EffectiveFrom, rule.EffectiveTo, rule.Notes, now,
				tierModeOrDefault(rule),
			)
			if err != nil {
				return fmt.Errorf("create commission rule: %w", err)
			}
			return nil
		})
}

// GetByID returns one rule by id within the tenant, or (nil, nil) when absent.
func (r *CommissionRuleRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.CommissionRule, error) {
	var out *domain.CommissionRule
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rule, err := scanCommissionRule(tx.QueryRow(ctx,
				`SELECT `+commissionRuleCols+` FROM financial.commission_rules WHERE id = $1 AND tenant_id = $2`,
				id.String(), tenantID.String()))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				return err
			}
			out = rule
			return nil
		})
	return out, err
}

// List returns the tenant's rules matching the filter, newest-updated first.
func (r *CommissionRuleRepository) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.CommissionRuleFilter) ([]*domain.CommissionRule, error) {
	conds := []string{"tenant_id = $1"}
	args := []any{tenantID.String()}
	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if filter.Scope != nil {
		add("scope = $%d", string(*filter.Scope))
	}
	if filter.ScopeID != nil {
		add("scope_id = $%d", filter.ScopeID.String())
	}
	if filter.Kind != nil {
		add("kind = $%d", string(*filter.Kind))
	}
	if !filter.IncludeExpired {
		asOf := filter.AsOf
		if asOf.IsZero() {
			asOf = time.Now().UTC()
		}
		add("(effective_from IS NULL OR effective_from <= $%d)", asOf)
		add("(effective_to   IS NULL OR $%d <= effective_to)", asOf)
	}

	var out []*domain.CommissionRule
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT `+commissionRuleCols+` FROM financial.commission_rules WHERE `+
					strings.Join(conds, " AND ")+` ORDER BY updated_at DESC`, args...)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				rule, err := scanCommissionRule(rows)
				if err != nil {
					return err
				}
				out = append(out, rule)
			}
			return rows.Err()
		})
	return out, err
}

// Update replaces the mutable fields of an existing rule (the calc value, basis,
// trigger, effective window and notes) and bumps version. Scope/scope_id/kind are
// immutable — delete + recreate to change the target. Returns ErrNoRows-free: a
// missing id yields a NotFoundError.
func (r *CommissionRuleRepository) Update(ctx context.Context, rule *domain.CommissionRule) error {
	var amountJSON []byte
	if rule.Amount != nil {
		b, err := json.Marshal(rule.Amount)
		if err != nil {
			return fmt.Errorf("marshal commission amount: %w", err)
		}
		amountJSON = b
	}
	tiersRaw, err := tiersJSON(rule)
	if err != nil {
		return err
	}
	return database.InTenantTx(ctx, r.pilotPool, rule.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			tag, err := tx.Exec(ctx,
				`UPDATE financial.commission_rules
				 SET calc_type = $3, rate_bp = $4, amount_json = $5, tiers_json = $6, basis = $7, trigger = $8,
				     effective_from = $9, effective_to = $10, notes = $11,
				     updated_at = $12, tier_mode = $13, version = version + 1
				 WHERE id = $1 AND tenant_id = $2`,
				rule.ID.String(), rule.TenantID.String(), string(rule.CalcType), nullableRateBP(rule),
				amountJSON, tiersRaw, string(rule.Basis), rule.Trigger, rule.EffectiveFrom, rule.EffectiveTo,
				rule.Notes, time.Now().UTC(), tierModeOrDefault(rule))
			if err != nil {
				return fmt.Errorf("update commission rule: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return sharedDomain.NewNotFoundError("CommissionRule", rule.ID.String())
			}
			return nil
		})
}

// Delete removes a rule by id within the tenant. A missing id yields a NotFoundError.
func (r *CommissionRuleRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			tag, err := tx.Exec(ctx,
				`DELETE FROM financial.commission_rules WHERE id = $1 AND tenant_id = $2`,
				id.String(), tenantID.String())
			if err != nil {
				return fmt.Errorf("delete commission rule: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return sharedDomain.NewNotFoundError("CommissionRule", id.String())
			}
			return nil
		})
}

// nullableRateBP sends NULL for a non-percentage rule so the check constraint on
// (calc_type, value) holds and a fixed rule doesn't carry a stray 0 rate.
func nullableRateBP(rule *domain.CommissionRule) *int {
	if rule.CalcType == domain.CommissionCalcPercentage {
		v := rule.RateBP
		return &v
	}
	return nil
}
