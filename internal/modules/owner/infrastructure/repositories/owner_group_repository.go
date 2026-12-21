package repositories

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
	"maagi/internal/shared/searchsql"
)

// owner_group_repository.go — owner-group repository (owner GORM-exit). Static
// CRUD + member ops → sqlc (ownerdb); the dynamic List (filters + pagination +
// whitelisted sort) stays hand-pgx. Tenant-scoped via RLS (RunInTenantTx).
type OwnerGroupRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerGroupRepository creates a new owner group repository.
func NewOwnerGroupRepository(pilotPool *pgxpool.Pool) *OwnerGroupRepository {
	return &OwnerGroupRepository{pilotPool: pilotPool}
}

func (r *OwnerGroupRepository) tenantCtx(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

// groupFromRow maps a sqlc owner_groups row (+ member_count) to the domain group.
func groupFromRow(r ownerdb.GetOwnerGroupByIDRow) *ownerDomain.OwnerGroup {
	g := &ownerDomain.OwnerGroup{
		Name:        r.Name,
		Description: r.Description,
		GroupType:   ownerDomain.OwnerGroupType(r.GroupType),
		Status:      ownerDomain.OwnerGroupStatus(r.Status),
		Rules:       r.Rules,
		IsSystem:    r.IsSystem,
		Version:     int(r.Version),
		MemberCount: r.MemberCount,
	}
	g.ID = pgconv.PgUUIDToID(r.ID)
	g.TenantID = pgconv.PgUUIDToID(r.TenantID)
	g.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	g.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	g.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	g.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return g
}

// Create persists a new owner group.
func (r *OwnerGroupRepository) Create(ctx context.Context, group *ownerDomain.OwnerGroup) error {
	now := time.Now().UTC()
	if group.CreatedAt.IsZero() {
		group.CreatedAt = now
	}
	group.UpdatedAt = now
	return database.RunInTenantTx(ctx, r.pilotPool, group.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).CreateOwnerGroup(ctx, ownerdb.CreateOwnerGroupParams{
				ID:          pgconv.IDToPgUUID(group.ID),
				TenantID:    pgconv.IDToPgUUID(group.TenantID),
				Name:        group.Name,
				Description: pgconv.PgText(group.Description),
				GroupType:   string(group.GroupType),
				Status:      string(group.Status),
				Rules:       group.Rules,
				IsSystem:    group.IsSystem,
				CreatedBy:   pgconv.IDOrNull(group.CreatedBy),
				UpdatedBy:   pgconv.IDOrNull(group.UpdatedBy),
				CreatedAt:   pgconv.PgTimestamptz(group.CreatedAt),
				UpdatedAt:   pgconv.PgTimestamptz(group.UpdatedAt),
				Version:     int32(group.Version),
			}); err != nil {
				return fmt.Errorf("create owner_group (sqlc): %w", err)
			}
			return nil
		})
}

// GetByID retrieves an owner group (with member count) scoped to a tenant.
func (r *OwnerGroupRepository) GetByID(ctx context.Context, tenantID, groupID domain.ID) (*ownerDomain.OwnerGroup, error) {
	var result *ownerDomain.OwnerGroup
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetOwnerGroupByID(ctx, ownerdb.GetOwnerGroupByIDParams{
				ID: pgconv.IDToPgUUID(groupID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return ownerDomain.ErrOwnerGroupNotFound
			}
			if e != nil {
				return e
			}
			result = groupFromRow(row)
			return nil
		})
	return result, err
}

// Update saves changes with optimistic locking (version).
func (r *OwnerGroupRepository) Update(ctx context.Context, group *ownerDomain.OwnerGroup) error {
	group.UpdatedAt = time.Now().UTC()
	return database.RunInTenantTx(ctx, r.pilotPool, group.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).UpdateOwnerGroup(ctx, ownerdb.UpdateOwnerGroupParams{
				Name:        group.Name,
				Description: pgconv.PgText(group.Description),
				GroupType:   string(group.GroupType),
				Status:      string(group.Status),
				Rules:       group.Rules,
				IsSystem:    group.IsSystem,
				UpdatedBy:   pgconv.IDOrNull(group.UpdatedBy),
				UpdatedAt:   pgconv.PgTimestamptz(group.UpdatedAt),
				ID:          pgconv.IDToPgUUID(group.ID),
				TenantID:    pgconv.IDToPgUUID(group.TenantID),
				Version:     int32(group.Version),
			})
			if err != nil {
				return fmt.Errorf("update owner_group (sqlc): %w", err)
			}
			if n == 0 {
				return fmt.Errorf("optimistic lock conflict: group %s was modified by another process", group.ID)
			}
			group.Version++
			return nil
		})
}

// Delete hard-deletes an owner group.
func (r *OwnerGroupRepository) Delete(ctx context.Context, tenantID, groupID domain.ID) error {
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).DeleteOwnerGroup(ctx, ownerdb.DeleteOwnerGroupParams{
				ID: pgconv.IDToPgUUID(groupID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
		})
}

// AddMember adds an owner to a group.
func (r *OwnerGroupRepository) AddMember(ctx context.Context, member *ownerDomain.OwnerGroupMember) error {
	if member.AddedAt.IsZero() {
		member.AddedAt = time.Now().UTC()
	}
	return database.RunInTenantTx(ctx, r.pilotPool, member.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).AddOwnerGroupMember(ctx, ownerdb.AddOwnerGroupMemberParams{
				ID:             pgconv.IDToPgUUID(member.ID),
				GroupID:        pgconv.IDToPgUUID(member.GroupID),
				OwnerID:        pgconv.IDToPgUUID(member.OwnerID),
				TenantID:       pgconv.IDToPgUUID(member.TenantID),
				MembershipType: string(member.MembershipType),
				AddedBy:        pgconv.IDOrNull(member.AddedBy),
				AddedAt:        pgconv.PgTimestamptz(member.AddedAt),
			}); err != nil {
				return fmt.Errorf("add owner_group member (sqlc): %w", err)
			}
			return nil
		})
}

// RemoveMember removes an owner from a group.
func (r *OwnerGroupRepository) RemoveMember(ctx context.Context, groupID, ownerID domain.ID) error {
	return database.RunInTenantTx(ctx, r.pilotPool, r.tenantCtx(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).RemoveOwnerGroupMember(ctx, ownerdb.RemoveOwnerGroupMemberParams{
				GroupID: pgconv.IDToPgUUID(groupID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
		})
}

// GetMembers returns a group's members enriched with owner display fields.
func (r *OwnerGroupRepository) GetMembers(ctx context.Context, groupID domain.ID) ([]ownerDomain.OwnerGroupMember, error) {
	var members []ownerDomain.OwnerGroupMember
	err := database.RunInTenantTx(ctx, r.pilotPool, r.tenantCtx(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).ListOwnerGroupMembers(ctx, pgconv.IDToPgUUID(groupID))
			if e != nil {
				return e
			}
			for _, row := range rows {
				m := ownerDomain.OwnerGroupMember{
					ID:             pgconv.PgUUIDToID(row.ID),
					GroupID:        pgconv.PgUUIDToID(row.GroupID),
					OwnerID:        pgconv.PgUUIDToID(row.OwnerID),
					TenantID:       pgconv.PgUUIDToID(row.TenantID),
					MembershipType: ownerDomain.MembershipType(row.MembershipType),
					AddedBy:        pgconv.PgUUIDToID(row.AddedBy),
					AddedAt:        pgconv.TimeFromTz(row.AddedAt),
					OwnerEmail:     row.Email,
					OwnerType:      row.OwnerType,
				}
				if row.CompanyName != "" {
					m.OwnerName = row.CompanyName
				} else {
					m.OwnerName = row.FirstName + " " + row.LastName
				}
				members = append(members, m)
			}
			ids := make([]string, 0, len(members))
			for _, m := range members {
				ids = append(ids, m.OwnerID.String())
			}
			sal := readSalutations(ctx, tx, ownerSalutationSQL, ids)
			for i := range members {
				members[i].OwnerSalutation = sal[members[i].OwnerID.String()]
			}
			return nil
		})
	return members, err
}

// GetGroupsByOwner returns the active groups an owner belongs to (non-excluded).
func (r *OwnerGroupRepository) GetGroupsByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.OwnerGroup, error) {
	var groups []ownerDomain.OwnerGroup
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).ListOwnerGroupsByOwner(ctx, ownerdb.ListOwnerGroupsByOwnerParams{
				TenantID: pgconv.IDToPgUUID(tenantID),
				OwnerID:  pgconv.IDToPgUUID(ownerID),
				Status:   string(ownerDomain.OwnerGroupStatusActive),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				groups = append(groups, *groupFromRow(ownerdb.GetOwnerGroupByIDRow(row)))
			}
			return nil
		})
	return groups, err
}

// ---- List: dynamic (filters + pagination + whitelisted sort) → hand-pgx ----

// groupSelect is the owner_groups column list + a correlated member-count.
const groupSelect = `
	g.id, g.tenant_id, g.name, COALESCE(g.description,''), g.group_type, g.status,
	g.rules, COALESCE(g.is_system,false), g.created_by, g.updated_by,
	g.created_at, g.updated_at, COALESCE(g.version,0),
	(SELECT COUNT(*) FROM owner.owner_group_members m
	   WHERE m.group_id = g.id AND m.membership_type <> 'excluded') AS member_count`

func scanGroup(row pgx.Row) (*ownerDomain.OwnerGroup, error) {
	var (
		g         ownerDomain.OwnerGroup
		groupType string
		status    string
		createdBy *string
		updatedBy *string
	)
	if err := row.Scan(
		&g.ID, &g.TenantID, &g.Name, &g.Description, &groupType, &status,
		&g.Rules, &g.IsSystem, &createdBy, &updatedBy,
		&g.CreatedAt, &g.UpdatedAt, &g.Version, &g.MemberCount,
	); err != nil {
		return nil, err
	}
	g.GroupType = ownerDomain.OwnerGroupType(groupType)
	g.Status = ownerDomain.OwnerGroupStatus(status)
	g.CreatedBy = parseIDOrZero(createdBy)
	g.UpdatedBy = parseIDOrZero(updatedBy)
	return &g, nil
}

func parseIDOrZero(s *string) domain.ID {
	if s == nil || *s == "" {
		return domain.ID{}
	}
	if id, err := domain.ParseID(*s); err == nil {
		return id
	}
	return domain.ID{}
}

var groupSortColumns = map[string]string{
	"name": "name", "created_at": "created_at", "updated_at": "updated_at",
	"group_type": "group_type", "status": "status",
}

// List returns paginated owner groups for a tenant (dynamic filters — hand-pgx).
func (r *OwnerGroupRepository) List(ctx context.Context, tenantID domain.ID, filters ownerDomain.OwnerGroupFilters) (*ownerDomain.PaginatedOwnerGroups, error) {
	where := "g.tenant_id = $1"
	args := []interface{}{tenantID.String()}
	add := func(cond string, val interface{}) {
		args = append(args, val)
		where += fmt.Sprintf(" AND %s $%d", cond, len(args))
	}
	if filters.Search != "" {
		args = append(args, filters.Search)
		where += " AND " + searchsql.AnyContains([]string{"g.name", "g.description"}, fmt.Sprintf("$%d", len(args)))
	}
	if filters.GroupType != "" {
		add("g.group_type =", string(filters.GroupType))
	}
	if filters.Status != "" {
		add("g.status =", string(filters.Status))
	} else {
		add("g.status =", string(ownerDomain.OwnerGroupStatusActive))
	}

	sortCol, ok := groupSortColumns[filters.SortBy]
	if !ok {
		sortCol = "name"
	}
	sortDir := "ASC"
	if filters.SortOrder == "desc" || filters.SortOrder == "DESC" {
		sortDir = "DESC"
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	out := &ownerDomain.PaginatedOwnerGroups{Page: page, Limit: limit}
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM owner.owner_groups g WHERE `+where, args...).Scan(&out.Total); err != nil {
				return err
			}
			q := fmt.Sprintf(`SELECT %s FROM owner.owner_groups g WHERE %s ORDER BY g.%s %s LIMIT $%d OFFSET $%d`,
				groupSelect, where, sortCol, sortDir, len(args)+1, len(args)+2)
			rows, err := tx.Query(ctx, q, append(args, limit, offset)...)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				g, err := scanGroup(rows)
				if err != nil {
					return err
				}
				out.Groups = append(out.Groups, *g)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	out.TotalPages = int(math.Ceil(float64(out.Total) / float64(limit)))
	out.HasNext = page < out.TotalPages
	out.HasPrevious = page > 1
	return out, nil
}
