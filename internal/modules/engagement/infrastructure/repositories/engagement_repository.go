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

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// EngagementRepository is the pgx implementation of the EngagementRepository
// interface. All reads and writes run on the RLS-fenced pgx pilot pool via
// database.InTenantTx (enlist-or-open), so a write composes into a caller's
// ambient pgx unit-of-work when present — the mechanism the import needs so a
// renter-account pgx insert can see the engagement it FK-references (see
// docs/proposals/import-pgx-unit-of-work.md). Write primitives (CreateOnTx/
// CreateCtx/UpdateOnTx/UpdateCtx) live in engagement_pgx_writer.go.
type EngagementRepository struct {
	pilotPool *pgxpool.Pool
}

// NewEngagementRepository creates a new pgx-backed EngagementRepository.
func NewEngagementRepository(pilotPool *pgxpool.Pool) *EngagementRepository {
	return &EngagementRepository{pilotPool: pilotPool}
}

// engagementCols is the persisted column set (uuids cast ::text so
// sharedDomain.ID.Scan takes the string form; commission_rate cast ::float8 for
// a clean *float64 scan). Order matches scanEngagement.
const engagementCols = `id::text, tenant_id::text, property_id::text, owner_id::text, ` +
	`engagement_type, status, start_date, end_date, commission_rate::float8, ` +
	`COALESCE(commission_type, 'percent') AS commission_type, commission_amount::float8, ` +
	`commission_tiers, COALESCE(commission_tier_mode, '') AS commission_tier_mode, COALESCE(reference, '') AS reference, ` +
	`COALESCE(metadata, '{}'::jsonb) AS metadata, COALESCE(notes, '') AS notes, ` +
	`created_by::text, updated_by::text, created_at, updated_at, version`

// engagementColsE is engagementCols qualified with the "e" alias for joined reads.
const engagementColsE = `e.id::text, e.tenant_id::text, e.property_id::text, e.owner_id::text, ` +
	`e.engagement_type, e.status, e.start_date, e.end_date, e.commission_rate::float8, ` +
	`COALESCE(e.commission_type, 'percent') AS commission_type, e.commission_amount::float8, ` +
	`e.commission_tiers, COALESCE(e.commission_tier_mode, '') AS commission_tier_mode, COALESCE(e.reference, '') AS reference, ` +
	`COALESCE(e.metadata, '{}'::jsonb) AS metadata, COALESCE(e.notes, '') AS notes, ` +
	`e.created_by::text, e.updated_by::text, e.created_at, e.updated_at, e.version`

// engagementJoinCols are the transient JOIN projections (COALESCE'd so a missing
// property/owner row yields "" rather than a NULL-scan error). Order matches the
// tail of scanEngagementEnriched.
const engagementJoinCols = `COALESCE(p.title, '') AS property_title, ` +
	`COALESCE(p.neighborhood, '') AS property_neighborhood, ` +
	`COALESCE(p.district, '') AS property_district, ` +
	`COALESCE(p.city, '') AS property_city, ` +
	`COALESCE(NULLIF(o.company_name, ''), CONCAT(o.first_name, ' ', o.last_name)) AS owner_name, ` +
	`COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(o.salutation, '') END, '') AS owner_salutation`

const engagementJoins = `LEFT JOIN property.properties p ON p.id = e.property_id ` +
	`LEFT JOIN owner.owners o ON o.id = e.owner_id`

type rowScanner interface {
	Scan(dest ...any) error
}

// scanEngagement scans the 16 persisted columns (engagementCols order).
func scanEngagement(s rowScanner) (*engagementDomain.Engagement, error) {
	var e engagementDomain.Engagement
	var etStr, statusStr string
	var tiersRaw []byte
	if err := s.Scan(
		&e.ID, &e.TenantID, &e.PropertyID, &e.OwnerID,
		&etStr, &statusStr, &e.StartDate, &e.EndDate, &e.CommissionRate,
		&e.CommissionType, &e.CommissionAmount, &tiersRaw, &e.CommissionTierMode, &e.Reference,
		&e.Metadata, &e.Notes, &e.CreatedBy, &e.UpdatedBy,
		&e.CreatedAt, &e.UpdatedAt, &e.Version,
	); err != nil {
		return nil, err
	}
	e.EngagementType = engagementDomain.EngagementType(etStr)
	e.Status = engagementDomain.EngagementStatus(statusStr)
	if err := unmarshalCommissionTiers(tiersRaw, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// scanEngagementEnriched scans the 16 persisted columns plus the 6 JOIN
// projections (engagementColsE + engagementJoinCols order).
func scanEngagementEnriched(s rowScanner) (*engagementDomain.Engagement, error) {
	var e engagementDomain.Engagement
	var etStr, statusStr string
	var tiersRaw []byte
	if err := s.Scan(
		&e.ID, &e.TenantID, &e.PropertyID, &e.OwnerID,
		&etStr, &statusStr, &e.StartDate, &e.EndDate, &e.CommissionRate,
		&e.CommissionType, &e.CommissionAmount, &tiersRaw, &e.CommissionTierMode, &e.Reference,
		&e.Metadata, &e.Notes, &e.CreatedBy, &e.UpdatedBy,
		&e.CreatedAt, &e.UpdatedAt, &e.Version,
		&e.PropertyTitle, &e.PropertyNeighborhood, &e.PropertyDistrict, &e.PropertyCity, &e.OwnerName, &e.OwnerSalutation,
	); err != nil {
		return nil, err
	}
	e.EngagementType = engagementDomain.EngagementType(etStr)
	e.Status = engagementDomain.EngagementStatus(statusStr)
	if err := unmarshalCommissionTiers(tiersRaw, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// Create persists a new engagement via the pgx write path (CreateCtx enlists in
// an ambient pgx tx when present, else opens its own tenant tx). The pgx path is
// the import FK-visibility fix — see engagement_pgx_writer.go.
func (r *EngagementRepository) Create(ctx context.Context, engagement *engagementDomain.Engagement) error {
	return r.CreateCtx(ctx, engagement)
}

func (r *EngagementRepository) Update(ctx context.Context, engagement *engagementDomain.Engagement) error {
	return r.UpdateCtx(ctx, engagement)
}

func (r *EngagementRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	var out *engagementDomain.Engagement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx,
				`SELECT `+engagementColsE+`, `+engagementJoinCols+
					` FROM engagement.engagements e `+engagementJoins+
					` WHERE e.id = $1 AND e.tenant_id = $2`,
				id.String(), tenantID.String())
			eng, err := scanEngagementEnriched(row)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("Engagement", id.String())
				}
				return err
			}
			out = eng
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *EngagementRepository) FindByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	var out []*engagementDomain.Engagement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT `+engagementCols+` FROM engagement.engagements`+
					` WHERE property_id = $1 AND tenant_id = $2 ORDER BY engagement_type ASC`,
				propertyID.String(), tenantID.String())
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				eng, err := scanEngagement(rows)
				if err != nil {
					return err
				}
				out = append(out, eng)
			}
			return rows.Err()
		})
	return out, err
}

func (r *EngagementRepository) FindByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType engagementDomain.EngagementType, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	var out *engagementDomain.Engagement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx,
				`SELECT `+engagementCols+` FROM engagement.engagements`+
					` WHERE property_id = $1 AND engagement_type = $2 AND tenant_id = $3`+
					` ORDER BY created_at DESC, id LIMIT 1`,
				propertyID.String(), engType.String(), tenantID.String())
			eng, err := scanEngagement(row)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // not found → (nil, nil)
				}
				return err
			}
			out = eng
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *EngagementRepository) FindActiveByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType engagementDomain.EngagementType, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	var out *engagementDomain.Engagement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx,
				`SELECT `+engagementCols+` FROM engagement.engagements`+
					` WHERE property_id = $1 AND engagement_type = $2 AND status = $3 AND tenant_id = $4`,
				propertyID.String(), engType.String(), engagementDomain.EngagementStatusActive.String(), tenantID.String())
			eng, err := scanEngagement(row)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // not found → (nil, nil)
				}
				return err
			}
			out = eng
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindScheduledByPropertyAndType returns the property's scheduled engagement of
// the service, or (nil, nil) when there is none.
func (r *EngagementRepository) FindScheduledByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType engagementDomain.EngagementType, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	var out *engagementDomain.Engagement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx,
				`SELECT `+engagementCols+` FROM engagement.engagements`+
					` WHERE property_id = $1 AND engagement_type = $2 AND status = $3 AND tenant_id = $4`,
				propertyID.String(), engType.String(), engagementDomain.EngagementStatusScheduled.String(), tenantID.String())
			eng, err := scanEngagement(row)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			out = eng
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindDueScheduled lists scheduled engagements whose start date is on or before
// asOf, across agencies (engagement.find_due_scheduled_engagements, a system read
// with no agency set). The handover then works agency by agency under RLS.
func (r *EngagementRepository) FindDueScheduled(ctx context.Context, asOf time.Time, limit int) ([]engagementDomain.DueEngagement, error) {
	var out []engagementDomain.DueEngagement
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id::text, tenant_id::text FROM engagement.find_due_scheduled_engagements($1::date, $2)`,
			asOf.UTC().Format("2006-01-02"), limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d engagementDomain.DueEngagement
			if err := rows.Scan(&d.ID, &d.TenantID); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindDueTaxFees lists fixed-fee tax engagements whose yearly fee for asOf's
// year is due and not yet charged, across agencies
// (engagement.find_due_tax_fees, a system read with no agency set).
func (r *EngagementRepository) FindDueTaxFees(ctx context.Context, asOf time.Time, limit int) ([]engagementDomain.DueEngagement, error) {
	var out []engagementDomain.DueEngagement
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id::text, tenant_id::text FROM engagement.find_due_tax_fees($1::date, $2)`,
			asOf.UTC().Format("2006-01-02"), limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d engagementDomain.DueEngagement
			if err := rows.Scan(&d.ID, &d.TenantID); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *EngagementRepository) FindByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	var out []*engagementDomain.Engagement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT `+engagementCols+` FROM engagement.engagements`+
					` WHERE owner_id = $1 AND tenant_id = $2 ORDER BY created_at DESC`,
				ownerID.String(), tenantID.String())
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				eng, err := scanEngagement(rows)
				if err != nil {
					return err
				}
				out = append(out, eng)
			}
			return rows.Err()
		})
	return out, err
}

func (r *EngagementRepository) GetStatistics(ctx context.Context, tenantID sharedDomain.ID) (*engagementDomain.EngagementStatistics, error) {
	stats := &engagementDomain.EngagementStatistics{
		ByStatus:        make(map[engagementDomain.EngagementStatus]int64),
		ByType:          make(map[engagementDomain.EngagementType]int64),
		ByTypeAndStatus: make(map[engagementDomain.EngagementType]map[engagementDomain.EngagementStatus]int64),
	}

	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// Query 1: counts grouped by type and status.
			rows, err := tx.Query(ctx,
				`SELECT engagement_type, status, COUNT(*) AS count FROM engagement.engagements`+
					` WHERE tenant_id = $1 GROUP BY engagement_type, status`,
				tenantID.String())
			if err != nil {
				return fmt.Errorf("failed to query type/status counts: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var etStr, statusStr string
				var count int64
				if err := rows.Scan(&etStr, &statusStr, &count); err != nil {
					return err
				}
				et := engagementDomain.EngagementType(etStr)
				es := engagementDomain.EngagementStatus(statusStr)
				stats.Total += count
				stats.ByStatus[es] += count
				stats.ByType[et] += count
				if stats.ByTypeAndStatus[et] == nil {
					stats.ByTypeAndStatus[et] = make(map[engagementDomain.EngagementStatus]int64)
				}
				stats.ByTypeAndStatus[et][es] = count
			}
			if err := rows.Err(); err != nil {
				return err
			}
			stats.DraftsCount = stats.ByStatus[engagementDomain.EngagementStatusDraft]

			// Query 2: active engagements expiring within 30 days.
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM engagement.engagements`+
					` WHERE tenant_id = $1 AND status = $2`+
					` AND end_date BETWEEN (NOW() AT TIME ZONE 'UTC')::date AND (NOW() AT TIME ZONE 'UTC')::date + 30`,
				tenantID.String(), engagementDomain.EngagementStatusActive.String(),
			).Scan(&stats.ExpiringSoon); err != nil {
				return fmt.Errorf("failed to query expiring count: %w", err)
			}

			// Query 3: properties with engagements but no active rental one.
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(DISTINCT e.property_id) FROM engagement.engagements e`+
					` WHERE e.tenant_id = $1 AND NOT EXISTS (SELECT 1 FROM engagement.engagements ar`+
					` WHERE ar.property_id = e.property_id AND ar.engagement_type = 'rental' AND ar.status = 'active')`,
				tenantID.String(),
			).Scan(&stats.PropertiesWithoutActiveRental); err != nil {
				return fmt.Errorf("failed to query properties without an active rental engagement: %w", err)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *EngagementRepository) LookupPropertyOwner(ctx context.Context, propertyID, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	var ownerStr *string
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT owner_id::text FROM property.properties WHERE id = $1 AND tenant_id = $2`,
				propertyID.String(), tenantID.String()).Scan(&ownerStr)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return sharedDomain.ID{}, sharedDomain.NewDomainError("ENGAGEMENT_PROPERTY_NOT_FOUND", "property not found")
	}
	if err != nil {
		return sharedDomain.ID{}, fmt.Errorf("failed to look up the property owner: %w", err)
	}
	if ownerStr == nil || *ownerStr == "" {
		return sharedDomain.ID{}, sharedDomain.NewDomainError("ENGAGEMENT_PROPERTY_HAS_NO_OWNER", "the property has no owner; assign an owner or pass owner_id")
	}
	ownerID, err := sharedDomain.ParseID(*ownerStr)
	if err != nil {
		return sharedDomain.ID{}, fmt.Errorf("invalid owner id on property: %w", err)
	}
	return ownerID, nil
}

func (r *EngagementRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) ([]*engagementDomain.Engagement, int64, error) {
	// Build the shared WHERE clause + args (reused for count and select).
	where, args := engagementWhere(tenantID, filters, false)

	var out []*engagementDomain.Engagement
	var total int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM engagement.engagements e `+engagementJoins+` WHERE `+where,
				args...).Scan(&total); err != nil {
				return err
			}

			// Append LIMIT/OFFSET placeholders after the filter args.
			selArgs := append(append([]any{}, args...), limit, offset)
			q := `SELECT ` + engagementColsE + `, ` + engagementJoinCols +
				` FROM engagement.engagements e ` + engagementJoins +
				` WHERE ` + where +
				` ORDER BY e.created_at DESC` +
				fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)

			rows, err := tx.Query(ctx, q, selArgs...)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				eng, err := scanEngagementEnriched(rows)
				if err != nil {
					return err
				}
				out = append(out, eng)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// unmarshalCommissionTiers reads the commission_tiers column (NULL for
// non-tiered engagements).
func unmarshalCommissionTiers(raw []byte, e *engagementDomain.Engagement) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, &e.CommissionTiers); err != nil {
		return fmt.Errorf("engagement commission_tiers: %w", err)
	}
	return nil
}

// ListByProperty returns one page of properties that have an engagement matching
// filters (type, status, search), each with ALL its engagements (current and
// history) and the number of its current leases with their own commission rate.
// Properties are ordered by title.
func (r *EngagementRepository) ListByProperty(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) ([]*engagementDomain.PropertyEngagements, engagementDomain.PropertyListTotals, error) {
	where, args := engagementWhere(tenantID, filters, true)
	matched := `SELECT DISTINCT e.property_id FROM engagement.engagements e ` + engagementJoins + ` WHERE ` + where

	var groups []*engagementDomain.PropertyEngagements
	var totals engagementDomain.PropertyListTotals
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM (`+matched+`) m`, args...).Scan(&totals.Properties); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM engagement.engagements e `+engagementJoins+` WHERE `+where, args...).Scan(&totals.Engagements); err != nil {
				return err
			}
			pageArgs := append(append([]any{}, args...), limit, offset)
			rows, err := tx.Query(ctx,
				`SELECT m.property_id::text FROM (`+matched+`) m`+
					` LEFT JOIN property.properties pp ON pp.id = m.property_id`+
					` ORDER BY COALESCE(pp.title, ''), m.property_id`+
					fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2), pageArgs...)
			if err != nil {
				return err
			}
			var ids []string
			for rows.Next() {
				var id string
				if err := rows.Scan(&id); err != nil {
					rows.Close()
					return err
				}
				ids = append(ids, id)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			if len(ids) == 0 {
				return nil
			}

			byProperty := make(map[string]*engagementDomain.PropertyEngagements, len(ids))
			for _, id := range ids {
				pid, err := sharedDomain.ParseID(id)
				if err != nil {
					return err
				}
				g := &engagementDomain.PropertyEngagements{PropertyID: pid}
				byProperty[id] = g
				groups = append(groups, g)
			}

			// Every engagement of those properties: current ones first, then history.
			rows, err = tx.Query(ctx,
				`SELECT `+engagementColsE+`, `+engagementJoinCols+
					` FROM engagement.engagements e `+engagementJoins+
					` WHERE e.property_id = ANY($1::uuid[])`+
					` ORDER BY CASE e.status WHEN 'active' THEN 0 WHEN 'scheduled' THEN 1 WHEN 'paused' THEN 2 WHEN 'draft' THEN 3 ELSE 4 END,`+
					` e.start_date DESC NULLS LAST, e.created_at DESC`, ids)
			if err != nil {
				return err
			}
			for rows.Next() {
				eng, err := scanEngagementEnriched(rows)
				if err != nil {
					rows.Close()
					return err
				}
				g := byProperty[eng.PropertyID.String()]
				if g == nil {
					continue
				}
				if g.PropertyTitle == "" {
					g.PropertyTitle, g.PropertyNeighborhood = eng.PropertyTitle, eng.PropertyNeighborhood
					g.PropertyDistrict, g.PropertyCity = eng.PropertyDistrict, eng.PropertyCity
				}
				// The owner of the current engagement (the first one listed).
				if g.OwnerID.IsEmpty() {
					g.OwnerID, g.OwnerName, g.OwnerSalutation = eng.OwnerID, eng.OwnerName, eng.OwnerSalutation
				}
				g.Engagements = append(g.Engagements, eng)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}

			// Current leases with their own commission rate (a lease rule wins over
			// the engagement's).
			rows, err = tx.Query(ctx,
				`SELECT l.property_id::text, COUNT(DISTINCT l.id)
				 FROM rental.leases l
				 JOIN financial.commission_rules r
				   ON r.scope = 'lease' AND r.scope_id = l.id AND r.kind = 'management'
				  AND (r.effective_to IS NULL OR r.effective_to >= now())
				 WHERE l.property_id = ANY($1::uuid[]) AND l.status IN ('draft', 'pending', 'active')
				 GROUP BY l.property_id`, ids)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id string
				var n int
				if err := rows.Scan(&id, &n); err != nil {
					return err
				}
				if g := byProperty[id]; g != nil {
					g.LeaseOverrides = n
				}
			}
			return rows.Err()
		})
	if err != nil {
		return nil, totals, err
	}
	return groups, totals, nil
}

// engagementWhere builds the WHERE clause (on alias e, with the property p and
// owner o joins) and its args for the engagement filters. Type, status, search
// and expiring apply to the same engagement. byProperty adds the property-level
// filter "no active rental engagement".
func engagementWhere(tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, byProperty bool) (string, []any) {
	var where strings.Builder
	where.WriteString("e.tenant_id = $1")
	args := []any{tenantID.String()}
	if filters == nil {
		return where.String(), args
	}
	if filters.EngagementType != nil {
		args = append(args, filters.EngagementType.String())
		fmt.Fprintf(&where, " AND e.engagement_type = $%d", len(args))
	}
	if filters.Status != nil {
		args = append(args, filters.Status.String())
		fmt.Fprintf(&where, " AND e.status = $%d", len(args))
	}
	if filters.PropertyID != nil {
		args = append(args, filters.PropertyID.String())
		fmt.Fprintf(&where, " AND e.property_id = $%d", len(args))
	}
	if filters.OwnerID != nil {
		args = append(args, filters.OwnerID.String())
		fmt.Fprintf(&where, " AND e.owner_id = $%d", len(args))
	}
	if q := strings.TrimSpace(filters.Search); q != "" {
		args = append(args, q)
		where.WriteString(" AND " + searchsql.AnyContains([]string{"p.title", "p.property_code", "e.reference",
			"COALESCE(NULLIF(o.company_name, ''), CONCAT(o.first_name, ' ', o.last_name))"}, fmt.Sprintf("$%d", len(args))))
	}
	if filters.ExpiringSoon {
		fmt.Fprintf(&where, " AND e.status = 'active' AND e.end_date BETWEEN (NOW() AT TIME ZONE 'UTC')::date AND (NOW() AT TIME ZONE 'UTC')::date + %d",
			engagementDomain.ExpiringSoonDays)
	}
	if byProperty && filters.WithoutActiveRental {
		where.WriteString(" AND NOT EXISTS (SELECT 1 FROM engagement.engagements ar" +
			" WHERE ar.property_id = e.property_id AND ar.engagement_type = 'rental' AND ar.status = 'active')")
	}
	return where.String(), args
}
