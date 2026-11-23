# Custom Lease Numbering Scheme

**Status:** Proposal  
**Date:** 2026-04-17  
**Author:** Engineering  

## Problem

Lease numbers are currently hardcoded as `LSE-{YYYYMMDD}-{8 random hex}` (e.g., `LSE-20260404-d83468dc`). This format is generated in `NewLease()` at `internal/modules/rental/domain/lease.go:143` and cannot be customized per agency.

Agencies operating in different markets have their own numbering conventions — some follow regulatory formats, others want continuity with legacy systems they're migrating from. A one-size-fits-all format doesn't meet these needs.

## Proposal

Allow each tenant (agency) to configure a lease numbering **template** that the system applies at lease creation time. A hardcoded default scheme is always available as a fallback, so no agency is forced to configure anything and no database row is required for the system to work.

---

## Template Syntax

Token-based format string resolved at lease creation time:

| Token | Resolves to | Example |
|-------|------------|---------|
| `{PREFIX}` | Agency-defined prefix string | `BAIL`, `CTR`, `LSE` |
| `{YYYY}` | 4-digit year | `2026` |
| `{YY}` | 2-digit year | `26` |
| `{MM}` | 2-digit month | `04` |
| `{DD}` | 2-digit day | `17` |
| `{SEQ}` | Sequential counter (padding from config) | `0001` |
| `{SEQ:N}` | Sequential counter zero-padded to N digits | `{SEQ:5}` -> `00042` |
| `{PROP}` | Property code | `IMPALA` |
| `{UNIT}` | Unit code | `A3` |
| `{RAND}` | 8-character random hex (current behavior) | `d83468dc` |

Literal characters (hyphens, slashes, dots) are preserved as-is.

### Example Configurations

| Agency | Template | Sample output |
|--------|----------|---------------|
| Default (current) | `LSE-{YYYY}{MM}{DD}-{RAND}` | `LSE-20260404-d83468dc` |
| Agency A | `BAIL-{YYYY}-{SEQ:4}` | `BAIL-2026-0001` |
| Agency B | `CTR/{YY}/{MM}/{SEQ:3}` | `CTR/26/04/001` |
| Agency C | `{PREFIX}-{PROP}-{SEQ:5}` | `LOC-IMPALA-00012` |
| Agency D | `L{YY}{MM}-{SEQ:4}` | `L2604-0042` |

---

## Default Scheme & Fallback Behavior

The system must **never fail** to create a lease due to missing numbering configuration.
A hardcoded default scheme is defined in Go code — it is not dependent on any database row.

### Hardcoded Default

```go
func DefaultLeaseNumberingScheme() *LeaseNumberingScheme {
    return &LeaseNumberingScheme{
        Template:     "LSE-{YYYY}{MM}{DD}-{RAND}",
        Prefix:       "LSE",
        SeqResetMode: SeqResetYearly,
        SeqPadding:   4,
    }
}
```

This produces the current format (`LSE-20260417-a3f8b2c1`) and requires no sequence
counter (uses `{RAND}`), so it works even with an empty database.

### Fallback Chain

At lease creation time, the system resolves the numbering scheme in this order:

1. **Tenant's active scheme** — query `lease_numbering_schemes WHERE tenant_id = ? AND replaced_at IS NULL`
2. **Hardcoded default** — if no row exists (new tenant, seed migration hasn't run, DB error)

This means:
- A brand-new tenant with zero configuration can create leases immediately
- The seed migration is a **convenience** (makes the default visible and editable in the UI), not a requirement
- A DB failure on the scheme lookup doesn't block lease creation — it silently falls back
- The `TenantService.CreateTenant()` seed is best-effort; if it fails, the fallback covers it

### Where Fallback Applies

| Entry point | Behavior |
|-------------|----------|
| **UI single lease creation** | Uses active scheme, falls back to default |
| **Lease import (all 3 processors)** | Uses active scheme, falls back to default |
| **Auto-renewal service** | Uses active scheme, falls back to default |
| **API direct creation** | Uses active scheme, falls back to default |

No entry point ever returns an error due to missing numbering configuration.

---

## Data Model

All schema changes use Goose migration scripts embedded in the Go binary
(`internal/infrastructure/database/migrations/`). The migration runs
automatically on application startup via `GooseStartupCoordinator`.

### Goose Migration: Schema

File: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_create_lease_numbering.sql`

```sql
-- +goose Up
-- Migration: Create lease numbering scheme tables
-- Purpose: Allow each tenant to configure a custom lease numbering format
--          with versioned schemes and atomic sequence counters.
-- Date: YYYY-MM-DD

-- Versioned numbering schemes per tenant
CREATE TABLE IF NOT EXISTS tenant.lease_numbering_schemes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenant.tenants(id),
    template        VARCHAR(200) NOT NULL,
    prefix          VARCHAR(20) DEFAULT '',
    seq_reset_mode  VARCHAR(20) NOT NULL DEFAULT 'yearly',
    seq_padding     INT NOT NULL DEFAULT 4,
    effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    replaced_at     TIMESTAMPTZ,
    created_by      UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_active_scheme UNIQUE (tenant_id, replaced_at)
);

COMMENT ON TABLE tenant.lease_numbering_schemes IS
    'Versioned lease numbering configuration per tenant. Only one active scheme '
    'per tenant (where replaced_at IS NULL). Old schemes are kept for audit.';

COMMENT ON COLUMN tenant.lease_numbering_schemes.seq_reset_mode IS
    'Controls when the sequence counter resets: '
    'yearly = resets Jan 1, monthly = resets on the 1st, never = global counter.';

CREATE INDEX IF NOT EXISTS idx_lease_numbering_tenant_active
    ON tenant.lease_numbering_schemes(tenant_id) WHERE replaced_at IS NULL;

-- Atomic sequence counters for lease number generation
CREATE TABLE IF NOT EXISTS tenant.lease_sequence_counters (
    tenant_id   UUID NOT NULL,
    scope_key   VARCHAR(20) NOT NULL,
    next_value  BIGINT NOT NULL DEFAULT 1,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, scope_key)
);

COMMENT ON TABLE tenant.lease_sequence_counters IS
    'Atomic sequence counters for lease numbering. scope_key varies by reset mode: '
    '"2026" for yearly, "202604" for monthly, "global" for never-reset.';

-- Confirmation flag on tenant
ALTER TABLE tenant.tenants
ADD COLUMN IF NOT EXISTS lease_numbering_confirmed BOOLEAN NOT NULL DEFAULT false;

COMMENT ON COLUMN tenant.tenants.lease_numbering_confirmed IS
    'Set to true after the tenant explicitly confirms their lease numbering scheme '
    'before their first import. Reset to false when the scheme is changed.';

-- +goose Down
ALTER TABLE tenant.tenants DROP COLUMN IF EXISTS lease_numbering_confirmed;
DROP TABLE IF EXISTS tenant.lease_sequence_counters;
DROP TABLE IF EXISTS tenant.lease_numbering_schemes;
```

### Goose Migration: Seed Default Scheme (optional, for UI visibility)

File: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_seed_default_lease_numbering.sql`

This migration is a **convenience, not a requirement**. The hardcoded default in Go
code covers any tenant without a DB row. The seed inserts a row so the default scheme
is visible and editable in the tenant settings UI.

```sql
-- +goose Up
-- Migration: Seed default lease numbering scheme for all existing tenants
-- Purpose: Makes the default scheme visible in the settings UI so tenants
--          can see and modify it. The system works without this row — the
--          Go code falls back to DefaultLeaseNumberingScheme() if no row exists.
-- Date: YYYY-MM-DD

INSERT INTO tenant.lease_numbering_schemes (tenant_id, template, prefix, seq_reset_mode, seq_padding, created_by)
SELECT id, 'LSE-{YYYY}{MM}{DD}-{RAND}', 'LSE', 'yearly', 4, id
FROM tenant.tenants
WHERE id NOT IN (
    SELECT tenant_id FROM tenant.lease_numbering_schemes WHERE replaced_at IS NULL
);

-- +goose Down
DELETE FROM tenant.lease_numbering_schemes
WHERE template = 'LSE-{YYYY}{MM}{DD}-{RAND}'
  AND replaced_at IS NULL;
```

### New Tenant Provisioning

`TenantService.CreateTenant()` inserts the default scheme row as part of tenant setup
so it appears in the settings UI immediately. If this insert fails, the hardcoded
fallback ensures lease creation still works — the tenant just won't see the scheme
in settings until they configure one manually.

---

## Domain Model

### Go Types

```go
// LeaseNumberingScheme holds the tenant's numbering configuration.
type LeaseNumberingScheme struct {
    ID            domain.ID
    TenantID      domain.ID
    Template      string             // e.g. "{PREFIX}-{YYYY}-{SEQ:4}"
    Prefix        string             // e.g. "BAIL"
    SeqResetMode  SequenceResetMode  // yearly, monthly, never
    SeqPadding    int                // default 4
    EffectiveFrom time.Time
    ReplacedAt    *time.Time         // nil = active
    CreatedBy     domain.ID
}

type SequenceResetMode string

const (
    SeqResetYearly  SequenceResetMode = "yearly"
    SeqResetMonthly SequenceResetMode = "monthly"
    SeqResetNever   SequenceResetMode = "never"
)
```

### Generator Interface

```go
// LeaseNumberGenerator produces lease numbers according to a scheme.
type LeaseNumberGenerator interface {
    Generate(ctx context.Context, scheme *LeaseNumberingScheme,
        tenantID domain.ID, propertyCode, unitCode string) (string, error)
}
```

### Sequence Counter (atomic)

```go
// NextSequenceValue atomically increments and returns the next value
// for the given tenant and scope key. Uses SELECT ... FOR UPDATE.
func (r *SequenceRepo) NextSequenceValue(
    ctx context.Context, tenantID domain.ID, scopeKey string,
) (int64, error)
```

The `scopeKey` is derived from `SeqResetMode` + current time:
- `yearly` -> `"2026"`
- `monthly` -> `"202604"`
- `never` -> `"global"`

First access auto-creates the counter row starting at 1.

---

## Scheme Update Lifecycle

### What happens when a tenant changes their scheme

1. Current scheme gets `replaced_at = NOW()`
2. New scheme is inserted with `effective_from = NOW()`
3. Sequence counter for the new scope starts at the configured starting value (default 1)
4. `tenant.lease_numbering_confirmed` is reset to `false`
5. **Old leases are never renumbered** — their numbers are legal references on signed documents

### Version history

Keeping old schemes enables:
- **Audit trail** — explain why lease numbers look different across time periods
- **Reporting** — filter or group leases by numbering era
- **Legal compliance** — no retroactive changes to signed documents

### Starting sequence number

When configuring a new scheme, the agency can set a **starting sequence number** (defaults to 1). This is essential for agencies migrating from legacy systems — if their last lease was #347, they set the starting number to 348 for continuity.

---

## Confirm-Before-Import Flow

Since a default scheme always exists, we don't block imports. Instead, we **confirm** the scheme before the first import.

### User Flow

When a tenant triggers their first lease import:

1. System shows the active numbering scheme with a live preview:

   > Your leases will be numbered using the format: **BAIL-2026-0001**
   >
   > Preview:
   > - `BAIL-2026-0001`
   > - `BAIL-2026-0002`
   > - `BAIL-2026-0003`
   >
   > This cannot be changed retroactively after import.
   >
   > **[Change scheme]** or **[Confirm and proceed]**

2. "Confirm" sets `lease_numbering_confirmed = true` on the tenant
3. Subsequent imports skip the confirmation step
4. If the tenant later changes their scheme, `confirmed` resets to `false`, and the next import re-confirms

### No Hard Gates

- The default scheme works out of the box for agencies that don't care about numbering
- Agencies who care configure it before their first import
- The confirmation is a one-time UX checkpoint, not a blocker
- Single lease creation via the UI always works (uses the active scheme, no confirmation needed)

---

## Integration Points

### Lease Creation (`NewLease`)

Current code (line 143 of `lease.go`):
```go
leaseNumber := fmt.Sprintf("LSE-%s-%08x", time.Now().Format("20060102"), randomBytes)
```

Proposed change:
```go
func NewLease(
    propertyID domain.ID,
    renterID *domain.ID,
    tenantOrgID, createdBy domain.ID,
    monthlyRent, securityDeposit domain.Money,
    startDate, endDate time.Time,
    leaseTerms *LeaseTerms,
    numberGenerator LeaseNumberGenerator,  // new parameter
    scheme *LeaseNumberingScheme,          // new parameter
) (*Lease, error) {
    // ... validation ...

    leaseNumber, err := numberGenerator.Generate(ctx, scheme, tenantOrgID, propertyCode, unitCode)
    if err != nil {
        return nil, fmt.Errorf("failed to generate lease number: %w", err)
    }

    // ... rest unchanged ...
}
```

If `numberGenerator` is nil, fall back to the hardcoded default (see "Default Scheme & Fallback Behavior").

### Import Processors

All three processors (`LeaseImportProcessor`, `LeaseOnboardingImportProcessor`, `LegacyComboImportProcessor`) call `NewLease` and pass the generator + scheme. The pre-import confirmation check happens at the handler/service level, not in the processor.

### Lease Service

The fallback chain is applied here — the single place where the scheme is resolved:

```go
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest) (*LeaseResponse, error) {
    // 1. Try tenant's active scheme from DB
    scheme, err := s.numberingRepo.GetActiveScheme(ctx, req.TenantID)
    if err != nil {
        // Log but don't fail — fall back to default
        log.Warnf("Failed to load numbering scheme for tenant %s: %v, using default", req.TenantID, err)
    }

    // 2. Fallback to hardcoded default if no scheme configured or DB error
    if scheme == nil {
        scheme = rentalDomain.DefaultLeaseNumberingScheme()
    }

    lease, err := rentalDomain.NewLease(
        // ... existing params ...
        s.numberGenerator,
        scheme,
    )
    // ...
}
```

---

## API Endpoints

Lease numbering is tenant-specific configuration. Following the existing convention, endpoints
are nested under `/api/v1/tenants/current/` — the same prefix used for `setup-preferences`,
`basics`, `subscription`, and `onboarding-state` (see `tenant_routes.go`).

The `current` segment means the tenant ID is extracted from the JWT context, not from the URL.
This ensures tenant isolation without passing tenant IDs in the request.

### Numbering Scheme CRUD

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/tenants/current/lease-numbering` | Get active scheme for current tenant |
| `PUT` | `/api/v1/tenants/current/lease-numbering` | Update scheme (creates new version, archives old) |
| `GET` | `/api/v1/tenants/current/lease-numbering/history` | List all scheme versions |
| `POST` | `/api/v1/tenants/current/lease-numbering/preview` | Generate sample numbers for a proposed template |
| `POST` | `/api/v1/tenants/current/lease-numbering/confirm` | Confirm scheme before first import |

### Preview Request/Response

```json
// POST /api/v1/tenants/current/lease-numbering/preview
{
    "template": "BAIL-{YYYY}-{SEQ:4}",
    "prefix": "BAIL",
    "seq_reset_mode": "yearly",
    "seq_padding": 4,
    "starting_number": 1
}

// Response
{
    "samples": [
        "BAIL-2026-0001",
        "BAIL-2026-0002",
        "BAIL-2026-0003"
    ],
    "conflicts": []  // existing lease numbers that would collide
}
```

### Validation Rules

- Template must contain at least one unique token (`{SEQ}`, `{RAND}`, or `{SEQ:N}`)
- Prefix max 20 characters, alphanumeric + hyphens only
- `seq_padding` between 1 and 10
- Before saving, check for potential collisions with existing lease numbers
- Template string max 200 characters

---

## Frontend

### Settings Page

Add a "Lease Numbering" section under tenant settings (`/settings/lease-numbering`):

- **Template builder** — dropdown tokens + free text, live preview
- **Prefix field** — text input
- **Sequence reset** — dropdown: Yearly / Monthly / Never
- **Padding** — number input (1-10)
- **Starting number** — number input (for scheme changes / migrations)
- **Preview** — shows 3 sample lease numbers using the current configuration
- **History** — collapsible list of previous schemes with effective dates

### Import Wizard

Before the first import, show the confirmation modal with preview numbers. The modal is skipped for subsequent imports unless the scheme was changed.

---

## Migration Summary

Two Goose migration scripts (see Data Model section above):

1. **Schema migration** — creates `tenant.lease_numbering_schemes`, `tenant.lease_sequence_counters`,
   and adds `lease_numbering_confirmed` column to `tenant.tenants`.
2. **Seed migration** (optional) — inserts the default scheme row for existing tenants so it's
   visible in the settings UI. The system works without it — the hardcoded `DefaultLeaseNumberingScheme()`
   covers any tenant without a DB row.

Both follow MAAGI's embedded migration pattern (`//go:embed` in `goose_migrator.go`)
and are idempotent (`IF NOT EXISTS` / `WHERE NOT IN` guards).

### Existing Lease Numbers

No changes to existing lease numbers. They remain as-is regardless of scheme updates.

---

## Concurrency & Collision Safety

### Sequence Atomicity

The sequence counter uses `SELECT ... FOR UPDATE` to prevent duplicate numbers during concurrent lease creation or bulk imports:

```go
func (r *SequenceRepo) NextSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string) (int64, error) {
    var val int64
    err := r.db.WithContext(ctx).Raw(`
        INSERT INTO tenant.lease_sequence_counters (tenant_id, scope_key, next_value, updated_at)
        VALUES (?, ?, 1, NOW())
        ON CONFLICT (tenant_id, scope_key)
        DO UPDATE SET next_value = tenant.lease_sequence_counters.next_value + 1, updated_at = NOW()
        RETURNING next_value - 1
    `, tenantID, scopeKey).Scan(&val).Error
    return val, err
}
```

This is an `UPSERT + RETURNING` pattern — no separate SELECT/UPDATE, single atomic statement. Works correctly under concurrent bulk imports.

### Collision Detection

Before saving a new scheme, the preview endpoint checks for potential collisions:
- Generate the first N numbers (e.g., 100) from the proposed scheme
- Query `SELECT lease_number FROM rental.leases WHERE tenant_id = ? AND lease_number IN (?)`
- Return any matches as `conflicts` in the response
- The UI warns the user if collisions are found

---

## Key Files

| File | Role |
|------|------|
| `internal/modules/rental/domain/lease.go` | `NewLease()` — accept generator + scheme |
| `internal/modules/rental/domain/lease_numbering.go` | New — scheme types, generator interface |
| `internal/modules/rental/infrastructure/repositories/lease_numbering_repo.go` | New — scheme CRUD, sequence counter |
| `internal/modules/rental/application/services/lease_numbering_service.go` | New — preview, validation, confirm |
| `internal/modules/rental/presentation/handlers/lease_numbering_handler.go` | New — API endpoints |
| `internal/modules/tenant/domain/tenant.go` | Add `LeaseNumberingConfirmed` field |
| `internal/infrastructure/database/migrations/YYYYMMDD_lease_numbering.sql` | Schema + default seed |
| `frontend/.../settings/LeaseNumberingSettings.vue` | New — template builder UI |
| `frontend/.../import/ImportConfirmNumbering.vue` | New — pre-import confirmation modal |
