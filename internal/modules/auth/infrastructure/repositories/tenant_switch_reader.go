package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/interfaces"
	"maagi/internal/shared/domain"
)

// TenantSwitchReader implements interfaces.TenantSwitchReader on the superuser
// pgx pool (GORM-exit Phase 2b), running the RLS-bypassing SECURITY DEFINER
// functions the tenant-switching flow needs. RunInSuperTx issues neither SET
// ROLE nor a tenant GUC, so these cross-tenant lookups see every row (the
// functions are SECURITY DEFINER regardless) — replacing the retired GORM
// fresh-session (NewDB) RLS-bypass trick.
type TenantSwitchReader struct {
	pool *pgxpool.Pool
}

// NewTenantSwitchReader builds the reader over the superuser pgx pool used in
// bootstrap for RLS-bypassing lookups.
func NewTenantSwitchReader(pool *pgxpool.Pool) *TenantSwitchReader {
	return &TenantSwitchReader{pool: pool}
}

// LookupTenantByID resolves a tenant via tenant.lookup_tenant_by_id. Returns
// (nil, nil) when the function reports no active tenant (empty name).
func (r *TenantSwitchReader) LookupTenantByID(ctx context.Context, id domain.ID) (*interfaces.TenantSwitchTenantInfo, error) {
	var out *interfaces.TenantSwitchTenantInfo
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		var (
			tid                        pgtype.UUID
			name, agencyType, status   pgtype.Text
		)
		e := tx.QueryRow(ctx, "SELECT id, name, agency_type, status FROM tenant.lookup_tenant_by_id($1)", idToPgUUID(id)).
			Scan(&tid, &name, &agencyType, &status)
		if e != nil {
			if e == pgx.ErrNoRows {
				return nil // not found
			}
			return e
		}
		if !name.Valid || name.String == "" {
			return nil // not found
		}
		out = &interfaces.TenantSwitchTenantInfo{
			ID:         pgUUIDToID(tid),
			Name:       name.String,
			AgencyType: pgTextVal(agencyType),
			Status:     pgTextVal(status),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindUserTenantIDsByEmail returns the duplicate-user-record tenant rows for an email.
func (r *TenantSwitchReader) FindUserTenantIDsByEmail(ctx context.Context, email string) ([]interfaces.TenantSwitchUserTenant, error) {
	var out []interfaces.TenantSwitchUserTenant
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT user_id, tenant_id, primary_role_id, status FROM identity.find_user_tenant_ids_by_email($1)", email)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var uid, tid, primary pgtype.UUID
			var status pgtype.Text
			if e := rows.Scan(&uid, &tid, &primary, &status); e != nil {
				return e
			}
			out = append(out, interfaces.TenantSwitchUserTenant{
				UserID:        pgUUIDToID(uid),
				TenantID:      pgUUIDToID(tid),
				PrimaryRoleID: pgUUIDToIDPtr(primary),
				Status:        pgTextVal(status),
			})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindUserMembershipsByEmail returns the tenant-membership rows for an email.
func (r *TenantSwitchReader) FindUserMembershipsByEmail(ctx context.Context, email string) ([]interfaces.TenantSwitchMembership, error) {
	var out []interfaces.TenantSwitchMembership
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT user_id, tenant_id, role_id, membership_status FROM identity.find_user_memberships_by_email($1)", email)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var uid, tid, roleID pgtype.UUID
			var status pgtype.Text
			if e := rows.Scan(&uid, &tid, &roleID, &status); e != nil {
				return e
			}
			out = append(out, interfaces.TenantSwitchMembership{
				UserID:   pgUUIDToID(uid),
				TenantID: pgUUIDToID(tid),
				RoleID:   pgUUIDToIDPtr(roleID),
				Status:   pgTextVal(status),
			})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindUserAuthContext returns the denormalized auth context rows for a user.
func (r *TenantSwitchReader) FindUserAuthContext(ctx context.Context, userID domain.ID) ([]interfaces.TenantSwitchAuthContextRow, error) {
	const q = `SELECT user_id, tenant_id, email, first_name, last_name, status,
	                  primary_role_id, role_id, role_name, role_slug, role_ui_profile,
	                  role_category, role_org_level, perm_id, perm_slug, perm_category
	           FROM identity.find_user_auth_context($1)`
	var out []interfaces.TenantSwitchAuthContextRow
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, q, idToPgUUID(userID))
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var (
				uid, tid, primaryRole, roleID, permID    pgtype.UUID
				email, firstName, lastName, status       pgtype.Text
				roleName, roleSlug, roleUI, roleCategory pgtype.Text
				permSlug, permCategory                   pgtype.Text
				roleOrgLevel                             pgtype.Int4
			)
			if e := rows.Scan(&uid, &tid, &email, &firstName, &lastName, &status,
				&primaryRole, &roleID, &roleName, &roleSlug, &roleUI,
				&roleCategory, &roleOrgLevel, &permID, &permSlug, &permCategory); e != nil {
				return e
			}
			out = append(out, interfaces.TenantSwitchAuthContextRow{
				UserID:        pgUUIDToID(uid),
				TenantID:      pgUUIDToID(tid),
				Email:         pgTextVal(email),
				FirstName:     pgTextVal(firstName),
				LastName:      pgTextVal(lastName),
				Status:        pgTextVal(status),
				PrimaryRoleID: pgUUIDToIDPtr(primaryRole),
				RoleID:        pgUUIDToIDPtr(roleID),
				RoleName:      textPtr(roleName),
				RoleSlug:      textPtr(roleSlug),
				RoleUIProfile: textPtr(roleUI),
				RoleCategory:  textPtr(roleCategory),
				RoleOrgLevel:  intPtr(roleOrgLevel),
				PermID:        pgUUIDToIDPtr(permID),
				PermSlug:      textPtr(permSlug),
				PermCategory:  textPtr(permCategory),
			})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// LookupRoleWithPermissions returns a role and its permissions by role ID.
func (r *TenantSwitchReader) LookupRoleWithPermissions(ctx context.Context, roleID domain.ID) ([]interfaces.TenantSwitchRolePermissionRow, error) {
	const q = `SELECT role_id, role_name, role_slug, role_ui_profile, role_category, role_org_level, perm_slug
	           FROM identity.lookup_role_with_permissions($1)`
	var out []interfaces.TenantSwitchRolePermissionRow
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, q, roleID.String())
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var (
				rid                                    pgtype.UUID
				roleName, roleSlug, roleUI, roleCat    pgtype.Text
				permSlug                               pgtype.Text
				orgLevel                               pgtype.Int4
			)
			if e := rows.Scan(&rid, &roleName, &roleSlug, &roleUI, &roleCat, &orgLevel, &permSlug); e != nil {
				return e
			}
			out = append(out, interfaces.TenantSwitchRolePermissionRow{
				RoleID:    pgUUIDToID(rid),
				RoleName:  pgTextVal(roleName),
				RoleSlug:  pgTextVal(roleSlug),
				UIProfile: pgTextVal(roleUI),
				Category:  pgTextVal(roleCat),
				OrgLevel:  pgInt4Val(orgLevel),
				PermSlug:  pgTextVal(permSlug),
			})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// --- nullable helpers (pointer fields on the interface row structs) ---

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func intPtr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}
