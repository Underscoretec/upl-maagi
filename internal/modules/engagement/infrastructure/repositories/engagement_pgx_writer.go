package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// engagement_pgx_writer.go — ADDITIVE pgx write primitives for
// EngagementRepository, added ALONGSIDE the GORM Create/Update in
// engagement_repository.go (untouched). No caller is flipped in this stage.
//
// Why these exist: the legacy import runs its whole job in one GORM transaction
// while the financial account writers were already flipped to pgx (a separate
// connection). A pgx renter-account insert FK-references engagement.engagements,
// so it cannot see an engagement created (uncommitted) on the GORM connection →
// fk_renter_accounts_engagement 23503. Migrating the engagement write onto the
// pgx pilot pool lets it compose into the same pgx unit-of-work as the financial
// writes (via database.InTenantTx, which reuses an ambient pgx tx from ctx), so
// the engagement is visible to the renter-account insert. See
// docs/proposals/import-pgx-unit-of-work.md.
//
// Raw pgx (not sqlc) mirrors the expense/disbursement repos and keeps the
// engagement module free of new sqlc scaffolding for one small table.

// CreateOnTx inserts a new engagement on a pgx transaction. Mirrors the GORM
// Create's column set. created_at/updated_at are stamped here (the GORM path
// relied on autoCreateTime/autoUpdateTime); NewEngagement already sets them via
// NewAggregateRoot, but we stamp defensively if zero.
func (r *EngagementRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, e *engagementDomain.Engagement) error {
	meta, err := marshalEngagementMetadata(e.Metadata)
	if err != nil {
		return err
	}
	tiers, err := marshalCommissionTiers(e)
	if err != nil {
		return err
	}
	if e.Reference == "" {
		// Reserved on the insert's transaction, so a failed insert leaves no gap.
		if e.Reference, err = nextEngagementReference(ctx, tx, e.TenantID, numbering.DocumentRef{PropertyID: e.PropertyID, OwnerID: e.OwnerID}); err != nil {
			return err
		}
	}
	now := time.Now().UTC()
	if e.CreatedAt.IsZero() {
		e.CreatedAt = now
	}
	if e.UpdatedAt.IsZero() {
		e.UpdatedAt = now
	}
	updatedBy := e.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = e.CreatedBy
	}

	const q = `
		INSERT INTO engagement.engagements
			(id, tenant_id, property_id, owner_id, engagement_type, status,
			 start_date, end_date, commission_rate, metadata, notes,
			 created_by, updated_by, created_at, updated_at, version,
			 commission_type, commission_amount, commission_tiers, commission_tier_mode, reference)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`
	if _, err := tx.Exec(ctx, q,
		e.ID.String(), e.TenantID.String(), e.PropertyID.String(), e.OwnerID.String(),
		e.EngagementType.String(), e.Status.String(),
		e.StartDate, e.EndDate, e.CommissionRate, meta, e.Notes,
		e.CreatedBy.String(), updatedBy.String(), e.CreatedAt, e.UpdatedAt, e.Version,
		commissionTypeOrDefault(e.CommissionType), e.CommissionAmount,
		tiers, nullableString(e.CommissionTierMode), e.Reference,
	); err != nil {
		return fmt.Errorf("create engagement (pgx): %w", err)
	}
	return nil
}

// nextEngagementReference renders the agency's next engagement reference
// (default ENG-0001) from its numbering scheme.
func nextEngagementReference(ctx context.Context, tx pgx.Tx, tenantID sharedDomain.ID, ref numbering.DocumentRef) (string, error) {
	repo := numbering.NewPgxRepository(tx)
	scheme, err := repo.GetActiveScheme(ctx, tenantID, numbering.DocumentTypeEngagement)
	if err != nil {
		return "", fmt.Errorf("engagement numbering scheme: %w", err)
	}
	if scheme == nil {
		scheme = numbering.DefaultScheme(numbering.DocumentTypeEngagement)
	}
	tokens, err := numbering.BuildTokens(ctx, tx, tenantID, nil, []numbering.DocumentRef{ref})
	if err != nil {
		return "", fmt.Errorf("engagement reference tokens: %w", err)
	}
	number, err := numbering.NewTemplateGenerator(repo).Generate(ctx, scheme, tenantID, tokens)
	if err != nil {
		return "", fmt.Errorf("engagement reference: %w", err)
	}
	return number, nil
}

// marshalCommissionTiers stores the bands of a tiered commission, NULL otherwise.
func marshalCommissionTiers(e *engagementDomain.Engagement) ([]byte, error) {
	if e.CommissionType != engagementDomain.CommissionTypeTiered || len(e.CommissionTiers) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(e.CommissionTiers)
	if err != nil {
		return nil, fmt.Errorf("marshal engagement commission tiers: %w", err)
	}
	return b, nil
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// commissionTypeOrDefault normalises the commission basis so a caller that
// leaves it blank persists the back-compat default ("percent") instead of "".
func commissionTypeOrDefault(t string) string {
	if t == "" {
		return "percent"
	}
	return t
}

// UpdateOnTx persists changes to an existing engagement on a pgx transaction,
// scoped by id AND tenant_id (RLS also scopes tenant). Mirrors the GORM Save's
// mutable column set and stamps updated_at, matching autoUpdateTime.
func (r *EngagementRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, e *engagementDomain.Engagement) error {
	meta, err := marshalEngagementMetadata(e.Metadata)
	if err != nil {
		return err
	}
	tiers, err := marshalCommissionTiers(e)
	if err != nil {
		return err
	}
	e.UpdatedAt = time.Now().UTC()
	updatedBy := e.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = e.CreatedBy
	}

	const q = `
		UPDATE engagement.engagements SET
			property_id = $2, owner_id = $3, engagement_type = $4, status = $5,
			start_date = $6, end_date = $7, commission_rate = $8, metadata = $9,
			notes = $10, updated_by = $11, updated_at = $12,
			commission_type = $14, commission_amount = $15,
			commission_tiers = $16, commission_tier_mode = $17
		WHERE id = $1 AND tenant_id = $13`
	ct, err := tx.Exec(ctx, q,
		e.ID.String(), e.PropertyID.String(), e.OwnerID.String(),
		e.EngagementType.String(), e.Status.String(),
		e.StartDate, e.EndDate, e.CommissionRate, meta, e.Notes,
		updatedBy.String(), e.UpdatedAt, e.TenantID.String(),
		commissionTypeOrDefault(e.CommissionType), e.CommissionAmount,
		tiers, nullableString(e.CommissionTierMode),
	)
	if err != nil {
		return fmt.Errorf("update engagement (pgx): %w", err)
	}
	if ct.RowsAffected() == 0 {
		return sharedDomain.NewNotFoundError("Engagement", e.ID.String())
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it composes into a caller's
// ambient pgx tx when present (the import unit-of-work), else opens its own
// tenant-scoped tx.
func (r *EngagementRepository) CreateCtx(ctx context.Context, e *engagementDomain.Engagement) error {
	return database.InTenantTx(ctx, r.pilotPool, e.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, e)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *EngagementRepository) UpdateCtx(ctx context.Context, e *engagementDomain.Engagement) error {
	return database.InTenantTx(ctx, r.pilotPool, e.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, e)
		})
}

// marshalEngagementMetadata renders the JSONMap for the jsonb metadata column,
// defaulting a nil/empty map to '{}' (json.Marshal(nil) yields "null").
func marshalEngagementMetadata(m sharedDomain.JSONMap) ([]byte, error) {
	if len(m) == 0 {
		return []byte("{}"), nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal engagement metadata: %w", err)
	}
	return b, nil
}
