# Troubleshooting: Foreign Key Constraint Violation on Tenant

## Problem

```json
{
    "success": false,
    "message": "Failed to generate invoice and create schedule",
    "error": "failed to create recurring schedule: failed to create recurring schedule: pq: insert or update on table \"recurring_invoice_schedules\" violates foreign key constraint \"fk_recurring_schedules_tenant\""
}
```

## Root Cause

The `tenant_id` extracted from your authentication token doesn't exist in the `tenant.organizations` table.

The migration file defines this constraint:

```sql
CONSTRAINT fk_recurring_schedules_tenant 
    FOREIGN KEY (tenant_id) 
    REFERENCES tenant.organizations(id) 
    ON DELETE CASCADE
```

This means every recurring schedule **must** belong to a valid organization in the `tenant.organizations` table.

## Solution Options

### Option 1: Check Your Tenant ID (Recommended)

First, let's see what `tenant_id` is being used:

```bash
# Decode your JWT token to see the tenant_id
# Replace YOUR_TOKEN with your actual JWT token
echo "YOUR_TOKEN" | cut -d '.' -f 2 | base64 -d | jq .
```

Look for the `tenant_id` field in the decoded token.

### Option 2: Verify Tenant Exists in Database

Connect to your database and check if the tenant exists:

```sql
-- Connect to your database
psql -U your_username -d your_database

-- Check if tenant exists
SELECT id, name, created_at 
FROM tenant.organizations 
WHERE id = 'YOUR_TENANT_ID_FROM_TOKEN';

-- If it returns no rows, the tenant doesn't exist
```

### Option 3: Create the Missing Tenant

If the tenant doesn't exist, you need to create it:

```sql
-- Create a tenant organization
INSERT INTO tenant.organizations (
    id,
    name,
    email,
    phone,
    status,
    created_at,
    updated_at
) VALUES (
    'YOUR_TENANT_ID_FROM_TOKEN'::uuid,  -- Use the ID from your token
    'My Organization',
    'admin@myorg.com',
    '+225XXXXXXXX',
    'active',
    NOW(),
    NOW()
);
```

### Option 4: Use Existing Tenant ID

If you have existing tenants, find one and use its ID:

```sql
-- List all tenants
SELECT id, name, email, status 
FROM tenant.organizations 
WHERE status = 'active'
ORDER BY created_at DESC
LIMIT 10;
```

Then generate a new JWT token with one of these valid `tenant_id` values.

## Step-by-Step Debug Process

### Step 1: Extract Tenant ID from Token

Add logging to see what tenant_id is being used:

The handler already logs this at line 998:

```go
h.logger.Info("Processing immediate invoice generation and schedule creation",
    sharedDomain.Field{Key: "tenant_id", Value: tenantID},
    sharedDomain.Field{Key: "tenant_name", Value: tenantName},
    // ...
)
```

Check your application logs to see the actual `tenant_id` value.

### Step 2: Verify Tenant Exists

```sql
-- Replace with the tenant_id from your logs
SELECT * FROM tenant.organizations WHERE id = 'YOUR_TENANT_ID';
```

### Step 3: Check Client ID Also Exists

The payload also has `client_id: "550e8400-e29b-41d4-a716-446655440300"`. 

This must exist in `user_management.users` table:

```sql
-- Check if client exists
SELECT id, email, first_name, last_name 
FROM user_management.users 
WHERE id = '550e8400-e29b-41d4-a716-446655440300';
```

If it doesn't exist, create it:

```sql
-- Create a test user/client
INSERT INTO user_management.users (
    id,
    email,
    first_name,
    last_name,
    phone,
    status,
    created_at,
    updated_at
) VALUES (
    '550e8400-e29b-41d4-a716-446655440300'::uuid,
    'john@example.com',
    'John',
    'Doe',
    '+225XXXXXXXX',
    'active',
    NOW(),
    NOW()
);
```

## Quick Test Script

Here's a SQL script to check all foreign key dependencies:

```sql
-- Check all foreign key requirements for recurring schedules
DO $$
DECLARE
    v_tenant_id UUID := 'YOUR_TENANT_ID_FROM_TOKEN';
    v_client_id UUID := '550e8400-e29b-41d4-a716-446655440300';
    v_created_by UUID := 'YOUR_USER_ID_FROM_TOKEN';
BEGIN
    -- Check tenant exists
    IF NOT EXISTS (SELECT 1 FROM tenant.organizations WHERE id = v_tenant_id) THEN
        RAISE NOTICE 'ERROR: Tenant % does not exist in tenant.organizations', v_tenant_id;
    ELSE
        RAISE NOTICE 'OK: Tenant % exists', v_tenant_id;
    END IF;
    
    -- Check client exists
    IF NOT EXISTS (SELECT 1 FROM user_management.users WHERE id = v_client_id) THEN
        RAISE NOTICE 'ERROR: Client % does not exist in user_management.users', v_client_id;
    ELSE
        RAISE NOTICE 'OK: Client % exists', v_client_id;
    END IF;
    
    -- Check created_by user exists
    IF NOT EXISTS (SELECT 1 FROM user_management.users WHERE id = v_created_by) THEN
        RAISE NOTICE 'ERROR: Created by user % does not exist in user_management.users', v_created_by;
    ELSE
        RAISE NOTICE 'OK: Created by user % exists', v_created_by;
    END IF;
END $$;
```

## Common Scenarios

### Scenario 1: Development/Testing Environment

In development, you might not have proper tenant data. Create a test tenant:

```sql
-- Create test tenant
INSERT INTO tenant.organizations (id, name, email, status, created_at, updated_at)
VALUES (
    uuid_generate_v4(),  -- Or use a specific UUID
    'Test Organization',
    'test@example.com',
    'active',
    NOW(),
    NOW()
) RETURNING id;  -- Use this ID in your JWT token
```

### Scenario 2: Migration from Old System

If you're migrating and tenant IDs have changed:

1. Update your JWT generation to use new tenant IDs
2. Or create tenant records matching old IDs
3. Or add a mapping table

### Scenario 3: Multi-tenant Setup Issue

If you're setting up multi-tenancy for the first time:

1. Ensure your authentication middleware sets `tenant_id` in context
2. Verify the tenant exists before allowing login
3. Consider creating tenants during user registration

## Prevention

To prevent this error in the future:

### 1. Add Tenant Validation Middleware

```go
func ValidateTenantMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        tenantID, exists := c.Get("tenant_id")
        if !exists {
            c.JSON(401, gin.H{"error": "No tenant context"})
            c.Abort()
            return
        }
        
        // Verify tenant exists in database
        // (implement this check)
        
        c.Next()
    }
}
```

### 2. Create Tenants During User Registration

When users sign up, automatically create their organization:

```go
func CreateUserWithTenant(user User) error {
    tx := db.Begin()
    defer tx.Rollback()
    
    // Create organization first
    org := Organization{
        ID: uuid.New(),
        Name: user.CompanyName,
        // ...
    }
    tx.Create(&org)
    
    // Create user with tenant_id
    user.TenantID = org.ID
    tx.Create(&user)
    
    return tx.Commit().Error
}
```

### 3. Database Seed Script

Create a seed script for development:

```sql
-- seed_tenants.sql
INSERT INTO tenant.organizations (id, name, email, status, created_at, updated_at)
VALUES 
    ('00000000-0000-0000-0000-000000000001'::uuid, 'Default Org', 'default@example.com', 'active', NOW(), NOW()),
    ('00000000-0000-0000-0000-000000000002'::uuid, 'Test Org', 'test@example.com', 'active', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;
```

Run this on every fresh database setup.

## Summary

✅ **Immediate Fix**: 
1. Check your JWT token's `tenant_id`
2. Verify it exists in `tenant.organizations`
3. If not, create the tenant record or use a valid tenant ID

✅ **Long-term Fix**: 
1. Add tenant validation middleware
2. Create tenants during user registration
3. Add database seed scripts for development

The error means your authentication is working, but the tenant organization record is missing from the database!
