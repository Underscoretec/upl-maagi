//go:build integration

package seed

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

// systemTenantDDL creates the tenant/identity tables the system-tenant seeder
// writes (identity.permissions comes from permissionsTableDDL, applied first).
const systemTenantDDL = `
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE TABLE tenant.organizations (
    id                        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                 uuid NOT NULL,
    name                      varchar NOT NULL,
    slug                      varchar NOT NULL,
    lease_numbering_confirmed boolean NOT NULL DEFAULT false,
    plan_code                 text NOT NULL DEFAULT 'starter'
);
CREATE TABLE identity.users (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          uuid NOT NULL,
    email              varchar NOT NULL,
    password_hash      varchar NOT NULL,
    first_name         varchar,
    last_name          varchar,
    status             varchar DEFAULT 'active',
    preferred_language varchar DEFAULT 'fr',
    metadata           jsonb DEFAULT '{}'::jsonb,
    created_at         timestamptz DEFAULT now(),
    updated_at         timestamptz DEFAULT now()
);
CREATE TABLE identity.roles (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          uuid,
    name               varchar NOT NULL,
    slug               varchar NOT NULL,
    description        text,
    is_system_role     boolean DEFAULT false,
    permissions        jsonb DEFAULT '[]'::jsonb,
    category           varchar DEFAULT 'agency',
    ui_profile         varchar DEFAULT 'agency_dashboard',
    organization_level integer DEFAULT 3,
    department         varchar,
    metadata           jsonb DEFAULT '{}'::jsonb,
    is_custom          boolean NOT NULL DEFAULT false,
    created_at         timestamptz DEFAULT now(),
    updated_at         timestamptz DEFAULT now(),
    UNIQUE (tenant_id, slug)
);
CREATE TABLE identity.role_permissions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    role_id       uuid NOT NULL REFERENCES identity.roles(id) ON DELETE CASCADE,
    permission_id uuid NOT NULL REFERENCES identity.permissions(id) ON DELETE CASCADE,
    granted_at    timestamptz DEFAULT now(),
    scope         jsonb DEFAULT '{}'::jsonb,
    denied        boolean DEFAULT false,
    UNIQUE (role_id, permission_id)
);
CREATE TABLE identity.user_roles (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    role_id     uuid NOT NULL REFERENCES identity.roles(id) ON DELETE CASCADE,
    assigned_at timestamptz DEFAULT now(),
    UNIQUE (user_id, role_id)
);
CREATE TABLE identity.tenant_memberships (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    tenant_id          uuid NOT NULL,
    role_id            uuid REFERENCES identity.roles(id),
    status             varchar NOT NULL DEFAULT 'active',
    preferred_language varchar DEFAULT 'fr',
    joined_at          timestamptz NOT NULL DEFAULT now(),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, tenant_id)
);`

const sysID = "00000000-0000-0000-0000-000000000001"

// freshSystemTenantDB builds the tables and seeds the global permission catalog
// (role_permissions reference global permission slugs).
func freshSystemTenantDB(t *testing.T) (*sql.DB, *ReferenceSeeder) {
	t.Helper()
	ctx := context.Background()
	db := newPGContainer(t)
	_, err := db.ExecContext(ctx, permissionsTableDDL)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, systemTenantDDL)
	require.NoError(t, err)
	s := NewReferenceSeeder(db, filepath.Join(repoRoot(t), "configs", "reference"))
	_, err = s.seedPermissions(ctx)
	require.NoError(t, err)
	return db, s
}

func TestSeedSystemTenant_RealFile_LockedByDefault(t *testing.T) {
	ctx := context.Background()
	db, s := freshSystemTenantDB(t)
	require.FileExists(t, filepath.Join(repoRoot(t), "configs", "reference", "system_tenant.json"))

	// No bootstrap secret → sysadmin must be seeded LOCKED + pending (forced reset).
	t.Setenv(sysadminBootstrapPasswordEnv, "")

	n, err := s.seedSystemTenant(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM tenant.organizations WHERE id='"+sysID+"'"))
	assert.Equal(t, 5, count(t, db, "SELECT count(*) FROM identity.permissions WHERE tenant_id='"+sysID+"'"))
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM identity.users WHERE tenant_id='"+sysID+"'"))
	assert.Equal(t, 17, count(t, db, "SELECT count(*) FROM identity.roles WHERE tenant_id='"+sysID+"'"))
	assert.Equal(t, 244, count(t, db, "SELECT count(*) FROM identity.role_permissions"))
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM identity.user_roles"))
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM identity.tenant_memberships"))

	// sysadmin: locked hash, status pending.
	var hash, status string
	require.NoError(t, db.QueryRow("SELECT password_hash, status FROM identity.users WHERE email='sysadmin@maagi.com'").Scan(&hash, &status))
	assert.Equal(t, lockedPasswordHash, hash, "no bootstrap secret → locked")
	assert.Equal(t, "pending", status, "forced reset")

	// service account: locked + inactive (as in the file).
	var svcStatus, svcID string
	require.NoError(t, db.QueryRow("SELECT status, id::text FROM identity.users WHERE email='system@maagi.internal'").Scan(&svcStatus, &svcID))
	assert.Equal(t, "inactive", svcStatus)
	assert.Equal(t, "00000000-0000-0000-0000-0000000000f1", svcID, "background processes stamp this id as created_by")

	// Idempotent: reseed inserts nothing.
	_, err = s.seedSystemTenant(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM identity.users WHERE tenant_id='"+sysID+"'"))
	assert.Equal(t, 244, count(t, db, "SELECT count(*) FROM identity.role_permissions"))
}

func TestSeedSystemTenant_BootstrapSecret(t *testing.T) {
	ctx := context.Background()
	db, s := freshSystemTenantDB(t)
	t.Setenv(sysadminBootstrapPasswordEnv, "s3cr3t-bootstrap")

	_, err := s.seedSystemTenant(ctx)
	require.NoError(t, err)

	var hash, status string
	require.NoError(t, db.QueryRow("SELECT password_hash, status FROM identity.users WHERE email='sysadmin@maagi.com'").Scan(&hash, &status))
	assert.Equal(t, "active", status)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cr3t-bootstrap")), "bootstrap password must verify")

	// The locked service account is unaffected by the bootstrap secret.
	var svcHash string
	require.NoError(t, db.QueryRow("SELECT password_hash FROM identity.users WHERE email='system@maagi.internal'").Scan(&svcHash))
	assert.Equal(t, lockedPasswordHash, svcHash)
}

// TestSeedSystemTenant_SeedOncePreservesUser proves a reseed never overwrites an
// existing sysadmin credential (e.g. one set via a real reset after bootstrap).
func TestSeedSystemTenant_SeedOncePreservesUser(t *testing.T) {
	ctx := context.Background()
	db, s := freshSystemTenantDB(t)
	t.Setenv(sysadminBootstrapPasswordEnv, "")
	_, err := s.seedSystemTenant(ctx)
	require.NoError(t, err)

	// Simulate a real password being set + account activated post-bootstrap.
	realHash, _ := bcrypt.GenerateFromPassword([]byte("the-real-password"), bcrypt.DefaultCost)
	_, err = db.ExecContext(ctx, "UPDATE identity.users SET password_hash=$1, status='active' WHERE email='sysadmin@maagi.com'", string(realHash))
	require.NoError(t, err)

	// A later deploy reseeds (now even WITH a bootstrap secret) — must not clobber.
	t.Setenv(sysadminBootstrapPasswordEnv, "different-bootstrap")
	_, err = s.seedSystemTenant(ctx)
	require.NoError(t, err)

	var hash, status string
	require.NoError(t, db.QueryRow("SELECT password_hash, status FROM identity.users WHERE email='sysadmin@maagi.com'").Scan(&hash, &status))
	assert.Equal(t, "active", status)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(hash), []byte("the-real-password")), "seed-once must preserve the real credential")
}
