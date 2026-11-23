# PostgreSQL RLS SaaS Architecture Proposal

This document describes a **production‑grade PostgreSQL role
architecture for a multi‑tenant SaaS platform using Row Level Security
(RLS)**.

It includes:

-   In‑place migration from a legacy application role
-   Secure role hierarchy
-   Separation of connection vs execution roles
-   Support for migrations, workers, analytics, and support access
-   Advanced RLS patterns for large SaaS schemas

This architecture works well with stacks such as:

-   Go backend (pgx / database/sql)
-   Postgres with RLS
-   Containerized infrastructure
-   Connection pooling (pgBouncer)

------------------------------------------------------------------------

# 1. Starting Point (Legacy Model)

Current model:

``` sql
CREATE ROLE user_app LOGIN PASSWORD '$DB_APP_PASS'
NOSUPERUSER NOCREATEDB NOCREATEROLE;
```

Problems with this approach:

  -----------------------------------------------------------------------
  Issue                               Explanation
  ----------------------------------- -----------------------------------
  No privilege separation             Connection role also owns table
                                      privileges

  Harder to enforce RLS               Application could accidentally
                                      bypass controls

  Limited scalability                 Difficult to introduce
                                      readonly/admin roles

  Higher risk                         Any privilege change affects
                                      application runtime
  -----------------------------------------------------------------------

Goal: **separate authentication roles from execution roles**.

------------------------------------------------------------------------

# 2. Target Role Architecture

                               postgres
                             (SUPERUSER)
                                  │
                    ┌─────────────┴─────────────┐
                    │                           │
            migration_role                app_admin
            (DDL only)                    (BYPASSRLS)
                    │
                    │ owns schema
                    ▼
              application schema
                    │
                    │
            +-------+-------+
            |               |
    app_authenticator   worker_authenticator
         (LOGIN)             (LOGIN)
            │                    │
            │ SET ROLE           │ SET ROLE
            ▼                    ▼
         app_user            app_worker
       (NOLOGIN)            (NOLOGIN)
       (RLS enforced)       (RLS enforced)

Principle:

> LOGIN roles connect to the database.\
> NOLOGIN roles hold permissions.

------------------------------------------------------------------------

# 3. Migration Plan (Zero Downtime)

## Step 1 --- Create execution roles

``` sql
CREATE ROLE app_user NOLOGIN NOBYPASSRLS;
CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS;
```

## Step 2 --- Grant privileges

``` sql
GRANT USAGE ON SCHEMA public TO app_user;

GRANT SELECT, INSERT, UPDATE, DELETE
ON ALL TABLES IN SCHEMA public
TO app_user;

GRANT USAGE, SELECT
ON ALL SEQUENCES IN SCHEMA public
TO app_user;
```

Default privileges for future tables:

``` sql
ALTER DEFAULT PRIVILEGES
IN SCHEMA public
GRANT SELECT, INSERT, UPDATE, DELETE
ON TABLES TO app_user;

ALTER DEFAULT PRIVILEGES
IN SCHEMA public
GRANT USAGE, SELECT
ON SEQUENCES TO app_user;
```

## Step 3 --- Convert `user_app` into authenticator

``` sql
GRANT app_user TO user_app;
```

Application can now run:

``` sql
SET ROLE app_user;
```

## Step 4 --- Remove direct table access

``` sql
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM user_app;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM user_app;
```

Optional rename:

``` sql
ALTER ROLE user_app RENAME TO app_authenticator;
```

------------------------------------------------------------------------

# 4. Core Application Roles

## Application execution role

``` sql
CREATE ROLE app_user
NOLOGIN
NOBYPASSRLS;
```

Purpose:

-   executes application queries
-   RLS enforced

------------------------------------------------------------------------

## Application connection role

``` sql
CREATE ROLE app_authenticator
LOGIN PASSWORD '...'
NOSUPERUSER NOCREATEDB NOCREATEROLE;
```

Grant:

``` sql
GRANT app_user TO app_authenticator;
```

Connection flow:

    connect → app_authenticator
    SET ROLE app_user
    SET app.tenant_id
    queries

------------------------------------------------------------------------

# 5. Background Worker Roles

Workers often run jobs such as:

-   billing
-   scheduled tasks
-   async processing

Execution role:

``` sql
CREATE ROLE app_worker
NOLOGIN
NOBYPASSRLS;
```

Connection role:

``` sql
CREATE ROLE worker_authenticator
LOGIN PASSWORD '...';
```

Grant:

``` sql
GRANT app_worker TO worker_authenticator;
```

------------------------------------------------------------------------

# 6. Read‑Only Analytics Role

``` sql
CREATE ROLE app_readonly
NOLOGIN
NOBYPASSRLS;
```

Permissions:

``` sql
GRANT USAGE ON SCHEMA public TO app_readonly;

GRANT SELECT
ON ALL TABLES IN SCHEMA public
TO app_readonly;
```

------------------------------------------------------------------------

# 7. Admin / Support Role

Operations sometimes need cross‑tenant visibility.

``` sql
CREATE ROLE app_admin
LOGIN PASSWORD '...'
BYPASSRLS
NOSUPERUSER;
```

Capabilities:

-   read across tenants
-   debug production data

Does **not** have superuser privileges.

------------------------------------------------------------------------

# 8. Migration Role

Avoid running migrations as superuser.

``` sql
CREATE ROLE migration_role
LOGIN PASSWORD '...'
NOSUPERUSER
CREATEDB
CREATEROLE;
```

Assign schema ownership:

``` sql
ALTER SCHEMA public OWNER TO migration_role;
```

------------------------------------------------------------------------

# 9. Row Level Security Pattern

Typical SaaS tenant isolation.

Application sets tenant context:

``` sql
SET app.tenant_id = 'tenant-uuid';
```

Policy:

``` sql
CREATE POLICY tenant_isolation
ON properties
USING (
    tenant_id =
    current_setting('app.tenant_id')::uuid
);
```

Enable RLS:

``` sql
ALTER TABLE properties ENABLE ROW LEVEL SECURITY;
```

Force RLS:

``` sql
ALTER TABLE properties FORCE ROW LEVEL SECURITY;
```

------------------------------------------------------------------------

# 10. Application Request Lifecycle

    1 connect → app_authenticator
    2 SET ROLE app_user
    3 SET app.tenant_id
    4 run queries
    5 RESET ROLE

Example (Go / pgx):

``` go
conn.Exec(ctx, "SET ROLE app_user")
conn.Exec(ctx, "SET app.tenant_id = $1", tenantID)
```

------------------------------------------------------------------------

# 11. Advanced RLS Patterns

These become essential as a SaaS schema grows.

------------------------------------------------------------------------

## Pattern 1 --- Tenant Membership Table

Instead of storing only `tenant_id`, track memberships.

Example table:

``` sql
CREATE TABLE tenant_memberships (
    user_id UUID,
    tenant_id UUID,
    role TEXT
);
```

Policy:

``` sql
CREATE POLICY tenant_access
ON properties
USING (
    tenant_id IN (
        SELECT tenant_id
        FROM tenant_memberships
        WHERE user_id =
        current_setting('app.user_id')::uuid
    )
);
```

Benefits:

-   multi‑tenant user access
-   supports agency or shared ownership models

------------------------------------------------------------------------

## Pattern 2 --- JWT → Postgres Context

If authentication happens outside Postgres (API gateway):

Application extracts claims and sets DB context.

Example:

    JWT claims
    tenant_id
    user_id
    role

Set session values:

``` sql
SET app.user_id = 'uuid';
SET app.tenant_id = 'uuid';
SET app.role = 'agent';
```

Policies reference those values.

------------------------------------------------------------------------

## Pattern 3 --- Security Definer Helper Functions

Complex policies can become repetitive.

Use helper functions:

``` sql
CREATE FUNCTION app.current_tenant()
RETURNS uuid
LANGUAGE sql
SECURITY DEFINER
AS $$
SELECT current_setting('app.tenant_id')::uuid;
$$;
```

Then policies become simpler:

``` sql
CREATE POLICY tenant_isolation
ON properties
USING (
    tenant_id = app.current_tenant()
);
```

Benefits:

-   central policy logic
-   easier schema maintenance

------------------------------------------------------------------------

# 12. Security Properties of This Model

  Feature              Result
  -------------------- ----------------
  Tenant isolation     enforced in DB
  Connection pooling   safe
  Least privilege      enforced
  Operational access   controlled
  Superuser exposure   minimized

------------------------------------------------------------------------

# 13. Typical Production Role Layout

A mature SaaS system usually contains:

    postgres
    migration_role
    app_authenticator
    worker_authenticator
    app_user
    app_worker
    app_readonly
    app_admin

------------------------------------------------------------------------

# 14. Summary

This architecture provides:

-   **database‑enforced tenant isolation**
-   **clear separation of authentication and execution roles**
-   support for **workers, analytics, and operations**
-   compatibility with **connection pooling**
-   minimal reliance on superuser privileges

It scales well for **large SaaS applications with many tables and
complex RLS policies**.
