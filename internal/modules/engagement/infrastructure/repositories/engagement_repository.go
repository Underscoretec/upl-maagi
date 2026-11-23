package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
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
	`COALESCE(metadata, '{}'::jsonb) AS metadata, COALESCE(notes, '') AS notes, ` +
	`created_by::text, updated_by::text, created_at, updated_at, version`

// engagementColsE is engagementCols qualified with the "e" alias for joined reads.
const engagementColsE = `e.id::text, e.tenant_id::text, e.property_id::text, e.owner_id::text, ` +
	`e.engagement_type, e.status, e.start_date, e.end_date, e.commission_rate::float8, ` +
	`COALESCE(e.commission_type, 'percent') AS commission_type, e.commission_amount::float8, ` +
	`COALESCE(e.metadata, '{}'::jsonb) AS metadata, COALESCE(e.notes, '') AS notes, ` +
	`e.created_by::text, e.updated_by::text, e.created_at, e.updated_at, e.version`

// engagementJoinCols are the transient JOIN projections (COALESCE'd so a missing
// property/owner row yields "" rather than a NULL-scan error). Order matches the
// tail of scanEngagementEnriched.
const engagementJoinCols = `COALESCE(p.title, '') AS property_title, ` +
	`COALESCE(p.neighborhood, '') AS property_neighborhood, ` +
	`COALESCE(p.district, '') AS property_district, ` +
	`COALESCE(p.city, '') AS property_city, ` +
	`COALESCE(NULLIF(o.company_name, ''), CONCAT(o.first_name, ' ', o.last_name)) AS owner_name`

const engagementJoins = `LEFT JOIN property.properties p ON p.id = e.property_id ` +
	`LEFT JOIN owner.owners o ON o.id = e.owner_id`

type rowScanner interface {
	Scan(dest ...any) error
}

// scanEngagement scans the 16 persisted columns (engagementCols order).
func scanEngagement(s rowScanner) (*engagementDomain.Engagement, error) {
	var e engagementDomain.Engagement
	var etStr, statusStr string
	if err := s.Scan(
		&e.ID, &e.TenantID, &e.PropertyID, &e.OwnerID,
		&etStr, &statusStr, &e.StartDate, &e.EndDate, &e.CommissionRate,
		&e.CommissionType, &e.CommissionAmount,
		&e.Metadata, &e.Notes, &e.CreatedBy, &e.UpdatedBy,
		&e.CreatedAt, &e.UpdatedAt, &e.Version,
	); err != nil {
		return nil, err
	}
	e.EngagementType = engagementDomain.EngagementType(etStr)
	e.Status = engagementDomain.EngagementStatus(statusStr)
	return &e, nil
}

// scanEngagementEnriched scans the 16 persisted columns plus the 5 JOIN
// projections (engagementColsE + engagementJoinCols order).
func scanEngagementEnriched(s rowScanner) (*engagementDomain.Engagement, error) {
	var e engagementDomain.Engagement
	var etStr, statusStr string
	if err := s.Scan(
		&e.ID, &e.TenantID, &e.PropertyID, &e.OwnerID,
		&etStr, &statusStr, &e.StartDate, &e.EndDate, &e.CommissionRate,
		&e.CommissionType, &e.CommissionAmount,
		&e.Metadata, &e.Notes, &e.CreatedBy, &e.UpdatedBy,
		&e.CreatedAt, &e.UpdatedAt, &e.Version,
		&e.PropertyTitle, &e.PropertyNeighborhood, &e.PropertyDistrict, &e.PropertyCity, &e.OwnerName,
	); err != nil {
		return nil, err
	}
	e.EngagementType = engagementDomain.EngagementType(etStr)
	e.Status = engagementDomain.EngagementStatus(statusStr)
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
					return fmt.Errorf("engagement not found")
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
					` WHERE property_id = $1 AND engagement_type = $2 AND tenant_id = $3`,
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
					` AND end_date BETWEEN NOW() AND NOW() + INTERVAL '30 days'`,
				tenantID.String(), engagementDomain.EngagementStatusActive.String(),
			).Scan(&stats.ExpiringSoon); err != nil {
				return fmt.Errorf("failed to query expiring count: %w", err)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *EngagementRepository) LookupPropertyOwner(ctx context.Context, propertyID, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	var ownerID sharedDomain.ID
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT owner_id::text FROM property.properties WHERE id = $1 AND tenant_id = $2`,
				propertyID.String(), tenantID.String()).Scan(&ownerID)
		})
	if err != nil {
		return sharedDomain.ID{}, fmt.Errorf("property not found or has no owner: %w", err)
	}
	return ownerID, nil
}

func (r *EngagementRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) ([]*engagementDomain.Engagement, int64, error) {
	// Build the shared WHERE clause + args (reused for count and select).
	var where strings.Builder
	where.WriteString("e.tenant_id = $1")
	args := []any{tenantID.String()}
	if filters != nil {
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
	}

	var out []*engagementDomain.Engagement
	var total int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM engagement.engagements e WHERE `+where.String(),
				args...).Scan(&total); err != nil {
				return err
			}

			// Append LIMIT/OFFSET placeholders after the filter args.
			selArgs := append(append([]any{}, args...), limit, offset)
			q := `SELECT ` + engagementColsE + `, ` + engagementJoinCols +
				` FROM engagement.engagements e ` + engagementJoins +
				` WHERE ` + where.String() +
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
