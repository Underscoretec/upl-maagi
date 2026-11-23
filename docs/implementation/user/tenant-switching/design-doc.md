# Multi-Tenant User Authentication & Tenant Switching

## Problem Statement

MAAGI supports multi-tenant architecture where each agency is a separate tenant. A single person (identified by email) can be registered as a user in **multiple tenants** — for example, an owner like Koutouan Tchimou who has properties managed by both AGIRE Group SARL and UAT LLC.

### Current Behavior (Broken)

| Scenario | What Happens | Expected |
|----------|-------------|----------|
| Password login with multi-tenant email | `FindByEmailGlobal()` returns the **first** DB row (non-deterministic) | User selects which agency to log into |
| Magic link request without `tenant_id` | Same `FindByEmailGlobal()` first-match issue | User selects which agency |
| Post-login tenant switching | Only available to **system admins** via `CrossTenantAccess` grants | Any multi-tenant user can switch |
| Auth discovery (`POST /auth/discover`) | Returns auth methods but **no tenant information** | Returns list of associated tenants |

### Impact

- Users with accounts in multiple agencies are randomly logged into whichever tenant the DB returns first
- No UI exists for selecting a tenant at login time
- No mechanism for regular users to switch tenants after login
- Magic links are silently bound to a non-deterministic tenant

---

## Architecture Overview

### Current Auth Flow

```
┌──────────┐     POST /auth/login          ┌───────────────────────┐
│ Frontend  │  ──────────────────────────►  │  AuthenticationService │
│ LoginView │     { email, password }       │                       │
└──────────┘                                │  FindByEmailGlobal()  │
                                            │  → Returns FIRST row  │
                                            │  → JWT with tenant_id │
                                            └───────────────────────┘
```

### Proposed Auth Flow

```
┌──────────┐     POST /auth/discover        ┌───────────────────────┐
│ Frontend  │  ──────────────────────────►   │  DiscoveryService     │
│ LoginView │     { email }                 │                       │
└──────────┘                                │  FindAllByEmail()     │
      │                                     │  → Returns tenant[]   │
      │         { tenants: [...] }          └───────────────────────┘
      │  ◄──────────────────────────────
      │
      │  (if tenants.length > 1)
      ▼
┌──────────────┐
│ TenantSelect │  User picks agency
│   Modal      │
└──────────────┘
      │
      │  POST /auth/login
      │  { email, password, tenant_id }
      ▼
┌──────────────────────────┐
│  AuthenticationService   │
│  FindByEmail(tenant_id)  │
│  → JWT for chosen tenant │
└──────────────────────────┘
```

---

## Detailed Design

### Phase 1: Backend — Multi-Tenant Discovery & Login

#### 1.1 New Repository Method: `FindAllByEmail`

**File:** `internal/modules/user/domain/repositories.go`

Add to `UserRepository` interface:

```go
// FindAllByEmail returns all users across tenants with the given email.
// Used during login to detect multi-tenant membership.
FindAllByEmail(ctx context.Context, email domain.Email) ([]*User, error)
```

**Implementation** in `internal/modules/auth/infrastructure/repositories/user_repository.go`:

```go
func (r *UserRepository) FindAllByEmail(ctx context.Context, email domain.Email) ([]*User, error) {
    var users []*User
    err := r.db.WithContext(ctx).
        Preload("PrimaryRole").
        Where("email = ? AND status = 'active'", email.String()).
        Find(&users).Error
    if err != nil {
        return nil, fmt.Errorf("failed to find users by email: %w", err)
    }
    return users, nil
}
```

#### 1.2 Enhanced Discovery Response

**File:** `internal/modules/auth/application/services/discovery_service.go`

Extend `DiscoverResponse` to include tenant membership:

```go
type TenantOption struct {
    TenantID   string `json:"tenant_id"`
    TenantName string `json:"tenant_name"`
    TenantLogo string `json:"tenant_logo,omitempty"`
    UserRole   string `json:"user_role"` // e.g., "owner", "agency_manager"
}

type DiscoverResponse struct {
    IdentifierType    string         `json:"identifier_type"`
    DisplayName       string         `json:"display_name"`
    AvailableMethods  []AuthMethod   `json:"available_methods"`
    RecommendedMethod string         `json:"recommended_method"`
    UserHint          string         `json:"user_hint,omitempty"`
    Tenants           []TenantOption `json:"tenants,omitempty"`     // NEW
    RequiresSelection bool           `json:"requires_selection"`     // NEW
}
```

When `FindAllByEmail` returns multiple users, populate `Tenants` and set `RequiresSelection = true`. For each user, resolve their tenant name and primary role's UI profile to show meaningful labels (e.g., "AGIRE Group SARL — Owner").

**Security note:** Only return tenant info if the user has been partially authenticated (email exists). The discovery endpoint already returns a generic "Welcome back" hint for existing users, so returning tenant names for a valid email does not increase the attack surface meaningfully. If stricter security is desired, the tenant list can be returned only after password verification (see Phase 1.3).

#### 1.3 Login with Explicit `tenant_id`

**File:** `internal/modules/auth/application/services/authentication_service.go`

Extend `LoginRequest`:

```go
type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
    TenantID string `json:"tenant_id" validate:"omitempty,uuid"` // NEW — optional
}
```

Modify `Login()`:

```go
func (s *AuthenticationService) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
    email, _ := domain.NewEmail(req.Email)

    var user *User
    if req.TenantID != "" {
        // Explicit tenant — look up user in that specific tenant
        tenantID, _ := domain.ParseID(req.TenantID)
        user, err = s.userRepo.FindByEmail(ctx, email, tenantID)
    } else {
        // Legacy path — single-tenant or auto-detect
        users, _ := s.userRepo.FindAllByEmail(ctx, email)
        if len(users) == 1 {
            user = users[0]
        } else if len(users) > 1 {
            // Return a special error prompting tenant selection
            return nil, ErrMultipleTenantsFound
        } else {
            return nil, ErrInvalidCredentials
        }
    }
    // ... rest of login flow unchanged
}
```

New sentinel error:

```go
var ErrMultipleTenantsFound = errors.New("multiple_tenants_found")
```

Handler maps this to HTTP 409 with a JSON body containing the tenant list, so the frontend can show the selector.

#### 1.4 Magic Link with Tenant Selection

**File:** `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`

The `RequestMagicLink` handler already accepts an optional `tenant_id`. The change is in the fallback path (lines 73-88): instead of `FindByEmailGlobal()`, use `FindAllByEmail()`:

```go
} else {
    users, err := h.userRepo.FindAllByEmail(c.Request.Context(), email)
    if len(users) == 1 {
        tenantID = users[0].GetTenantID()
    } else if len(users) > 1 {
        // Return 409 with tenant list — frontend must re-request with tenant_id
        tenantOptions := buildTenantOptions(users)
        presentation.SendErrorResponseWithCode(c, http.StatusConflict, "tenant_selection_required",
            "Multiple organizations found. Please select one.", tenantOptions)
        return
    }
}
```

### Phase 2: Frontend — Tenant Selection UI

#### 2.1 Auth Discovery Enhancement

**File:** `frontend/maagi-ui/src/services/authDiscovery.service.ts`

Update the discovery response type and handling:

```typescript
interface DiscoverResponse {
  identifier_type: string
  available_methods: AuthMethod[]
  recommended_method: string
  tenants?: TenantOption[]
  requires_selection?: boolean
}

interface TenantOption {
  tenant_id: string
  tenant_name: string
  tenant_logo?: string
  user_role: string
}
```

#### 2.2 Tenant Selection Modal Component

**File:** `frontend/maagi-ui/src/features/auth/components/TenantSelectModal.vue`

A modal that appears when `requires_selection` is true or when login returns `multiple_tenants_found`:

```
┌─────────────────────────────────────┐
│  Select Your Organization           │
│                                     │
│  ┌─────────────────────────────┐    │
│  │ 🏢 AGIRE Group SARL        │    │
│  │    Role: Property Owner     │    │
│  └─────────────────────────────┘    │
│                                     │
│  ┌─────────────────────────────┐    │
│  │ 🏢 UAT LLC                  │    │
│  │    Role: Property Owner     │    │
│  └─────────────────────────────┘    │
│                                     │
└─────────────────────────────────────┘
```

The selected `tenant_id` is passed to the login or magic link request.

#### 2.3 Post-Login Tenant Switcher

**File:** `frontend/maagi-ui/src/components/TenantSwitcher.vue`

For users who are logged in and have access to multiple tenants, show a dropdown in the app header (next to the existing tenant name display) that allows switching without logging out.

Backend: Extend `TenantSwitchingService.SwitchTenant()` to allow non-system users who have the same email in multiple tenants. The verification changes from checking `CrossTenantAccess` grants to checking if the same email exists as an active user in the target tenant:

```go
// For non-system users: check if same email exists in target tenant
targetUser, err := s.userRepo.FindByEmail(ctx, user.Email, targetTenantID)
if err != nil || targetUser == nil {
    return nil, fmt.Errorf("you do not have an account in the target organization")
}
// Generate token with targetUser's roles/permissions (not the source user's)
return s.generateSwitchResponse(ctx, targetUser, targetTenantID, primaryTenantID)
```

### Phase 3: User Experience Polish

#### 3.1 Remember Last Tenant

Store the last selected `tenant_id` in `localStorage` per email. On subsequent logins, pre-select that tenant (but still show the selector if multiple exist).

#### 3.2 Magic Link Email Content

When a multi-tenant user requests a magic link, include the tenant name in the email body:

> "Click here to sign in to **AGIRE Group SARL**"

This prevents confusion if the user has accounts in multiple agencies.

#### 3.3 Tenant Badge in Header

Update the app header to show the current tenant name prominently (already exists as `AGIRE Group SARL` in the top-right). Add a subtle switch icon next to it if the user has multiple tenants.

---

## Database Changes

**No schema migrations required.** The existing `user_management.users` table already supports the same email across different `tenant_id` values. The `FindAllByEmail` query simply removes the `LIMIT 1` / `First()` constraint.

---

## System / Platform Admin Cross-Tenant Access

System administrators (users in the system tenant `00000000-0000-0000-0000-000000000001`) retain their existing **cross-tenant access** mechanism unchanged. This is a separate, more powerful access model:

| Capability | Regular Multi-Tenant User | System / Platform Admin |
|-----------|--------------------------|------------------------|
| **How access is determined** | Same email exists as active user in multiple agency tenants | `CrossTenantAccess` grants in `user_management.cross_tenant_access` table |
| **Switching mechanism** | `FindAllByEmail()` — checks email match | `CrossTenantAccessRepository.FindByUserAndTarget()` — checks explicit grant |
| **JWT on switch** | Minted with the **target tenant user's** roles/permissions | Minted with enhanced claims (`EnhancedJWTClaims`) including `is_system_user`, `cross_tenant_access[]` |
| **Permissions in target tenant** | Only the permissions assigned to the user in that tenant | System-level permissions + any grant-specific overrides |
| **Available tenants** | Only tenants where user has an active account | Primary system tenant + all tenants with active `CrossTenantAccess` grants |
| **Who can grant access** | Self-service (account exists in tenant) | Platform admin creates `CrossTenantAccess` grants |

Both mechanisms coexist in `TenantSwitchingService.SwitchTenant()`:
1. If switching to primary tenant → always allowed
2. If user is non-system and has accounts in multiple tenants → `FindAllByEmail` check
3. If user is from system tenant → `CrossTenantAccess` grant check

The `GetAvailableTenants` endpoint also merges both sources: email-based multi-tenant accounts and cross-tenant access grants.

---

## Security Considerations

1. **Tenant enumeration**: The discovery endpoint already reveals a "Welcome back" hint for existing emails. Returning tenant names for authenticated users is acceptable. For stricter security, defer tenant list to after password verification.
2. **Cross-tenant token leakage**: When switching tenants, mint a **new JWT** with the target tenant's user ID, roles, and permissions — never reuse the source user's claims.
3. **Rate limiting**: Apply existing rate limits to the discovery endpoint to prevent email enumeration attacks.
4. **Audit logging**: Log all tenant switches with source and target tenant IDs for compliance.

---

## API Contract Changes

### `POST /api/v1/auth/discover` (Enhanced)

**Request:** unchanged

**Response** (new fields):
```json
{
  "data": {
    "identifier_type": "email",
    "available_methods": ["password", "magic_link"],
    "recommended_method": "password",
    "requires_selection": true,
    "tenants": [
      {
        "tenant_id": "550e8400-...",
        "tenant_name": "AGIRE Group SARL",
        "user_role": "owner"
      },
      {
        "tenant_id": "660f9500-...",
        "tenant_name": "UAT LLC",
        "user_role": "owner"
      }
    ]
  }
}
```

### `POST /api/v1/auth/login` (Enhanced)

**Request** (new optional field):
```json
{
  "email": "tchimou@example.com",
  "password": "...",
  "tenant_id": "550e8400-..."
}
```

**Error response** when `tenant_id` omitted and multiple tenants found (HTTP 409):
```json
{
  "error": "multiple_tenants_found",
  "message": "Multiple organizations found. Please select one.",
  "details": {
    "tenants": [
      { "tenant_id": "...", "tenant_name": "AGIRE Group SARL", "user_role": "owner" },
      { "tenant_id": "...", "tenant_name": "UAT LLC", "user_role": "owner" }
    ]
  }
}
```

### `POST /api/v1/auth/magic-link/request` (Enhanced)

Same pattern: if `tenant_id` is omitted and multiple tenants are found, return HTTP 409 with tenant list.

### `POST /api/v1/auth/switch-tenant` (Relaxed)

Currently restricted to system admins. Extend to allow any user whose email exists as an active user in the target tenant.

### `GET /api/v1/auth/available-tenants` (Enhanced)

Currently returns tenants based on `CrossTenantAccess` grants (system admins only). Extend to also return tenants where the user's email has an active account.

---

## Backward Compatibility

- All changes are **additive** — existing single-tenant users experience no change
- `tenant_id` in login request is optional — omitting it works for single-tenant users
- Discovery response gains new fields; existing consumers ignore unknown fields
- Magic link flow is unchanged for single-tenant users
- Frontend must be deployed before backend to avoid showing raw 409 errors
