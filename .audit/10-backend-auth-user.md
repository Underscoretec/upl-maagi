# Phase 1 — backend slice `auth-user` (auth, user, audit, both auth middlewares, authz, role templates)

## Status: complete

Commit audited: `4a1761f32`. Static audit only. Secret values are never shown; the default JWT literal is written `<DEFAULT_JWT>` (begins `your…`). The deployment side of L1/L2 is in `10-backend-l1l2-env.md` (ENV-01..ENV-05) and is referenced, not repeated. Related findings by other agents are referenced by ID: TEN-01/07/10/12/13 (`10-backend-tenant-dbcontext.md`), AZB-06/07/08 (`10-backend-authz-sweep-b.md`), AZA-11 (`10-backend-authz-sweep-a.md`).

## 1. Scope covered

- **Middlewares**: A `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` (RequireAuth, RequirePermission/decidePermission, RequireAuthWithQueryToken, CORS); B `internal/shared/presentation/middleware/auth.go`; `TenantContextMiddleware` and `isSystemAdmin`/`SystemAdminOnlyMiddleware` (only as far as they consume role strings).
- **Auth module**: routes (`auth/interfaces/http/routes.go`), handlers (auth, magic link, passkey, OTP, password reset, discovery, tenant switching), services (authentication, registration, magic link, passkey, OTP, password reset, tenant switching, discovery, legacy AuthorizationService), domain tokens (magic link, OTP, reset token, passkey session), repos (all on SuperPgxPool).
- **User module**: wired routes only (`cmd/api/bootstrap/modules/user.go:303-616`): `/users*`, `/roles*`, `/role-assignments*`, `/users/invitations*`, `/invitations*` (auth + public validate/accept); RoleManagementService, UserService, TeamInvitationService (create/accept), InvitationFacade, role/user/permission repos, `user_role_validator.go`.
- **Authz**: `internal/shared/authz/*` (Casbin model, loader, shadow/enforce, superuser list), `persona` (sign-in gate only).
- **Role templates**: `configs/roles/real-estate-*.yaml`, `configs/reference/system_tenant.json` + `internal/infrastructure/seed/system_tenant.go`; baseline `identity.*` constraints and the six `platform_admin_*` policies.
- **Config**: `internal/shared/config/config.go` (JWT secret, CORS origins).
- **Audit module**: `AuditMiddleware`, `AuditService.RecordEvent`, `PostgresAuditRepository.RecordEvent`.
- **Skipped**: dead code (`user/presentation/*` handlers and routes, `user/interfaces/http/routes/role_routes.go`) beyond confirming it is unwired; gRPC role/user services (L9, other slice); `config.role_template_*` DB catalog and `role_catalog.go` were not compared line-by-line with the YAML (the authz consequence below does not depend on it).

## 2. Summary

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| AUTH-01 | Critical | AuthN/Tenant | Public `POST /auth/register` takes `tenant_id` + `initial_role_slug` from the body → anyone creates an active `platform_admin` in the system tenant (or `agency_owner` in any agency) when self-signup is on | Confirmed (flag-gated) |
| AUTH-02 | Critical | AuthZ/Tenant | **L1 chain**: an agency owner/admin renames their own role to `Platform Administrator` (or creates slug `platform_admin`/`system_admin`) → platform-admin RLS policies, `SystemAdminOnly` routes, Casbin allow-all | Confirmed (gates/GUC) · Likely (per-handler cross-tenant effects) |
| AUTH-03 | Critical | AuthN | Public passkey registration attaches a new credential to any `user_id` from the body → account takeover of any user whose UUID is known | Confirmed (binding) · Likely (login step) |
| AUTH-04 | Critical | AuthN | **L2 chain (code side)**: A and B accept any HS-signed token with self-asserted `user_id`/`tenant_id`/`roles`; no session, user, `iss`/`aud` check; `exp` optional; under A a forged `roles:["platform_admin"]` passes every `RequirePermission` even for a non-existent user | Confirmed (code) · depends on secret exposure (ENV-01/02) |
| AUTH-05 | High | AuthZ | Any authenticated user (renter, owner) can create staff invitations with any role, including `agency_owner`, and accept them → in-tenant takeover (and, via AUTH-02, platform takeover) | Confirmed |
| AUTH-06 | High | AuthZ | `PATCH /users/:id` is auth-only: renter/owner tokens can suspend, deactivate, reactivate or rename any user of the agency, including the owner | Confirmed |
| AUTH-07 | High | AuthZ | Role create/update accept any name/slug (no reserved list, per-tenant uniqueness only), allow renaming, skip category checks for `external`/`service`; `AssignRole` bypasses the domain validator's `platform_admin` rule; `validate:` tags are never enforced | Confirmed |
| AUTH-08 | High | AuthZ | Platform authority is derived from free-text role strings in the token (Casbin superuser list matched against names *and* slugs, `isSystemAdmin` name list, RLS `= 'Platform Administrator'`) instead of system-tenant membership | Confirmed |
| AUTH-09 | Medium | AuthZ | Casbin catalog: system-tenant role copies are loaded into the global domain `*` (their grants apply to every tenant's same-slug role), the enforcer is built once at startup and never refreshed, and decisions use token claims (legacy DB error discarded) | Confirmed |
| AUTH-10 | Medium | AuthZ | Agency staff directory, role catalog and pending invitations readable by renter/owner tokens; invitations revocable/resendable by them (feeds AUTH-03 with user IDs) | Confirmed |
| AUTH-11 | Medium | AuthZ | Agency admin can promote self or others to `agency_owner`, edit/rename the owner role and create roles of any `organization_level` (no hierarchy enforcement on create/assign) | Confirmed |
| AUTH-12 | Medium | AuthN/DoS | Password-reset confirm bcrypt-scans the 100 newest tokens of all tenants; each wrong guess burns an attempt on every live token → 10 anonymous requests disable all resets | Confirmed |
| AUTH-13 | Medium | Secrets/Logging | Reset URLs and invitation tokens in event payloads (outbox + NATS), reset token in `audit.audit_events` metadata (`query` not masked), OTP code logged when SMS is unset | Confirmed |
| AUTH-14 | Medium | Enumeration | `/auth/discover` and `/auth/magic-link/request` reveal account existence and, for multi-tenant emails, tenant IDs/names/roles without authentication | Confirmed |
| AUTH-15 | Medium | AuthN | No per-account login throttling or lockout (only edge per-IP limits); password minimum is 6 on reset/activate/change vs 8 on register/accept | Confirmed (code) · edge config Needs verification |
| AUTH-16 | Medium | AuthZ | Role-claim inconsistencies: login tokens carry names+slugs, tenant-switch tokens names only (Casbin then denies; sysadmin loses superuser after switch); A uses `Roles[0]` and B uses `role` for the RLS GUC, which can differ | Confirmed |
| AUTH-17 | Low | Error handling | 39 auth/user handler 500s return raw `err.Error()` in `details` (same pattern as TEN-10) | Confirmed |
| AUTH-18 | Low | CORS (L3) | Engine-wide reflective `CORS()` with credentials; low real exposure because the backend issues no cookies and the allow-list middleware answers every preflight first | Confirmed |
| AUTH-19 | Low | Session | Logout/refresh don't revoke access tokens; refresh rotation has no reuse detection; access and refresh JWTs share the key with no `typ` | Confirmed |
| AUTH-20 | Low | AuthN | Passkey and magic-link logins skip the tenant suspended/inactive check that password login and refresh perform | Confirmed |
| AUTH-21 | Low | AuthZ | `UserClaims.HasRole` returns true for every role check when the user holds a role named `admin` (agency-creatable) | Confirmed |
| AUTH-22 | Low | AuthN | OTP: unauthenticated SMS send to any number (per-number limit only → SMS pumping); OTP login is a stub that never authenticates | Confirmed |
| AUTH-23 | Low | Tokens | Magic-link and invitation tokens stored in plaintext; magic-link single-use is read-then-write (no atomic consume) | Confirmed |
| AUTH-24 | Info | Tokens (L13) | `wizard-status/:correlation_id` re-serves access+refresh tokens to any holder of the UUIDv4 for the cache TTL; in-memory cache; SSE sets `ACAO: *` | Confirmed |
| AUTH-25 | Info | Dead/retired code | UnifiedAuthorizationService retired; cross-tenant access grants have no HTTP surface; audit HTTP handlers and `user/presentation/*` handlers unwired | Confirmed |

Counts: **Critical 4 · High 4 · Medium 8 · Low 7 · Info 2** (25).

### L1+L2 chain verdict (3 lines)
1. **L1 is real and needs no forged token**: an agency owner/admin (`roles:*`) can `PUT /api/v1/roles/{own role}` `{"name":"Platform Administrator"}`; after refresh the token's `Roles[0]`/`role` become that name → RLS `platform_admin_*` (cross-tenant SELECT users/roles/audit, UPDATE/DELETE organizations), `SystemAdminOnly` (`/admin/tenants` list/update/delete/suspend) and the suspended-tenant exemption; a slug/name `platform_admin`/`system_admin` also gives Casbin allow-all. Combined with AUTH-05 (renter → agency_owner) or AUTH-03 (passkey ATO) any tenant user can reach it. **Critical, Confirmed** (upgrades TEN-01 from Likely).
2. **L2 code side**: A (main `AuthService`) and B use the same secret source (`JWT_SECRET`, identical `<DEFAULT_JWT>` fallback; Vault path also `os.Setenv`s it). They diverge only when `SERVER_ENV`≠development and the secret is missing (A forgeable, B returns 500 — staging, ENV-01). Fail-fast happens only for `SERVER_ENV=production`.
3. With the default secret, a self-made token `{user_id:any-uuid, tenant_id:victim, roles:["Platform Administrator","platform_admin"]}` (no `exp` needed) passes A and every `RequirePermission`, sets the platform GUC and passes `SystemAdminOnly`; on B groups it gives any tenant's ungated routes. **Critical, Confirmed in code; exposure depends on ENV-01/ENV-02.**

### L3 cookie verdict (2 lines)
The backend sets **no cookies at all** (no `SetCookie`/`http.Cookie` in `internal/**`/`cmd/**`; the only cookie read is in unwired code); the refresh token is accepted only from the JSON body, access tokens only from `Authorization` or `?token=` (SSE/WS/file-inline). The reflective `CORS()` therefore exposes nothing a cross-origin page couldn't already fetch without credentials, and preflighted requests are answered by the allow-list middleware first → **Low**.

## 3. Findings

### AUTH-01 | Critical | AuthN/Tenant | Public `POST /api/v1/auth/register` creates an active user in any tenant with any role — including `platform_admin` in the system tenant
**Evidence:** `auth/interfaces/http/routes.go:23` (public). `auth_handler.go:167-211`: only gate is `IsSelfSignupEnabled()`; binds `RegisterUserRequest{TenantID, InitialRoleSlug, RoleNames}` (`types.go:40-49`). `registration_service.go:77-92`:
```go
role, err := s.roleRepo.FindBySlug(ctx, req.TenantID, req.InitialRoleSlug) // roleRepo = NewSuperRoleRepository (RLS bypass, bootstrap/modules/auth.go:98)
...
if err := user.AddRole(*role); err != nil {   // validator rule 3 only blocks platform_admin OUTSIDE the system tenant (user_role_validator.go:62)
```
`user.go:75` new users are `UserStatusActive`; `RoleNames` → `FindByName` across all tenants (`registration_service.go:152-169`). Flag: `self_signup_enabled: false` (`configs/features/feature_flags.json:27`), env `SELF_SIGNUP_ENABLED` (`feature_flags.go:170`) — the same flag that enables agency self-registration (`tenant_handler.go:64`, `magic_link_handler.go:230`).
**Impact:** When an operator turns on agency self-signup, an anonymous caller registers `{tenant_id:"00000000-…-0001", initial_role_slug:"platform_admin"}` with a fresh email and logs in as Platform Administrator (Casbin allow-all, `SystemAdminOnly`, platform RLS). With any agency's tenant_id + `agency_owner`, they take over that agency.
**Confidence:** Confirmed (route → handler → service → RLS-bypass repo → `UserTxWriter` in the target tenant's tx). Exposure depends on the flag.
**Suggested direction:** Remove this endpoint or make it derive tenant and role server-side (never from an unauthenticated body); agency signup should only go through tenant registration.

### AUTH-02 | Critical | AuthZ/Tenant | L1 chain: agency owner/admin turns their own token into a platform-admin token
**Evidence (call path):**
1. Gate: `bootstrap/modules/user.go:385,388,398` — `POST /roles` (`roles:create`), `PUT /roles/:id` (`roles:update`), `POST /role-assignments` (`roles:assign`); `agency_owner`/`agency_admin` hold `roles:*` (`configs/roles/real-estate-professional.yaml:40,104`).
2. Rename: `role_management_service.go:234-285` `UpdateRole` → `role.Name = req.Name` with no reserved-name check and no tenant check (relies on RLS); category `agency` only requires the caller to hold `agency_owner|admin|manager` (`:589-598`). Or create: `:100-190` with free `Name`/`Slug`; `UNIQUE (tenant_id, slug)` only (`baseline:14706`).
3. Token: on refresh/login `getUserRoles` emits each role's **name then slug** (`authentication_service.go:568-591`); roles are ordered by role `created_at` (`users.sql:106-111`), so the founding owner's (often only) role is first; `Role` = primary or first role **name** (`:553-566`).
4. GUC: A sets `role = claims.Roles[0]` (`auth_middleware.go:132-139`); B sets `role = claims["role"]` (`auth.go:96-112`); `TenantContextMiddleware` writes it to `app.current_user_role` (`tenant_context.go:54-59` → `pgx_unit_of_work.go:44`).
5. Grants (all permissive, OR'd with `tenant_isolation`): `platform_admin_readonly` SELECT on `identity.users` (incl. `password_hash` column), `identity.roles`, `audit.audit_events`, `tenant.organizations`; `platform_admin_update`/`platform_admin_delete` on `tenant.organizations` (`baseline:25977,26649,26655,27977,27983,27989`), all `USING (app.current_user_role() = 'Platform Administrator')`.
6. `isSystemAdmin` (`data_access.go:296-305`: `Platform Administrator`, `System Admin`, `system_admin`, …) → `SystemAdminOnlyMiddleware` (`:450-490`) passes → `/api/v1/admin/tenants` list/search/get/`PUT`/`DELETE`/`PATCH` (suspend/activate/reset) (`tenant_routes.go:27-67`), whose repo runs in the request's RLS tx (`tenant_repository.go:96,117,188` `inCtxRLSTx`) where the platform policies now apply; plus `/admin/config`, outbox DLQ, workflows, scheduling admin, platform health. It also exempts the caller from the suspended-tenant check (`tenant_context.go:70-92`, TEN-12).
7. A slug **or name** `platform_admin`/`system_admin` (create a role, or rename to that name) also triggers Casbin's superuser short-circuit (`shadow.go:335-339`, `policy.go:28-33`) → every `RequirePermission` passes.
**Impact:** Any agency owner/admin — and via AUTH-05/AUTH-03 any renter/owner — lists, edits, suspends or deletes every agency, reads other tenants' users/roles/audit trail wherever a query relies on RLS alone (e.g. `GET /users/:id/permissions` has no tenant check), and can insert `identity.user_roles` rows for other tenants' users through `POST /role-assignments` (`identity.user_roles` is `USING (true)`, TEN-07; `AssignRole` finds user and role through the widened SELECT, `role_management_service.go:338-356`).
**Confidence:** Confirmed for steps 1-7 (gates, claim construction, GUC, policies, SystemAdminOnly). Likely for the per-handler outcome of each `/admin/*` handler (tenant slice). Note: Casbin is built once at startup (AUTH-09), so for an agency created after the last restart `roles:update` is denied until the next restart.
**Suggested direction:** Derive platform authority from system-tenant membership/role IDs (server-side), never from role display names or token strings; reserve platform names/slugs; set the GUC from a server-side mapping.

### AUTH-03 | Critical | AuthN | Passkey registration binds the credential to any `user_id` in the request body
**Evidence:** `auth/interfaces/http/routes.go:53-56` (public). `passkey_service.go:111-165` `BeginRegistration` requires only a non-empty `invitation_token` (never validated). `passkey_handler.go:131-170` `FinishRegistration` reads `user_id`, `tenant_id` from the body; `passkey_service.go:271-385` verifies the WebAuthn attestation against the session's *random* user handle and then:
```go
passkeyCredential, err := authDomain.NewPasskeyCredential(userID, tenantID, credential, credentialName) // userID from body
```
No check that the session's email/invitation belongs to that user. `BeginLogin`/`FinishLogin` (`:417-777`) load all active credentials of the user (or resolve the user from the response's `userHandle` in discoverable mode) and issue tokens + a session.
**Impact:** Anyone who knows a user's UUID registers their own authenticator on that account and logs in as them — agency owner, finance staff, or the platform sysadmin. UUIDs are readily available to any tenant user (`GET /api/v1/users`, AUTH-10) and in many API payloads (`created_by`, `invited_by`).
**Confidence:** Confirmed for the missing binding. The login step is Likely: it needs a client that returns an empty or chosen `userHandle` (unsigned field), which a software authenticator does.
**Suggested direction:** Bind the registration session to a validated invitation (or authenticated user) and take user/tenant from the session, never from the body.

### AUTH-04 | Critical | AuthN | L2 chain (code side): self-asserted claims, no server-side session/user check, optional expiry
**Evidence:**
- Secret sources: A — `config.go:150` `getEnv("JWT_SECRET", <DEFAULT_JWT>)` → `bootstrap/modules/auth.go:127,145` and `register_routes.go:473` (tenant switching) → `authentication_service.go:482-499`; B — `auth.go:160-176` (`JWT_SECRET`, else `<DEFAULT_JWT>` when `SERVER_ENV`/`APP_ENV` is empty or `development`, else `""` → 500). Vault sets both (`config.go:562-567`). Only guard: `config.go:229` (`SERVER_ENV == "production"`). No other JWT verifiers for user tokens (`grep jwt.Parse`: only A, B, gRPC service tokens with `GRPC_SERVICE_JWT_SECRET`, and unwired `user/presentation/middleware`).
- A accepts any `SigningMethodHMAC` token; requires `user_id`/`tenant_id` to parse as UUIDs; no `iss`/`aud`/`typ`/`sub`; golang-jwt v5.3.0 does not require `exp` unless `WithExpirationRequired` (not used) → a token without `exp` never expires. Access tokens carry no `session_id`; no DB lookup in `RequireAuth`.
- `decidePermission` (`auth_middleware.go:200-224`) calls the legacy DB check first but returns Casbin's decision whenever it is decided, discarding the legacy error (user not found / inactive). With `roles` containing `platform_admin` the superuser short-circuit allows everything, before and independent of the enforcer.
- B: no `user_id`/`tenant_id` format check, sets `tenant_id`, `role` (→ GUC) straight from claims; `RequirePermission` under B falls back to the legacy check by `user_id` (AZB-06).
**Impact:** With the public default secret (staging per ENV-01, any copy of `.env.example` per ENV-02) an attacker mints `{user_id:<any uuid>, tenant_id:<victim>, roles:["Platform Administrator","platform_admin"], role:"Platform Administrator"}` without `exp`: full access to every A route of any tenant (all `RequirePermission` pass), platform RLS policies, `SystemAdminOnly`; on B groups, every ungated route of any tenant (AZB-01..04). Even with a strong secret, logged-out, deactivated or role-stripped users keep access for the 24h token life on all A routes (Casbin uses claims) — AZB-07 covers B.
**Confidence:** Confirmed (code); real-world exposure depends on secret provisioning (ENV-01/02).
**Suggested direction:** Remove the literal fallback (ENV-02), require `exp` and an `iss`/`aud`/`typ`, bind access tokens to a session checked against a cached revocation list, and resolve roles server-side.

### AUTH-05 | High | AuthZ | Any authenticated user can invite a new `agency_owner` (or any role)
**Evidence:** `bootstrap/modules/user.go:596-603` — `POST /api/v1/invitations`, `/bulk`, `PATCH /:id`: `RequireAuth` + `TenantContextMiddleware` only. `invitation_handler.go` → `InvitationFacade.Create` (`invitation_facade.go:229-286`) → `TeamInvitationService.CreateInvitation` (`team_invitation_service.go:291-430`): checks only that the role slug exists in the tenant (`:311`); no check of the inviter's role, permission or level. Quota exempts `agency_owner` (`:633`). `AcceptInvitation` (`:500+`) creates the user with that role from the token emailed to the invited address.
**Impact:** A renter or owner invites their own second email as `agency_owner`, accepts, and controls the agency (all data, payments, bank details); with AUTH-02 this continues to platform admin. Vendors have no token (persona sign-in gate) unless also staff.
**Confidence:** Confirmed.
**Suggested direction:** Gate invitation endpoints on a `users:invite`-type permission and refuse roles above the inviter's level.

### AUTH-06 | High | AuthZ | `PATCH /api/v1/users/:id` lets any tenant user change any user's status and profile
**Evidence:** `bootstrap/modules/user.go:359` (auth-only). `user_handler.go:316-457`: only same-tenant check; `UserService.UpdateUser` (`user_service.go:223-292`) applies `first_name/last_name/phone/status` (`active|inactive|suspended|pending`) without any authority check. Role changes go through `RemoveRole`/`AssignRole`, which block agency roles for non-staff but have no check for `external`/`service` roles (`role_management_service.go:603-633`).
**Impact:** A renter/owner can suspend or deactivate the agency owner and all staff (lock-out; password login refuses non-active users), reactivate suspended accounts, or rewrite names/phones of any colleague; can attach external-persona roles to any user (confining staff to persona routes).
**Confidence:** Confirmed.
**Suggested direction:** Require `users:write` (and level checks) for changes to other users; allow only profile fields on self.

### AUTH-07 | High | AuthZ | Role create/update/assign accept privileged names, slugs and categories
**Evidence:** `role_management_service.go:66-78` — `validate:"oneof=…,min=…"` tags, but gin's `ShouldBindJSON` only honours `binding:` and no `SetTagName` exists → not enforced (DB `CHECK`s on category/ui_profile remain). `:549-574` checks only `system` and `agency` categories; `external`/`service` roles are unchecked; no reserved names/slugs (`Platform Administrator`, `System Admin`, `platform_admin`, `system_admin`, `admin`). `:250-252` rename allowed for any non-system role. `AssignRole` (`:326-375`) inserts via `userRepo.AddRole` and never calls `ValidateUserRoleAssignment` (whose rule 3 forbids `platform_admin` outside the system tenant, `user_role_validator.go:61-73`). `CreateRole` permission assignment uses the RLS-scoped `FindBySlug` (`:637`), so global permissions such as `*:*` are silently skipped — it does not block escalation, because escalation goes through strings (AUTH-08).
**Impact:** Enables AUTH-02; also lets owners create `organization_level` 0 roles and `admin`-named roles (AUTH-21).
**Confidence:** Confirmed.
**Suggested direction:** Reserve platform names/slugs globally, enforce request validation, and route all assignments through the domain validator.

### AUTH-08 | High | AuthZ | Platform authority comes from free-text role strings in the token
**Evidence:** Casbin `DecideGlobal` allows everything if *any* token role string is in `{platform_admin, platform_administrator, system_admin, system_administrator}` (`shadow.go:335-339`) — the token contains role **names** as well as slugs, so a role *named* `system_admin` qualifies; `LoadRolePolicies` adds a global allow-all for any role whose slug is in that set, whatever its tenant (`enforcer.go:49-54`). `isSystemAdmin` matches names (`data_access.go:296-305`). RLS matches the GUC string `'Platform Administrator'` (AUTH-02 step 5). `tenant.is_platform_admin()` (`baseline:2124`) is defined but unused.
**Impact:** Three independent platform-admin checks are satisfiable by tenant-controlled data (AUTH-07) or by a forged token (AUTH-04); none checks that the user belongs to the system tenant.
**Confidence:** Confirmed.
**Suggested direction:** Decide "platform admin" once, server-side, from the system-tenant role ID, and pass that boolean (not a name) to Casbin, middleware and RLS.

### AUTH-09 | Medium | AuthZ | Casbin catalog and enforcement parity problems
**Evidence:** `repo_loader.go:64-72` maps every role of the system tenant to the global domain `*`; the system tenant holds copies of all 17 template roles with permissions (`configs/reference/system_tenant.json`), so their grants match any request domain. `StartShadow` (`shadow.go:353-392`) builds the enforcer once from `repo.List(…100000…)`; nothing calls `Load` again (no refresh on role/permission change; `cache_invalidation_handler.go` only touches the Postgres permission cache). Decisions use token roles (`auth_middleware.go:204,220`). Legacy `CanAccessResource` ignores tenant and scope (`authorization_service.go:96-102,266-275`; AZB-06).
**Impact:** An agency cannot reduce a template role below the system-tenant copy's grants; permission edits and new custom roles take effect only after a restart (new agencies' owners lack their tenant-domain grants until then); revoked roles/deactivated users keep Casbin-allowed access for the token lifetime.
**Confidence:** Confirmed.
**Suggested direction:** Keep system-tenant roles in their own domain, rebuild/patch the enforcer on role/permission events, and evaluate DB roles (cached) rather than token claims.

### AUTH-10 | Medium | AuthZ | Staff directory, roles and invitations exposed to persona tokens
**Evidence:** `bootstrap/modules/user.go:317,352,356,386-392,556,600,603` — `GET /users`, `/users/:id`, `/users/:id/permissions`, `/roles`, `/roles/:id`, `/roles/:id/users`, `/roles/:id/permissions`, `/roles/hierarchy`, `GET /users/invitations`, `GET /invitations`, `PATCH /invitations/:id` are auth-only; handlers only scope by tenant (`user_handler.go:44-111`).
**Impact:** Renters/owners list every agency user (emails, phones, roles, UUIDs), pending invitations, and can revoke/resend staff invitations. UUIDs feed AUTH-03.
**Confidence:** Confirmed.
**Suggested direction:** Gate on `users:read`/`roles:read`/invitation permissions.

### AUTH-11 | Medium | AuthZ | No role-hierarchy enforcement inside an agency
**Evidence:** `validateRoleCreation/Modification/Assignment` (`role_management_service.go:549-633`) treat `agency_admin` and `agency_manager` like `agency_owner`; `organization_level` from the request is unchecked; only `ListRoles` filters by level (`:493-507`).
**Impact:** An `agency_admin` can grant themselves `agency_owner`, rename or re-scope the owner role, and create level-0 roles.
**Confidence:** Confirmed.
**Suggested direction:** Enforce "cannot create/assign/modify roles at or above your own level".

### AUTH-12 | Medium | AuthN/DoS | Password-reset confirmation scans and burns all live tokens
**Evidence:** `password_reset_service.go:289-345` (and validate `:205-265`): `FindRecentUnusedTokens(ctx, 100)` across all tenants; for each valid token `t.Validate(input.Token)` increments `Attempts` then bcrypt-compares (`password_reset_token.go:101-127`) and persists the increment. `PasswordResetMaxAttempts = 10`.
**Impact:** Ten anonymous `POST /auth/reset-password` calls with a junk token exhaust every outstanding reset token platform-wide; each call costs up to 100 bcrypt comparisons (CPU DoS); with >100 outstanding tokens older ones can never be redeemed. Token entropy (256 bits) and 1h expiry are fine.
**Confidence:** Confirmed.
**Suggested direction:** Look tokens up by a selector (id or SHA-256 index) and count attempts per token only on that token.

### AUTH-13 | Medium | Secrets/Logging | Live credentials persisted outside credential stores
**Evidence:** Reset URL with plaintext token in `PasswordResetRequestedEvent.reset_url` (`password_reset_service.go:159-177`, `password_reset_events.go:18,60`) → event bus (NATS stream; outbox if routed there). Invitation `token` and `invitation_url` in `TeamInvitationCreatedEvent` (`team_invitation_events.go:18,23,93,98`) written to the outbox in the create tx. `AuditMiddleware` stores `RawQuery` unmasked in `metadata.query` (`audit_middleware.go:87-91`; masking only covers headers/`QueryParameters`, `audit_validator.go:355-375`) → `GET /auth/reset-password/validate?token=…` lands in `audit.audit_events`. OTP code logged at WARN when no SMS service (`otp_service.go:166-168`). Passkey login logs the WebAuthn challenge (`passkey_service.go:595-612`). Per-request claim printing in A/B is ENV-03.
**Impact:** Anyone with read access to the outbox table, NATS, audit table, or logs can reset passwords or accept invitations within the token lifetime (1h reset, 7d invitation).
**Confidence:** Confirmed.
**Suggested direction:** Keep only token IDs in events (render the URL in the email handler from a short-lived lookup), and mask `token`/`code` query parameters before persisting audit metadata.

### AUTH-14 | Medium | Enumeration | Unauthenticated account and membership discovery
**Evidence:** `discovery_service.go:99-157` sets `user_hint:"Welcome back"` only for existing emails and returns `tenants[]` (tenant_id, name, role, role_slug) for multi-tenant emails; `magic_link_handler.go:72-110` returns a 409 with the same tenant list. Login shows the list only after password verification (`authentication_service.go:240-250`).
**Impact:** Anyone can test emails, learn which agencies a person works with and in what role, and harvest tenant IDs.
**Confidence:** Confirmed.
**Suggested direction:** Return a uniform response and reveal tenants only after a credential check.

### AUTH-15 | Medium | AuthN | No account-level brute-force protection; inconsistent password policy
**Evidence:** No limiter on `/auth/login` (`auth/interfaces/http/routes.go:22`; `IPRateLimit` used only on payment links, `financial_routes.go:227`); no failed-attempt counter in `AuthenticationService.Login`. Edge limits exist per IP (`configs/deployment/nginx.conf:47,118`, Traefik `api-ratelimit`). Minimum length 6 in `ChangePassword` (`user_handler.go:249`), reset (`password_reset_service.go:307`), activation (`auth_handler.go:398`), `NewUser` (`user.go:59`); 8 in register and invitation accept.
**Impact:** Credential stuffing/password spraying limited only by per-IP edge rate; weak passwords allowed.
**Confidence:** Confirmed (code); edge coverage Needs verification on the deployed proxy.
**Suggested direction:** Per-account and per-IP throttling with progressive delay; one password policy.

### AUTH-16 | Medium | AuthZ | Role claims differ by issuance path and by middleware
**Evidence:** Login/refresh/magic link/passkey/OTP all use `generateTokens` → `Roles` = names+slugs (`authentication_service.go:507-591`). Tenant switch → `Roles` = names only (`tenant_switching_service.go:530-535`), no refresh token. RLS GUC: A uses `Roles[0]` (first role by `created_at`), B uses `role` (primary role name or first role name) — different for users with several roles. Order is not user-controllable but is admin-controllable (role creation order, removing roles).
**Impact:** After a tenant switch, Casbin sees no slugs → `RequirePermission` denies (sysadmin loses the superuser short-circuit; `Platform Administrator` is not in the superuser list) while RLS still applies platform policies; the same user can run under different RLS role values on A vs B routes.
**Confidence:** Confirmed.
**Suggested direction:** One claim builder for all paths; carry role IDs/slugs; set the GUC from a server-side decision.

### AUTH-17 | Low | Error handling | Raw error text returned by auth/user handlers
**Evidence:** 39 `SendErrorResponse(c, 500, "...", err)` calls in `auth/interfaces` and `user/interfaces`; `presentation/errors.go:60,75` copy `err.Error()` into `details` (e.g. `auth_handler.go:217` "transaction failed: …" with DB text). Same pattern as TEN-10.
**Confidence:** Confirmed.
**Suggested direction:** Log the error, return a code.

### AUTH-18 | Low | CORS (L3) | Reflective credentialed CORS appended engine-wide
**Evidence:** `auth_middleware.go:487-502` reflects any `Origin` with `Allow-Credentials: true`; installed with `r.Use` at `auth/interfaces/http/routes.go:11` and `rental_routes.go:73`, so it applies to routes registered after those calls. The allow-list middleware (`bootstrap/router.go:56-74`, origins from `GetAllowedOrigins`, ENV-05) runs first and aborts every `OPTIONS` with 204 (allow headers only for listed origins). No cookies anywhere; tokens via header or `?token=`. `StreamWizardStatus` sets `ACAO: *` (`magic_link_handler.go:372`).
**Impact:** Preflighted calls (any with `Authorization`) from unlisted origins fail at preflight; simple requests from any origin can be read but carry no credentials. Residual: pages can read unauthenticated responses through a victim's network position (e.g. staging behind Tailscale).
**Confidence:** Confirmed.
**Suggested direction:** Delete `AuthMiddleware.CORS()` and keep the single allow-list middleware.

### AUTH-19 | Low | Session | Weak session lifecycle
**Evidence:** `Logout` deletes only the refresh session (`authentication_service.go:471-479`); `RefreshToken` rotates by overwrite with no family/reuse detection (`:416-469`); refresh JWT has `sub`/`jti` only and is signed with the same key, no `typ` (`:533-547`; A rejects it for missing `user_id`, B accepts it but sets no context). Session expiry for magic-link logins is computed from the link expiry (`magic_link_service.go:271`).
**Confidence:** Confirmed.
**Suggested direction:** Revocable access tokens (AUTH-04), reuse detection, distinct `typ`/audience per token kind.

### AUTH-20 | Low | AuthN | Passkey and magic-link logins skip tenant status checks
**Evidence:** Password login blocks suspended/inactive tenants (`authentication_service.go:327-364`), refresh too (`:438-449`); `PasskeyService.FinishLogin` (`passkey_service.go:727-760`) and `MagicLinkService.ValidateMagicLink` (`magic_link_service.go:186-310`) do not. Requests are still blocked by `TenantContextMiddleware` unless the role name matches a platform admin (TEN-12).
**Confidence:** Confirmed.
**Suggested direction:** Share one post-authentication policy check.

### AUTH-21 | Low | AuthZ | `HasRole` wildcard on a role named `admin`
**Evidence:** `auth_middleware.go:514-523` returns true for any requested role if the user holds a role named/slugged `admin`; used by files and property-file handlers (`file_handler.go:240,327`, `secure_file_serving_handler.go:353-410`, `property_file_handler.go:54`). Agency admins can create such a role (AUTH-07). See AZA-11.
**Confidence:** Confirmed.
**Suggested direction:** Remove the wildcard.

### AUTH-22 | Low | AuthN | OTP flow: SMS pumping and non-functional login
**Evidence:** `POST /auth/otp/send` is public; limits are 3/hour and 60 s cooldown per phone number (`otp.go:15-19`, `otp_service.go:79-120`), none per IP. `handleLoginOTP` → `findUserByPhone` always returns not-found (`otp_service.go:376-381`). Codes use `crypto/rand`, 5 attempts, 10 min.
**Confidence:** Confirmed.
**Suggested direction:** Disable the route until implemented, or add per-IP/global SMS budgets.

### AUTH-23 | Low | Tokens | Plaintext token storage, non-atomic magic-link consume
**Evidence:** `identity.magic_links.token` looked up by value (`magic_link.sql:8`), `TeamInvitation.Token` (`team_invitation.go:36`); `ValidateMagicLink` reads, checks `used_at`, then saves (`magic_link_service.go:196-237`) — two concurrent verifications can both succeed. Entropy fine (512-bit magic link, 15 min).
**Confidence:** Confirmed.
**Suggested direction:** Store hashes; consume with `UPDATE … WHERE used_at IS NULL RETURNING`.

### AUTH-24 | Info | Tokens (L13) | Wizard status endpoints
**Evidence:** `magic_link_handler.go:299-417`; correlation ID is `uuid.New()` (v4, `value_objects.go:19-21`), returned only to the signup caller; completed status returns access+refresh tokens on every poll until cache expiry (`magic_link_service.go:461-500`); cache is in-process (`register_routes.go:388`, `bootstrap/cache.go`).
**Impact:** Not guessable; tokens are re-servable to anyone who obtains the URL (logs, proxies); breaks with more than one API instance.
**Confidence:** Confirmed.

### AUTH-25 | Info | Dead/retired code
UnifiedAuthorizationService is not on the request path (`bootstrap/modules/auth.go:170-174`); cross-tenant access grants have a repo but no HTTP route (only consumed by tenant switching); `audit/interfaces/http` handlers and `user/presentation/*` handlers/routes are not wired; `user/presentation/middleware/auth_middleware.go` (only cookie reader, own JWT parser) is unused.

## 4. AuthZ matrix (this slice's route groups)

| Route group | Route-level gate | Handler/service check | Renter | Owner | Vendor | Other tenant |
|---|---|---|---|---|---|---|
| Public auth (`routes.go:20-56`): login, register, refresh, logout, activate, discover, magic link, OTP, passkey begin/finish, reset | none (audit mw only) | register: flag only (AUTH-01); passkey finish: none (AUTH-03) | ❌ AUTH-01/03 | ❌ | ❌ | ❌ register/passkey reach any tenant |
| `/auth/switch-tenant`, `/available-tenants` (`routes.go:74-79`) | A | email-matched user / active membership / cross-tenant grant (`tenant_switching_service.go:127-245`) | ✅ | ✅ | ✅ | ✅ (email-equality assumption) |
| `/auth/passkey/credentials*`, authenticated register (`routes.go:59-70`) | A | user from token | ✅ | ✅ | ✅ | ✅ |
| `/users/profile` (`routes.go:82-91`) | A | self | ✅ | ✅ | ✅ | ✅ |
| `GET /users`, `/users/:id`, `/users/:id/permissions` (`user.go:317-356`) | A + TC | tenant only | ❌ AUTH-10 | ❌ | ⚠️ no login token | ✅ explicit tenant check; `/permissions` relies on RLS |
| `PATCH /users/:id` (`user.go:359`) | A + TC | tenant only | ❌ AUTH-06 | ❌ | ⚠️ | ✅ |
| `PUT /users/:id/password` (`user.go:362`) | A + TC | self + current password | ✅ | ✅ | ✅ | ✅ |
| `GET /roles*` (`user.go:386-392`) | A + TC | tenant / system-role visibility | ❌ AUTH-10 | ❌ | ⚠️ | ✅ |
| `POST/PUT/DELETE /roles` (`user.go:385-389`) | `roles:create/update/delete` | category check only (AUTH-07/11) | ✅ | ✅ | ✅ | ✅ (RLS) — but AUTH-02 |
| `/role-assignments*` (`user.go:396-401`) | `roles:assign` | same-tenant user/role; category check | ✅ | ✅ | ✅ | ⚠️ with platform GUC (AUTH-02) |
| `/users/invitations` GET (`user.go:556`) | A + TC | tenant | ❌ AUTH-10 | ❌ | ⚠️ | ✅ |
| `/invitations` GET/POST/bulk/PATCH (`user.go:596-603`) | A + TC | role exists in tenant | ❌ AUTH-05 | ❌ AUTH-05 | ⚠️ | ✅ |
| `/invitations/validate`, `/accept` (public, `user.go:578-581`) | none | token | n/a | n/a | n/a | ✅ token-bound |

(Vendor: no token at password login while all roles are external personas — `persona.CanSignIn`; any of the ❌ rows applies to a vendor who also holds another role or obtains a token via AUTH-03/04.)

## 5. Cross-module leads
1. TEN-01 can be upgraded to Confirmed using AUTH-02's call path; AUTH-05/03 give renters and outsiders a path into it.
2. Every module with `RequirePermission`: decisions trust token roles; forged/stale tokens pass (AUTH-04, AUTH-09) — relevant to all A-route reviews.
3. `/admin/tenants` handlers (tenant slice): confirm each runs in the request RLS tx so platform policies (not super pool) govern; DELETE/PATCH on `tenant.organizations` cross-tenant via AUTH-02.
4. Files module: `HasRole("admin")` wildcard (AUTH-21) + agency-creatable `admin` role.
5. gRPC (L9): role/user management services and auth interceptors may expose the same role creation/assignment without the HTTP gates — check reserved names there too.
6. Messaging/outbox owners: event payloads carry reset and invitation tokens (AUTH-13) — outbox retention and NATS access control matter.
7. Tenant registration (TEN-03) + `self_signup_enabled`: enabling the flag also opens AUTH-01.

## 6. Doc vs code mismatches
1. Comments call middleware A "Casbin-backed" and say `UnifiedAuthorizationService` handles platform admins; in code the superuser decision is a hard-coded string list in `shadow.go` and the Unified service is retired.
2. `user_role_validator.go` documents that `platform_admin` can only be held by system-tenant users; `AssignRole`/`CreateRole` never call it (AUTH-07).
3. `CreateRoleRequest`/`UpdateRoleRequest` declare `validate:` constraints that are never evaluated.
4. `DiscoverMethods` comment says it does "NOT reveal whether an account exists"; it does (AUTH-14).
5. Passkey `FinishRegistration` comment says it is "typically called by the invitation acceptance service"; it is a public route that trusts body `user_id` (AUTH-03).

## 7. Not verified statically
- go-webauthn v0.15.0 behaviour on an empty/mismatched `userHandle` in non-discoverable `ValidateLogin` (AUTH-03 login step) — needs a test with a software authenticator.
- Whether the event publisher used by password reset writes to the outbox table or straight to NATS (both persist the token; retention differs).
- Whether `SELF_SIGNUP_ENABLED` is on in any environment (AUTH-01) and whether staging's `JWT_SECRET` is set (ENV-01, AUTH-04).
- Per-handler effects of the platform GUC inside `/admin/*` handlers owned by other slices (AUTH-02 "Likely" part).
- Edge rate-limit coverage of `/api/v1/auth/*` on the deployed proxy (AUTH-15).
