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

// TenantMembershipRepositoryImpl is the sqlc-on-pgx implementation.
// identity.tenant_memberships is FORCE row-level security; tenant-scoped
// methods run inside runInTenantTx via usersqlc.NewQuerier(tx). FindActiveByEmail
// is a pre-tenant-context cross-tenant login lookup: it resolves refs via the
// identity.find_user_memberships_by_email SECURITY DEFINER function (system
// tx, raw pgx — sqlc cannot type its RETURNS TABLE(...) shape), then fetches each
// full record in its OWN per-tenant tx (correct under NOBYPASSRLS — each query is
// scoped to that tenant).
type TenantMembershipRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewTenantMembershipRepository creates a sqlc-on-pgx tenant membership repository.
func NewTenantMembershipRepository(pool *pgxpool.Pool) userDomain.TenantMembershipRepository {
	return &TenantMembershipRepositoryImpl{pool: pool}
}

func membershipRowToDomain(m userdb.IdentityTenantMembership) *userDomain.TenantMembership {
	return &userDomain.TenantMembership{
		ID:                pgUUIDToID(m.ID),
		UserID:            pgUUIDToID(m.UserID),
		TenantID:          pgUUIDToID(m.TenantID),
		RoleID:            pgUUIDToIDPtr(m.RoleID),
		Status:            m.Status,
		PreferredLanguage: pgTextVal(m.PreferredLanguage),
		JoinedAt:          timeFromPg(m.JoinedAt),
		InvitedBy:         pgUUIDToIDPtr(m.InvitedBy),
		CreatedAt:         timeFromPg(m.CreatedAt),
		UpdatedAt:         timeFromPg(m.UpdatedAt),
	}
}

func membershipCreateParams(m *userDomain.TenantMembership) userdb.CreateTenantMembershipParams {
	joinedAt := m.JoinedAt
	if joinedAt.IsZero() {
		joinedAt = time.Now().UTC()
	}
	createdAt := m.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := m.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	status := m.Status
	if status == "" {
		status = "active"
	}
	lang := m.PreferredLanguage
	if lang == "" {
		lang = "fr"
	}
	return userdb.CreateTenantMembershipParams{
		ID:                idToPgUUID(m.ID),
		UserID:            idToPgUUID(m.UserID),
		TenantID:          idToPgUUID(m.TenantID),
		RoleID:            idPtrToPgUUID(m.RoleID),
		Status:            status,
		PreferredLanguage: pgText(lang),
		JoinedAt:          pgTimestamptz(joinedAt),
		InvitedBy:         idPtrToPgUUID(m.InvitedBy),
		CreatedAt:         pgTimestamptz(createdAt),
		UpdatedAt:         pgTimestamptz(updatedAt),
	}
}

func (r *TenantMembershipRepositoryImpl) Create(ctx context.Context, membership *userDomain.TenantMembership) error {
	if membership == nil {
		return fmt.Errorf("membership cannot be nil")
	}
	params := membershipCreateParams(membership)
	err := runInTenantTx(ctx, r.pool, membership.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateTenantMembership(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create tenant membership: %w", err)
	}
	return nil
}

func (r *TenantMembershipRepositoryImpl) FindByUserID(ctx context.Context, userID domain.ID) ([]*userDomain.TenantMembership, error) {
	var out []*userDomain.TenantMembership
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindMembershipsByUserID(ctx, idToPgUUID(userID))
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, membershipRowToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find memberships by user_id: %w", err)
	}
	return out, nil
}

func (r *TenantMembershipRepositoryImpl) FindByUserAndTenant(ctx context.Context, userID, tenantID domain.ID) (*userDomain.TenantMembership, error) {
	var out *userDomain.TenantMembership
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindMembershipByUserAndTenant(ctx, userdb.FindMembershipByUserAndTenantParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			out = membershipRowToDomain(rows[0])
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find membership by user and tenant: %w", err)
	}
	if out == nil {
		return nil, domain.ErrNotFound
	}
	return out, nil
}

// FindActiveByEmail resolves refs via the SECURITY DEFINER function (bypasses RLS,
// safe pre-tenant-context), then fetches each full active membership scoped to its
// own tenant tx. The function's RETURNS TABLE(...) shape is untypable by sqlc, so
// the ref read uses raw pgx; the per-tenant fetch uses the sqlc querier.
func (r *TenantMembershipRepositoryImpl) FindActiveByEmail(ctx context.Context, email string) ([]*userDomain.TenantMembership, error) {
	type ref struct {
		UserID   pgtype.UUID
		TenantID pgtype.UUID
	}
	var refs []ref
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT user_id, tenant_id FROM identity.find_user_memberships_by_email($1)", email)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var rf ref
			if e := rows.Scan(&rf.UserID, &rf.TenantID); e != nil {
				return e
			}
			refs = append(refs, rf)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to look up memberships by email: %w", err)
	}
	if len(refs) == 0 {
		return []*userDomain.TenantMembership{}, nil
	}

	out := make([]*userDomain.TenantMembership, 0, len(refs))
	for _, rf := range refs {
		tenantID := pgUUIDToID(rf.TenantID)
		e := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
			rows, qe := usersqlc.NewQuerier(tx).FindActiveMembershipsByUserAndTenant(ctx, userdb.FindActiveMembershipsByUserAndTenantParams{
				UserID:   rf.UserID,
				TenantID: rf.TenantID,
				Status:   string(userDomain.MembershipStatusActive),
			})
			if qe != nil {
				return qe
			}
			for _, row := range rows {
				out = append(out, membershipRowToDomain(row))
			}
			return nil
		})
		if e != nil {
			return nil, fmt.Errorf("failed to fetch full membership records: %w", e)
		}
	}
	return out, nil
}

func (r *TenantMembershipRepositoryImpl) UpdateStatus(ctx context.Context, id domain.ID, status string) error {
	var affected int64
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).UpdateMembershipStatus(ctx, userdb.UpdateMembershipStatusParams{
			Status: status,
			ID:     idToPgUUID(id),
		})
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update membership status: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
