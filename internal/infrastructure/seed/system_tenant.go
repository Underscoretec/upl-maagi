package seed

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
)

// systemTenantFile holds the MAAGI System Administration tenant: the system
// organization, its tenant-scoped permissions, the system users (sysadmin +
// the locked service account), the system roles + their permissions, and the
// sysadmin's role assignment + membership.
//
// Everything here is seed-once (identity/tenant data must never be clobbered by
// a deploy). The file carries NO password hashes — the seeder derives the
// sysadmin credential at seed time (see below). Depends on the global permission
// catalog (role_permissions reference global permission slugs) — SeedAll seeds
// permissions first.
const systemTenantFile = "system_tenant.json"

// lockedPasswordHash is an intentionally-unusable hash (the Unix "!"/"*"
// convention): bcrypt never produces it, so password login is impossible until a
// real password is set via the reset flow. Matches the existing
// system@maagi.internal service account.
const lockedPasswordHash = "!"

// sysadminBootstrapPasswordEnv, when set on a FRESH environment, provides the
// initial sysadmin password (bcrypt-hashed here, account active). When unset,
// the sysadmin is seeded LOCKED + status 'pending' — a forced password reset
// before first login — so no known default credential ships to a new prod.
const sysadminBootstrapPasswordEnv = "SYSADMIN_BOOTSTRAP_PASSWORD"

type systemTenantData struct {
	Organization    systemOrgRow              `json:"organization"`
	Permissions     []systemPermissionRow     `json:"permissions"`
	Users           []systemUserRow           `json:"users"`
	Roles           []systemRoleRow           `json:"roles"`
	RolePermissions []systemRolePermissionRow `json:"role_permissions"`
	UserRoles       []systemUserRoleRow       `json:"user_roles"`
	Memberships     []systemMembershipRow     `json:"memberships"`
}

type systemOrgRow struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	PlanCode string `json:"plan_code"`
}

type systemPermissionRow struct {
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Scope       string  `json:"scope"`
	Description *string `json:"description"`
}

type systemUserRow struct {
	// ID, when set, pins the user's id (the non-login service account must be
	// domain.SystemUserID, which background processes stamp as created_by).
	ID                string  `json:"id,omitempty"`
	Email             string  `json:"email"`
	FirstName         *string `json:"first_name"`
	LastName          *string `json:"last_name"`
	Status            string  `json:"status"`
	PreferredLanguage string  `json:"preferred_language"`
	Locked            bool    `json:"locked"` // service account → locked '!' hash, status as given
}

type systemRoleRow struct {
	Slug              string          `json:"slug"`
	Name              string          `json:"name"`
	Description       *string         `json:"description"`
	Category          string          `json:"category"`
	UIProfile         string          `json:"ui_profile"`
	OrganizationLevel *int            `json:"organization_level"`
	IsSystemRole      bool            `json:"is_system_role"`
	IsCustom          bool            `json:"is_custom"`
	Department        *string         `json:"department"`
	Metadata          json.RawMessage `json:"metadata"`
}

type systemRolePermissionRow struct {
	RoleSlug       string          `json:"role_slug"`
	PermissionSlug string          `json:"permission_slug"`
	Denied         bool            `json:"denied"`
	Scope          json.RawMessage `json:"scope"`
}

type systemUserRoleRow struct {
	UserEmail string `json:"user_email"`
	RoleSlug  string `json:"role_slug"`
}

type systemMembershipRow struct {
	UserEmail         string  `json:"user_email"`
	RoleSlug          *string `json:"role_slug"`
	Status            string  `json:"status"`
	PreferredLanguage *string `json:"preferred_language"`
}

// seedSystemTenant seed-once-inserts the system tenant and everything under it.
// Returns 1 if the file was processed, 0 if absent.
func (s *ReferenceSeeder) seedSystemTenant(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, systemTenantFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping system tenant", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var d systemTenantData
	if err := json.Unmarshal(raw, &d); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if d.Organization.ID == "" {
		return 0, fmt.Errorf("%s has no organization id", path)
	}
	sysID := d.Organization.ID

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Organization (seed-once by id).
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tenant.organizations (id, tenant_id, name, slug, plan_code)
		 VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
		sysID, d.Organization.TenantID, d.Organization.Name, d.Organization.Slug, d.Organization.PlanCode); err != nil {
		return 0, fmt.Errorf("insert system organization: %w", err)
	}

	// 2. Tenant-scoped system permissions (seed-once by the globally-unique slug).
	for _, p := range d.Permissions {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO identity.permissions (name, slug, description, category, scope, tenant_id)
			 VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (slug) DO NOTHING`,
			p.Name, p.Slug, p.Description, p.Category, p.Scope, sysID); err != nil {
			return 0, fmt.Errorf("insert system permission %q: %w", p.Slug, err)
		}
	}

	// 3. Users (seed-once by (tenant_id, email)); derive the credential.
	bootstrapPwd := os.Getenv(sysadminBootstrapPasswordEnv)
	for _, u := range d.Users {
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM identity.users WHERE tenant_id=$1 AND email=$2)`, sysID, u.Email).Scan(&exists); err != nil {
			return 0, fmt.Errorf("user existence check %q: %w", u.Email, err)
		}
		if exists {
			continue
		}
		hash, status, err := deriveUserCredential(u, bootstrapPwd)
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO identity.users (id, tenant_id, email, password_hash, first_name, last_name, status, preferred_language)
			 VALUES (COALESCE(NULLIF($8, '')::uuid, public.uuid_generate_v4()),$1,$2,$3,$4,$5,$6,$7)`,
			sysID, u.Email, hash, u.FirstName, u.LastName, status, u.PreferredLanguage, u.ID); err != nil {
			return 0, fmt.Errorf("insert system user %q: %w", u.Email, err)
		}
	}

	// 4. Roles (seed-once by (tenant_id, slug)). permissions jsonb is the empty
	// denormalized list; the authoritative grants are in role_permissions below.
	for _, r := range d.Roles {
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM identity.roles WHERE tenant_id=$1 AND slug=$2)`, sysID, r.Slug).Scan(&exists); err != nil {
			return 0, fmt.Errorf("role existence check %q: %w", r.Slug, err)
		}
		if exists {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO identity.roles
			   (tenant_id, name, slug, description, category, ui_profile, organization_level, is_system_role, is_custom, department, metadata, permissions)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11::jsonb,'[]'::jsonb)`,
			sysID, r.Name, r.Slug, r.Description, r.Category, r.UIProfile, r.OrganizationLevel,
			r.IsSystemRole, r.IsCustom, r.Department, jsonOr(r.Metadata, "{}")); err != nil {
			return 0, fmt.Errorf("insert system role %q: %w", r.Slug, err)
		}
	}

	// Resolve id maps (rows may be newly inserted OR pre-existing).
	roleIDBySlug, err := scanSlugIDMap(ctx, tx, `SELECT slug, id FROM identity.roles WHERE tenant_id=$1`, sysID)
	if err != nil {
		return 0, fmt.Errorf("load system role ids: %w", err)
	}
	permIDBySlug, err := scanSlugIDMap(ctx, tx, `SELECT slug, id FROM identity.permissions`)
	if err != nil {
		return 0, fmt.Errorf("load permission ids: %w", err)
	}
	userIDByEmail, err := scanSlugIDMap(ctx, tx, `SELECT email, id FROM identity.users WHERE tenant_id=$1`, sysID)
	if err != nil {
		return 0, fmt.Errorf("load system user ids: %w", err)
	}

	// 5. Role permissions (seed-once by (role_id, permission_id)).
	for _, rp := range d.RolePermissions {
		roleID, ok := roleIDBySlug[rp.RoleSlug]
		if !ok {
			return 0, fmt.Errorf("role_permission references unknown role %q", rp.RoleSlug)
		}
		permID, ok := permIDBySlug[rp.PermissionSlug]
		if !ok {
			return 0, fmt.Errorf("role_permission references unknown permission %q (seed the permission catalog first)", rp.PermissionSlug)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO identity.role_permissions (role_id, permission_id, denied, scope)
			 VALUES ($1,$2,$3,$4::jsonb) ON CONFLICT (role_id, permission_id) DO NOTHING`,
			roleID, permID, rp.Denied, jsonOr(rp.Scope, "{}")); err != nil {
			return 0, fmt.Errorf("insert role_permission %q/%q: %w", rp.RoleSlug, rp.PermissionSlug, err)
		}
	}

	// 6. User roles (seed-once by (user_id, role_id)).
	for _, ur := range d.UserRoles {
		userID, ok := userIDByEmail[ur.UserEmail]
		if !ok {
			return 0, fmt.Errorf("user_role references unknown user %q", ur.UserEmail)
		}
		roleID, ok := roleIDBySlug[ur.RoleSlug]
		if !ok {
			return 0, fmt.Errorf("user_role references unknown role %q", ur.RoleSlug)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO identity.user_roles (user_id, role_id) VALUES ($1,$2) ON CONFLICT (user_id, role_id) DO NOTHING`,
			userID, roleID); err != nil {
			return 0, fmt.Errorf("insert user_role %q/%q: %w", ur.UserEmail, ur.RoleSlug, err)
		}
	}

	// 7. Memberships (seed-once by (user_id, tenant_id)); role_id optional.
	for _, m := range d.Memberships {
		userID, ok := userIDByEmail[m.UserEmail]
		if !ok {
			return 0, fmt.Errorf("membership references unknown user %q", m.UserEmail)
		}
		var roleID any
		if m.RoleSlug != nil {
			id, ok := roleIDBySlug[*m.RoleSlug]
			if !ok {
				return 0, fmt.Errorf("membership references unknown role %q", *m.RoleSlug)
			}
			roleID = id
		}
		lang := "fr"
		if m.PreferredLanguage != nil {
			lang = *m.PreferredLanguage
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO identity.tenant_memberships (user_id, tenant_id, role_id, status, preferred_language)
			 VALUES ($1,$2,$3,$4,$5) ON CONFLICT (user_id, tenant_id) DO NOTHING`,
			userID, sysID, roleID, m.Status, lang); err != nil {
			return 0, fmt.Errorf("insert membership %q: %w", m.UserEmail, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return 1, nil
}

// deriveUserCredential computes the (password_hash, status) for a seeded system
// user. Locked service accounts get an unusable hash. An active user is seeded
// from the bootstrap-secret env when present, else LOCKED + 'pending' (forced
// reset) so no default credential ships to a fresh environment.
func deriveUserCredential(u systemUserRow, bootstrapPwd string) (hash, status string, err error) {
	if u.Locked {
		return lockedPasswordHash, u.Status, nil
	}
	if bootstrapPwd == "" {
		log.Printf("⚠️ reference seed: %s seeded LOCKED (status=pending) — set %s on a fresh env or reset the password before first login",
			u.Email, sysadminBootstrapPasswordEnv)
		return lockedPasswordHash, "pending", nil
	}
	b, err := bcrypt.GenerateFromPassword([]byte(bootstrapPwd), bcrypt.DefaultCost)
	if err != nil {
		return "", "", fmt.Errorf("hash bootstrap password for %q: %w", u.Email, err)
	}
	return string(b), "active", nil
}

// scanSlugIDMap runs a two-column (text key, uuid id) query and returns a map.
func scanSlugIDMap(ctx context.Context, tx *sql.Tx, query string, args ...any) (map[string]string, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}
