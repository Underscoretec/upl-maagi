package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedRepos "maagi/internal/shared/repositories"
)

// UserRepositoryImpl implements the shared UserRepository interface on sqlc/pgx
// over the pilot pool. identity.users is FORCE row-level security, so
// tenant reads/writes run inside runInTenantTx (enlist-or-open). Roles are loaded
// via the user_roles M2M (Preload parity), each with its permissions. The
// cross-tenant login lookups (FindByEmailGlobal/FindAllByEmail) run before tenant
// context exists, so they resolve refs via the find_user_tenant_ids_by_email
// SECURITY DEFINER function (RLS-bypass) and then fetch each full user scoped to
// its own tenant tx — mirroring TenantMembershipRepository.FindActiveByEmail.
type UserRepositoryImpl struct {
	pool *pgxpool.Pool
	// bypass selects the RLS-bypass wiring used by the AUTH module (GORM-exit
	// Phase 2). When true, every read and write runs on the superuser pool via
	// database.RunInSuperTx (no SET ROLE, no tenant GUC → bypasses RLS exactly like
	// the retired GORM SuperDB), reads always hydrate PrimaryRole, and the
	// cross-tenant email lookups run as direct all-status queries. This serves
	// auth's pre-auth / tenant-less reads (login, refresh, discovery, passkey, OTP,
	// password-reset) that app_user cannot. Default (false) is the RLS-subject
	// user-module behavior over the pilot pool — unchanged.
	bypass bool
}

// NewUserRepository creates a new sqlc-backed user repository (RLS-subject,
// tenant-scoped — the user module's own wiring over the pilot pool).
func NewUserRepository(pool *pgxpool.Pool) sharedRepos.UserRepository {
	return &UserRepositoryImpl{pool: pool}
}

// NewSuperUserRepository returns a user repository bound to the SUPERUSER pool
// that bypasses RLS on every read/write (see UserRepositoryImpl.bypass). Used by
// the auth module for pre-auth / tenant-less flows; do NOT use for tenant-scoped
// request handling.
func NewSuperUserRepository(pool *pgxpool.Pool) sharedRepos.UserRepository {
	return &UserRepositoryImpl{pool: pool, bypass: true}
}

// read runs fn tenant-scoped when a tenant is present, else in a system tx
// (mirrors the retired ambient-connection behavior). In bypass mode it runs on
// the superuser pool with RLS disabled, ignoring the tenant argument.
func (r *UserRepositoryImpl) read(ctx context.Context, tenant string, fn func(context.Context, pgx.Tx) error) error {
	if r.bypass {
		return database.RunInSuperTx(ctx, r.pool, fn)
	}
	if tenant == "" {
		return database.RunInSystemTx(ctx, r.pool, fn)
	}
	return runInTenantTx(ctx, r.pool, tenant, fn)
}

// write runs a write fn: bypass → superuser tx (RLS off, for auth's tenant-less
// writes like UpdateLastLoginAt during login); otherwise the tenant-scoped tx
// that enlists in the caller's unit-of-work (InTenantTx).
func (r *UserRepositoryImpl) write(ctx context.Context, tenant string, fn func(context.Context, pgx.Tx) error) error {
	if r.bypass {
		return database.RunInSuperTx(ctx, r.pool, fn)
	}
	return runInTenantTx(ctx, r.pool, tenant, fn)
}

// hydrate loads a user's roles (each with permissions); when withPrimary is true
// it also loads the primary role (matching the GORM Preload sets).
func hydrateUser(ctx context.Context, q *userdb.Queries, user *userDomain.User, withPrimary bool) error {
	roleRows, err := q.ListRolesByUserID(ctx, idToPgUUID(user.ID))
	if err != nil {
		return err
	}
	roles := make([]userDomain.Role, 0, len(roleRows))
	for i := range roleRows {
		role, e := roleWithPermissions(ctx, q, roleRows[i])
		if e != nil {
			return e
		}
		roles = append(roles, *role)
	}
	user.Roles = roles

	if withPrimary && user.PrimaryRoleID != nil {
		primaryRows, e := q.GetRoleByID(ctx, idToPgUUID(*user.PrimaryRoleID))
		if e != nil {
			return e
		}
		if len(primaryRows) > 0 {
			pr, e := roleWithPermissions(ctx, q, primaryRows[0])
			if e != nil {
				return e
			}
			user.PrimaryRole = pr
		}
	}
	return nil
}

func (r *UserRepositoryImpl) findOne(ctx context.Context, tenant string, withPrimary bool, fn func(*userdb.Queries) ([]userdb.IdentityUser, error)) (*userDomain.User, error) {
	var out *userDomain.User
	err := r.read(ctx, tenant, func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		rows, e := fn(q)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		user, e := userRowToDomain(rows[0])
		if e != nil {
			return e
		}
		if e := hydrateUser(ctx, q, user, withPrimary || r.bypass); e != nil {
			return e
		}
		out = user
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	if out == nil {
		return nil, domain.ErrNotFound
	}
	return out, nil
}

func (r *UserRepositoryImpl) findMany(ctx context.Context, tenant string, withPrimary bool, fn func(*userdb.Queries) ([]userdb.IdentityUser, error)) ([]*userDomain.User, error) {
	var out []*userDomain.User
	err := r.read(ctx, tenant, func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		rows, e := fn(q)
		if e != nil {
			return e
		}
		out = make([]*userDomain.User, 0, len(rows))
		for i := range rows {
			user, e := userRowToDomain(rows[i])
			if e != nil {
				return e
			}
			if e := hydrateUser(ctx, q, user, withPrimary || r.bypass); e != nil {
				return e
			}
			out = append(out, user)
		}
		return nil
	})
	return out, err
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	return r.findOne(ctx, database.TenantFromContext(ctx), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.GetUserByID(ctx, idToPgUUID(id))
	})
}

func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	return r.findOne(ctx, tenantID.String(), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.GetUserByEmailTenant(ctx, userdb.GetUserByEmailTenantParams{Email: email.String(), TenantID: idToPgUUID(tenantID)})
	})
}

// FindByEmailGlobal resolves the user cross-tenant (pre-tenant-context login):
// the SECURITY DEFINER function yields the (user_id, tenant_id) refs, then the
// full user is fetched scoped to its own tenant tx.
func (r *UserRepositoryImpl) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	// Bypass mode (auth): RLS is off, so query directly across all tenants — ALL
	// statuses, matching the retired auth SuperDB `WHERE email = ?` (the SECURITY
	// DEFINER refs path filters status='active', which auth must not).
	if r.bypass {
		return r.findOne(ctx, "", false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
			return q.GetUserByEmailGlobal(ctx, email.String())
		})
	}
	refs, err := r.emailRefs(ctx, email.String(), false)
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, domain.ErrNotFound
	}
	ref := refs[0]
	return r.findOne(ctx, ref.tenantID.String(), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.GetUserByID(ctx, idToPgUUID(ref.userID))
	})
}

// FindAllByEmail returns all ACTIVE users for an email across tenants (login /
// tenant-discovery), each hydrated with roles + primary role (GORM Preload set).
func (r *UserRepositoryImpl) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	// Bypass mode (auth): RLS off → one direct all-tenant, all-status query,
	// hydrated with roles + primary role (findMany forces withPrimary in bypass).
	// Preserves the retired auth SuperDB behavior (no active-only filter).
	if r.bypass {
		return r.findMany(ctx, "", true, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
			return q.ListUsersByEmail(ctx, email.String())
		})
	}
	refs, err := r.emailRefs(ctx, email.String(), true)
	if err != nil {
		return nil, err
	}
	out := make([]*userDomain.User, 0, len(refs))
	for _, ref := range refs {
		u, e := r.findOne(ctx, ref.tenantID.String(), true, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
			return q.GetUserByID(ctx, idToPgUUID(ref.userID))
		})
		if e != nil {
			if e == domain.ErrNotFound {
				continue
			}
			return nil, e
		}
		out = append(out, u)
	}
	return out, nil
}

type emailRef struct {
	userID   domain.ID
	tenantID domain.ID
}

// emailRefs calls the find_user_tenant_ids_by_email SECURITY DEFINER function
// (RLS-bypass, safe pre-tenant-context). Its RETURNS TABLE(...) shape is
// untypable by sqlc, so it reads with raw pgx inside a system tx. When
// activeOnly is set, only status='active' refs are returned (FindAllByEmail).
func (r *UserRepositoryImpl) emailRefs(ctx context.Context, email string, activeOnly bool) ([]emailRef, error) {
	var refs []emailRef
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT user_id, tenant_id, status FROM identity.find_user_tenant_ids_by_email($1)", email)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var uid, tid pgtype.UUID
			var status pgtype.Text
			if e := rows.Scan(&uid, &tid, &status); e != nil {
				return e
			}
			if activeOnly && status.String != string(userDomain.UserStatusActive) {
				continue
			}
			refs = append(refs, emailRef{userID: pgUUIDToID(uid), tenantID: pgUUIDToID(tid)})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to look up users by email: %w", err)
	}
	return refs, nil
}

func (r *UserRepositoryImpl) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	return r.findMany(ctx, tenantID.String(), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.ListUsersByTenant(ctx, idToPgUUID(tenantID))
	})
}

func (r *UserRepositoryImpl) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	return r.findMany(ctx, database.TenantFromContext(ctx), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.ListUsers(ctx, userdb.ListUsersParams{Limit: int32(limit), Offset: int32(offset)})
	})
}

func (r *UserRepositoryImpl) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	return r.findMany(ctx, database.TenantFromContext(ctx), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.ListActiveUsersByRoleSlug(ctx, roleSlug)
	})
}

func (r *UserRepositoryImpl) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	if len(ids) == 0 {
		return []*userDomain.User{}, nil
	}
	return r.findMany(ctx, database.TenantFromContext(ctx), false, func(q *userdb.Queries) ([]userdb.IdentityUser, error) {
		return q.ListUsersByIDs(ctx, idsToPgUUIDs(ids))
	})
}

func (r *UserRepositoryImpl) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.read(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).CountUsers(ctx)
		count = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

// CountAgencyStaff counts the tenant's agency-staff seats (users with an
// agency-category role, excluding the agency owner) for the plan "users" quota.
// Tenant-explicit (binds the RLS tx to tenantID, not the ambient ctx tenant).
func (r *UserRepositoryImpl) CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error) {
	var count int64
	err := r.read(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).CountAgencyStaffUsers(ctx)
		count = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count agency staff: %w", err)
	}
	return count, nil
}

// Create creates a new user. runInTenantTx enlists in the caller's tx (e.g. a
// tx-writer's provisioning tx) when present, else opens a fresh tenant tx.
func (r *UserRepositoryImpl) Create(ctx context.Context, user *userDomain.User) error {
	return r.write(ctx, r.writeTenant(ctx, user), func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		params, e := userCreateParams(user)
		if e != nil {
			return e
		}
		if e = q.CreateUser(ctx, params); e != nil {
			return e
		}
		// Persist role memberships in the same tx. A user created with a primary
		// role / Roles but no user_roles row resolves to NO permissions (authz
		// maps user→roles via user_roles), which drops the user to the renter
		// fallback — the root cause of the finance_manager access bug. AddUserRole
		// is idempotent (ON CONFLICT DO NOTHING), so this is safe alongside any
		// caller that also calls AddRole, and the primary role is included even
		// when it isn't present in Roles.
		seen := make(map[string]struct{})
		persist := func(roleID domain.ID) error {
			s := roleID.String()
			if s == "" || s == "00000000-0000-0000-0000-000000000000" {
				return nil
			}
			if _, dup := seen[s]; dup {
				return nil
			}
			seen[s] = struct{}{}
			return q.AddUserRole(ctx, userdb.AddUserRoleParams{
				UserID: idToPgUUID(user.ID),
				RoleID: idToPgUUID(roleID),
			})
		}
		for i := range user.Roles {
			if e = persist(user.Roles[i].ID); e != nil {
				return e
			}
		}
		if user.PrimaryRoleID != nil {
			if e = persist(*user.PrimaryRoleID); e != nil {
				return e
			}
		}
		return nil
	})
}

// Update saves the user's columns (role associations are managed separately),
// mirroring the GORM Save with Omit("Roles","PrimaryRole").
func (r *UserRepositoryImpl) Update(ctx context.Context, user *userDomain.User) error {
	return r.write(ctx, r.writeTenant(ctx, user), func(ctx context.Context, tx pgx.Tx) error {
		params, e := userUpdateParams(user)
		if e != nil {
			return e
		}
		_, e = usersqlc.NewQuerier(tx).UpdateUser(ctx, params)
		return e
	})
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	return r.write(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := usersqlc.NewQuerier(tx).DeleteUser(ctx, idToPgUUID(id))
		return e
	})
}

func (r *UserRepositoryImpl) AddRole(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	return r.write(ctx, r.writeTenant(ctx, user), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).AddUserRole(ctx, userdb.AddUserRoleParams{
			UserID: idToPgUUID(user.ID),
			RoleID: idToPgUUID(role.ID),
		})
	})
}

func (r *UserRepositoryImpl) RemoveRoleAssociation(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	return r.write(ctx, r.writeTenant(ctx, user), func(ctx context.Context, tx pgx.Tx) error {
		_, e := usersqlc.NewQuerier(tx).RemoveUserRole(ctx, userdb.RemoveUserRoleParams{
			UserID: idToPgUUID(user.ID),
			RoleID: idToPgUUID(role.ID),
		})
		return e
	})
}

func (r *UserRepositoryImpl) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error {
	err := r.write(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := usersqlc.NewQuerier(tx).UpdateUserLastLogin(ctx, idToPgUUID(userID))
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update last login time: %w", err)
	}
	return nil
}

func (r *UserRepositoryImpl) writeTenant(ctx context.Context, user *userDomain.User) string {
	if user != nil && !user.TenantID.IsEmpty() {
		return user.TenantID.String()
	}
	return database.TenantFromContext(ctx)
}

// --- mappers ----------------------------------------------------------------

func userRowToDomain(row userdb.IdentityUser) (*userDomain.User, error) {
	email, err := domain.NewEmail(row.Email)
	if err != nil {
		return nil, fmt.Errorf("email: %w", err)
	}
	user := &userDomain.User{
		Email:             email,
		PasswordHash:      row.PasswordHash,
		FirstName:         pgTextVal(row.FirstName),
		LastName:          pgTextVal(row.LastName),
		Status:            userDomain.UserStatus(pgTextVal(row.Status)),
		LastLoginAt:       timePtrFromTz(row.LastLoginAt),
		EmailVerifiedAt:   timePtrFromTz(row.EmailVerifiedAt),
		PrimaryRoleID:     pgUUIDToIDPtr(row.PrimaryRoleID),
		DepartmentID:      pgUUIDToIDPtr(row.DepartmentID),
		PreferredLanguage: pgTextVal(row.PreferredLanguage),
		Roles:             make([]userDomain.Role, 0),
	}
	if phoneStr := pgTextVal(row.Phone); phoneStr != "" {
		if phone, e := domain.NewPhone(phoneStr); e == nil {
			user.Phone = phone
		}
	}
	user.ID = pgUUIDToID(row.ID)
	user.TenantID = pgUUIDToID(row.TenantID)
	user.Version = pgInt4Val(row.Version)
	user.CreatedAt = timeFromPg(row.CreatedAt)
	user.UpdatedAt = timeFromPg(row.UpdatedAt)
	user.CreatedBy = pgUUIDToID(row.CreatedBy)
	user.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if err := unmarshalJSON(row.Metadata, &user.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return user, nil
}

func userCreateParams(user *userDomain.User) (userdb.CreateUserParams, error) {
	metadata, err := marshalJSON(user.Metadata)
	if err != nil {
		return userdb.CreateUserParams{}, fmt.Errorf("metadata: %w", err)
	}
	return userdb.CreateUserParams{
		ID:                idToPgUUID(user.ID),
		TenantID:          idToPgUUID(user.TenantID),
		Email:             user.Email.String(),
		PasswordHash:      user.PasswordHash,
		FirstName:         pgText(user.FirstName),
		LastName:          pgText(user.LastName),
		Phone:             pgTextPtrEmpty(user.Phone.String()),
		Status:            pgText(string(user.Status)),
		LastLoginAt:       pgTimestamptzPtr(user.LastLoginAt),
		EmailVerifiedAt:   pgTimestamptzPtr(user.EmailVerifiedAt),
		PreferredLanguage: pgText(user.PreferredLanguage),
		Metadata:          metadata,
		Version:           pgInt4(user.Version),
		CreatedAt:         pgTimestamptz(user.CreatedAt),
		UpdatedAt:         pgTimestamptz(user.UpdatedAt),
		CreatedBy:         idOrNull(user.CreatedBy),
		UpdatedBy:         idOrNull(user.UpdatedBy),
		PrimaryRoleID:     idPtrToPgUUID(user.PrimaryRoleID),
		DepartmentID:      idPtrToPgUUID(user.DepartmentID),
	}, nil
}

func userUpdateParams(user *userDomain.User) (userdb.UpdateUserParams, error) {
	metadata, err := marshalJSON(user.Metadata)
	if err != nil {
		return userdb.UpdateUserParams{}, fmt.Errorf("metadata: %w", err)
	}
	return userdb.UpdateUserParams{
		ID:                idToPgUUID(user.ID),
		Email:             user.Email.String(),
		PasswordHash:      user.PasswordHash,
		FirstName:         pgText(user.FirstName),
		LastName:          pgText(user.LastName),
		Phone:             pgTextPtrEmpty(user.Phone.String()),
		Status:            pgText(string(user.Status)),
		LastLoginAt:       pgTimestamptzPtr(user.LastLoginAt),
		EmailVerifiedAt:   pgTimestamptzPtr(user.EmailVerifiedAt),
		PreferredLanguage: pgText(user.PreferredLanguage),
		Metadata:          metadata,
		Version:           pgInt4(user.Version),
		UpdatedAt:         pgTimestamptz(user.UpdatedAt),
		UpdatedBy:         idOrNull(user.UpdatedBy),
		PrimaryRoleID:     idPtrToPgUUID(user.PrimaryRoleID),
		DepartmentID:      idPtrToPgUUID(user.DepartmentID),
	}, nil
}
