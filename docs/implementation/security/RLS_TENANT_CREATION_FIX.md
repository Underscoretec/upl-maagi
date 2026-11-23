# RLS Tenant Creation Fix

## Problem Summary

After enabling Row-Level Security (RLS) with migration `20260201160000_enable_rls_tenant_isolation.sql`, creating new tenants failed with:

```
pq: new row violates row-level security policy for table "organizations"
```

## Root Cause Analysis

### 1. The RLS Policy Conflict

The RLS policy on `tenant.organizations` was:

```sql
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR ALL USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
```

This policy worked for SELECT/UPDATE/DELETE operations but **broke INSERT operations** for new tenants because:

- When creating a new organization, it gets a brand new `id` (UUID)
- The policy requires `id = current_setting('app.current_tenant_id')`
- But there's no `current_tenant_id` set (or it's set to a different existing tenant)
- **The new organization's `id` can never match an existing tenant context**
- Therefore, the INSERT is blocked by RLS

### 2. The Conceptual Issue: Self-Referential Organizations

The `tenant.organizations` table has two UUID columns:
- `id` - The organization's primary key (unique identifier)
- `tenant_id` - Which tenant this organization belongs to

**For organizations, these should be the same value** (self-referential). An organization belongs to itself. This is the "bootstrap" case in a multi-tenant system.

### 3. The Code Bug

In `internal/modules/tenant/domain/tenant.go`, the `NewTenant` function was creating a tenant with:

```go
AggregateRoot: domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
//                                      ^^^^^^^^^^   ^^^^^^^^^^^
//                                      id           tenant_id (different!)
```

This created **different UUIDs** for `id` and `tenant_id`, which is incorrect for organizations.

## The Fix

### Part 1: Database Migration (20260221000001)

Created separate RLS policies for different operations:

**For INSERT (tenant creation):**
```sql
CREATE POLICY tenant_creation ON tenant.organizations
    FOR INSERT
    WITH CHECK (tenant_id = id);
```
This allows inserting new organizations **only when `tenant_id = id`** (self-referential). This is the correct bootstrap pattern.

**For SELECT/UPDATE/DELETE (normal operations):**
```sql
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR SELECT
    USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
```
Normal tenant isolation: users can only access their own organization.

**For Platform Admins:**
```sql
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT
    USING (current_setting('app.current_user_role', true) = 'platform_administrator');
```
Platform admins can read all organizations (cross-tenant access).

### Part 2: Domain Code Fix

Updated `NewTenant()` to ensure `tenant_id = id`:

```go
// CRITICAL: For organizations (tenants), tenant_id MUST equal id (self-referential)
tenantID := domain.NewID()
createdByID := domain.NewID() // System-created

tenant := &Tenant{
    AggregateRoot: domain.NewAggregateRoot(tenantID, tenantID, createdByID),
    //                                      ^^^^^^^^  ^^^^^^^^
    //                                      id        tenant_id (SAME!)
    // ...
}
```

## How It Works Now

### Creating a New Tenant

1. **Code generates new UUID**: `tenantID = "123e4567-e89b-12d3-a456-426614174000"`
2. **Sets both `id` and `tenant_id` to same value**:
   - `id = tenantID`
   - `tenant_id = tenantID` (self-referential)
3. **INSERT executes as `maagi_app` role** (subject to RLS)
4. **RLS policy `tenant_creation` checks**: `WITH CHECK (tenant_id = id)`
   - `tenant_id = "123e4567-e89b-12d3-a456-426614174000"`
   - `id = "123e4567-e89b-12d3-a456-426614174000"`
   - ✅ **Condition satisfied, INSERT allowed**

5. **Organization created successfully**

### Accessing an Existing Tenant

1. **User authenticates** → middleware sets `app.current_tenant_id = "123e4567..."`
2. **Code queries**: `SELECT * FROM tenant.organizations WHERE id = '123e4567...'`
3. **RLS policy `tenant_isolation` checks**: `USING (id = current_setting('app.current_tenant_id'))`
   - `id = "123e4567-e89b-12d3-a456-426614174000"`
   - `current_setting('app.current_tenant_id') = "123e4567-e89b-12d3-a456-426614174000"`
   - ✅ **Condition satisfied, SELECT allowed**

4. **Organization data returned**

### Platform Admin Cross-Tenant Access

1. **Platform admin authenticates** → middleware sets:
   - `app.current_tenant_id = "00000000-0000-0000-0000-000000000001"` (system tenant)
   - `app.current_user_role = "platform_administrator"`

2. **Code queries**: `SELECT * FROM tenant.organizations` (all organizations)
3. **RLS policies check**:
   - `tenant_isolation`: ❌ Fails (ids don't match system tenant)
   - `platform_admin_readonly`: ✅ Succeeds (role = platform_administrator)

4. **All organizations returned** (cross-tenant access granted)

## Migration Path

### For New Deployments

The migration will run automatically on startup, applying the fixed RLS policies.

### For Existing Data

**Important**: If you have existing organizations where `tenant_id ≠ id`, you need to fix them:

```sql
-- Check for inconsistent organizations
SELECT id, tenant_id
FROM tenant.organizations
WHERE id != tenant_id;

-- Fix them (run as superuser maagi_user)
UPDATE tenant.organizations
SET tenant_id = id
WHERE id != tenant_id;
```

This should be rare since organizations are typically bootstrapped correctly, but worth checking.

## Testing the Fix

### Test 1: Create New Tenant (Express Flow)

```bash
curl -X POST http://localhost:8080/api/v1/tenants/express \
  -H "Content-Type: application/json" \
  -d '{
    "organization_name": "Test Agency",
    "admin_email": "admin@testagency.com",
    "plan_type": "starter"
  }'
```

**Expected**: 200 OK, tenant created successfully

### Test 2: Access Own Organization

```bash
# Login as regular user
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@maagi-demo.com", "password": "password123"}'

# Get own organization (using tenant_id from token)
curl -X GET http://localhost:8080/api/v1/tenants/{tenant_id} \
  -H "Authorization: Bearer {token}"
```

**Expected**: 200 OK, organization data returned

### Test 3: Platform Admin Cross-Tenant Access

```bash
# Login as platform admin
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "sysadmin@maagi.com", "password": "password123"}'

# List all organizations
curl -X GET http://localhost:8080/api/v1/tenants \
  -H "Authorization: Bearer {token}"
```

**Expected**: 200 OK, all organizations returned (cross-tenant)

### Test 4: Verify RLS Isolation

```bash
# Login as user from tenant A
# Try to access tenant B's organization directly via raw SQL
# (This should fail due to RLS)
```

**Expected**: Empty result set (RLS blocks cross-tenant access)

## Files Changed

1. **Migration**: `/internal/infrastructure/database/migrations/20260221000001_fix_organizations_rls_for_tenant_creation.sql`
   - Splits RLS policy into operation-specific policies
   - Adds `tenant_creation` policy with `WITH CHECK (tenant_id = id)`

2. **Domain Code**: `/internal/modules/tenant/domain/tenant.go`
   - `NewTenant()`: Changed to set `tenant_id = id` (self-referential)
   - Added comment explaining the critical requirement

## Related Architecture

### System Tenant vs Regular Tenants

- **System Tenant** (`00000000-0000-0000-0000-000000000001`):
  - Special tenant for platform operations
  - `id = tenant_id` (also self-referential)
  - Platform administrators belong here

- **Regular Tenants** (e.g., `550e8400-e29b-41d4-a716-446655440001`):
  - Normal agency organizations
  - `id = tenant_id` (self-referential)
  - Regular users belong here

### Why Self-Referential?

In a multi-tenant SaaS system:
- Most tables have `tenant_id` pointing to their owning organization
- But organizations themselves ARE the tenants
- So organizations point to themselves: `tenant_id = id`
- This is the "bootstrap" case that makes the entire tenant hierarchy work

## Further Reading

- `/docs/architecture/system-tenant-and-role-architecture.md` - System tenant design
- `/CLAUDE.md` - Project overview and RLS configuration
- `/.claude/projects/-Users-seby-Projects-maagi-agency-bugs/memory/MEMORY.md` - RLS patterns and schema permissions
