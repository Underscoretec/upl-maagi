# 10 — Backend authorization sweep, middleware-B route groups (prefix AZB-)

## Status: complete

Commit audited: `4a1761f32`. Static read only. Scope: checklist items 1 (tenant isolation) and 2 (authZ + IDOR) for the route groups behind legacy middleware **B** (`internal/shared/presentation/middleware/auth.go:18`). Other checklist items only noted if Critical (none found).

## 1. Scope covered

| Group | Routes file | Wiring |
|---|---|---|
| Property + units | `internal/modules/property/presentation/routes/property_routes.go:36-132` (30 live routes; 3 more in an `else` fallback branch) | `cmd/api/bootstrap/modules/property.go:200` |
| Owner (agency) | `internal/modules/owner/presentation/routes/owner_routes.go:94-270` (59 live routes; the other 7 of the 66 are the no-auth test branch) | `cmd/api/bootstrap/modules/owner.go:400` |
| Owner portal | `owner_portal_routes.go:24-99` (26) | `owner.go:420` |
| Agreements | `agreement_routes.go:15-62` (13) | `owner.go:417` |
| Tax | `internal/modules/tax/presentation/routes/tax_routes.go:56-248` (35 + public `/tax/health`) and `:255-282` (2 statement routes) | `cmd/api/bootstrap/modules/tax.go:187` |
| Search | `internal/modules/search/presentation/routes/search_routes.go:11-74` (13). `RegisterPublicSearchRoutes` (`:77-119`) is **never called** | `cmd/api/bootstrap/modules/search.go:109` |
| OCR | `internal/shared/infrastructure/ocr/routes/ocr_routes.go:21-33` (4) | `cmd/api/bootstrap/modules/ocr.go:108` |
| Renter portal / renter move | `internal/modules/rental/presentation/routes/renter_portal_routes.go:15-65` (10), `renter_move_routes.go:16-31` (5) | `rental.go:954,984`. Only the B/persona interplay was checked; the business logic belongs to another agent. |

Also read: `data_access.go` (DataAccessMiddleware), `internal/shared/authz/persona/{persona.go,routes.yaml,model.conf}`, A's `auth_middleware.go`, `internal/shared/authz/shadow.go` (DecideGlobal), the legacy `authorization_service.go`, the JWT claim builders (`authentication_service.go:506-591`, `tenant_switching_service.go:520-564`), role sources `configs/roles/*.yaml` and `configs/reference/role_catalog.json` (seeded by `internal/infrastructure/seed/role_catalog.go`), the tax SECURITY DEFINER functions (baseline `:1950`, `:2113`) and their callers.

Not covered (out of slice): files module (persona `GET /files/*` grants), renter portal business logic, the merits of B's secret fallback (another agent).

### How B-group authorization actually works (key mechanics)
- **B** puts the raw claim values into the gin context: `user_id`, `tenant_id` and `role` are strings, and `roles` is `[]interface{}`. It never touches the DB (`auth.go:74-113`). JWT `roles` = every role **name and slug** (`authentication_service.go:568-591`). Tenant-switch tokens carry role **names only** (`tenant_switching_service.go:530-535`).
- **The real persona control is `DataAccessMiddleware`** (`data_access.go:188-203`). A token holding any renter/owner/vendor name or slug (`persona/persona.go:35-39`) is **default-denied** unless `persona/routes.yaml` grants the path: renter gets `/renters/me*`, `/renter-statements/me*`, `/rental/invitations/*`, SSE and files; owner gets `/owners/me*`, `/notifications*`, SSE and files; vendor gets nothing. Mixed persona+staff users stay confined to the persona routes. Vendors get no token at login (`persona.CanSignIn`, `authentication_service.go:511`).
- Groups with B **+ DataAccessMiddleware**: property, owner, owner portal, tax, search, renter portal and renter move. **Without it**: agreements (`agreement_routes.go:27-29`) and OCR (`ocr_routes.go:22-24`), so the persona gate is absent there.
- For staff, DataAccessMiddleware adds almost nothing: the financial-manager path restriction never matches the seeded role (AZB-08), and property-manager is read-only only on `/payments`, `/commissions` and `/transfers`. So staff authorization is the few `RequirePermission` gates and nothing else.
- **A's `RequirePermission` under B** (`auth_middleware.go:154-222`):
  - `user_id` is a string, which `presentation.ParseIDFromContext` handles.
  - A's `rolesFromContext` accepts only `[]string` (`:21-28`). B stores `[]interface{}`, so `roles = nil`.
  - `authz.DecideGlobal` then loops over zero roles and returns `ok=false` (`shadow.go:262-275`). **Casbin never decides under B**, including the platform-admin short-circuit (`shadow.go:335-339`).
  - The decision falls back to the legacy `AuthorizationService.CanAccessResource`. It loads the user's roles from the DB through the RLS-bypass `SuperUserRepository` (`bootstrap/modules/auth.go:97-98,154`). Its matcher compares only resource and action and **ignores scope and the request tenant** (`authorization_service.go:266-275`).
  - `tenantIDFromContext` does accept strings, but it is only passed to the skipped Casbin path. See AZB-06.
- **Tenant isolation** holds in every group. The tenant comes from the JWT through context. Body DTO `tenant_id` fields are overwritten from context (e.g. `owner_financial_handler.go:117,501,551,716`). Reads and writes run in `InTenantTx`/`RunInTenantTx` on the RLS-fenced pilot pool, plus explicit tenant predicates or equality checks (`property_service.go:455,470,891`, `unit_service.go:182,294`, `agreement_repository.go:37,171`, `postgres_search_repository.go:38,114+`, `ocr/job_store.go:47,71`, `ocr/cache.go:57`). The search cache key includes the tenant (`search_service.go:356-364`). No B-group handler reads the tenant from path, query or header.

## 2. Summary

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| AZB-01 | High | AuthZ | Agreements group has no persona gate and no permission check: renter/owner tokens can CRUD, sign and terminate any management agreement and list any owner's agreements | Confirmed |
| AZB-02 | High | AuthZ | Owner agency routes: 52 of 59 auth-only. Any staff role can rewrite owners and **owner bank accounts**, approve owner expenses/adjustments, create transfer orders, and finalize or delete statements | Confirmed |
| AZB-03 | High | AuthZ | Property/unit writes auth-only. Read-only staff roles can create, update, delete and transfer properties and units; the `properties:approve` status gate is bypassable via DELETE; `:own`/`:assigned` scopes are never enforced | Confirmed |
| AZB-04 | High | AuthZ | OCR group has no persona gate and no permission check: renter/owner tokens can run OCR on any tenant file ID and read any tenant OCR job or cache result | Confirmed (reach) / Likely (data exposure needs IDs) |
| AZB-05 | Medium | AuthZ | Tax writes and unmasked `/full` reads gated only by `tax:view`. View-only roles (accountant, finance_manager) can create/delete declarations, record payments and set account numbers. No `tax:manage` permission exists anywhere | Confirmed |
| AZB-06 | Medium | AuthZ | A's `RequirePermission` under B never reaches Casbin. The legacy matcher drops scope and request tenant, ignores the platform-admin short-circuit, and returns 500 for inactive users | Confirmed |
| AZB-07 | Medium | AuthN | No revocation: logged-out, deactivated or role-stripped users keep access to all ungated B routes for the 24h token lifetime; persona decisions come from stale claims | Confirmed |
| AZB-08 | Medium | AuthZ | Persona and role detection relies on hard-coded name/slug strings. The financial-manager restriction is dead (seeded slug `finance_manager` does not match). Custom renter-facing roles would be treated as staff | Confirmed (dead check) / Needs verification (custom roles) |
| AZB-09 | Low | IDOR | Owner portal `PUT /owners/me/messages/:id/read` is not owner-scoped | Confirmed |
| AZB-10 | Info | Tenant | Tax SECURITY DEFINER by-ID functions are reachable only from River jobs with DB-sourced IDs, not from HTTP | Confirmed |
| AZB-11 | Info | Docs/Inventory | `/public/search/*` and `/search/public-health` are not registered; there is no public search surface | Confirmed |

Counts: Critical 0 · High 4 · Medium 4 · Low 1 · Info 2.

## 3. Findings

### AZB-01 | High | AuthZ | Agreements group has no persona gate and no permission check
**Evidence:** `internal/modules/owner/presentation/routes/agreement_routes.go:27-61`
```go
api := r.Group("/api/v1")
api.Use(middleware.AuthMiddleware())
api.Use(middleware.TenantContextMiddleware())   // no DataAccessMiddleware, no RequirePermission
agreements.POST("", ...CreateAgreement)  agreements.DELETE("/:id", ...)
agreements.POST("/:id/sign/agency", ...)  agreements.POST("/:id/terminate", ...)
owners.GET("/:id/agreements", agreementHandler.GetAgreementsByOwner)
```
The service checks tenant only (`agreement_service.go:71-93,203,312,377-452`; repo `agreement_repository.go:37,171,252` = `tenant_id=$2`). There is no role, persona or ownership check. `SignAgreementByOwner` records the **caller** as the owner signatory (`agreement_service.go:390`).

**Impact:** Same agency:
- A **renter** token can create, update, PATCH (submit/sign_owner/sign_agency/terminate), delete and list every management agreement.
- A **property_owner** token can do the same, read other owners' agreements via `GET /owners/<other-owner-id>/agreements`, sign as the agency and terminate.
- A **vendor** cannot log in, but any vendor token (tenant switch, or a token issued before the persona rule existed) is accepted.
- Staff of any role can do all of the above.
- Another agency: blocked (tenant-scoped RLS + predicate).

**Confidence:** Confirmed (route → B → handler → service → tenant-only repo).
**Suggested direction:** Add `DataAccessMiddleware` (persona gate) to this group, gate writes and lifecycle actions on `owners:*`/agreement permissions, and enforce the signer's identity per action.

### AZB-02 | High | AuthZ | Owner agency routes mostly auth-only (bank accounts, approvals, statements, transfer orders)
**Evidence:** `internal/modules/owner/presentation/routes/owner_routes.go:156-268`. Only 7 routes carry `authMiddle.RequirePermission`: `PATCH /bulk-status` and PATCH/verify/reject/identity (`owners:approve`), plus `POST /owners` (`owners:create`). The rest are ungated:
```go
owners.PUT("/:id", ownerHandler.UpdateOwner)         owners.DELETE("/:id", ownerHandler.DeleteOwner)
owners.POST("/:id/bank-accounts", ...)  owners.PATCH("/:id/bank-accounts/:account_id", ...)  owners.DELETE(...)
owners.PUT("/expenses/:expense_id/approve", ...)  owners.PUT("/adjustments/:adjustment_id/approve", ...)
owners.POST("/transfer-orders", ...)  owners.POST("/:id/statements/:statement_id/finalize", ...)
owners.DELETE("/:id/statements/:statement_id", ...)  owners.POST("/groups", ...) ...
```
The handlers have no role checks (grep of `owner_financial_handler.go`, `owner_statement_review_handler.go`, `owner_group_handler.go`, `owner/presentation/handlers/*`). The only exceptions:
- `/:id/full` and `/:id/bank-accounts/full` use a role allow-list (`sensitive_data_service.go:62-86`).
- `POST /payment-waves/process` returns 410 (`owner_financial_handler.go:657-664`).

**Impact:** Personas are blocked by the persona gate: a renter gets 403 and an owner reaches only `/owners/me/*`. Every staff role can still act, including roles whose templates grant only `owners:read`: collections_agent, maintenance_coordinator, leasing_agent, finance_manager, accountant and property_agent (`configs/reference/role_catalog.json`; `configs/roles/real-estate-professional.yaml`). Those roles can:
- Change an owner's **payout bank account** (redirect payouts).
- Delete owners.
- Approve owner expenses and adjustments.
- Create transfer orders.
- Finalize, send or delete owner statements.

Another agency: blocked (tenant from context, RLS).

**Confidence:** Confirmed.
**Suggested direction:** Put `owners:write`/`owners:delete` gates on owner and bank-account writes, and financial permissions on approvals, statements and transfer orders. Consider dual control for bank-account changes.

### AZB-03 | High | AuthZ | Property and unit writes auth-only; status gate bypassable; scoped permissions never enforced
**Evidence:** `internal/modules/property/presentation/routes/property_routes.go:61-122`. Only `PATCH /:id/status` carries `RequirePermission("properties","approve")`. Ungated: `POST /properties`, `PUT /:id`, `DELETE /:id`, `PATCH /:id/transfer`, `POST /:id/codes/generate`, `PATCH /:id/images/:image_id/primary`, `POST /:id/units(/bulk)`, `PUT|DELETE|PATCH /units/:id(/status)`. The service checks the tenant only:
```go
// property_service.go:880-897
if property.TenantID != tenantID { return ErrUnauthorizedAccess }
... property.ChangeStatus(propertyDomain.PropertyStatusInactive, reason)
```
The multipart file routes are the exception; they have a role list (`property_file_handler.go:41-59,475`).

**Impact:**
- Renter, owner and vendor are blocked by the persona gate. The owner branch of the "role-routed" list handler (`property_handler_crud.go:414-458`) is unreachable for owners, so it is dead code.
- Any staff role can create, edit, deactivate (DELETE), transfer ownership of, and re-code any property, and CRUD units. The DB catalog gives these roles only `properties:read` or nothing: accountant, collections_agent, leasing_agent (professional), maintenance_coordinator, finance_manager, agency_staff.
- DELETE sets the status to `inactive`, so it bypasses the `properties:approve` gate on status changes.
- `properties:write:assigned` (property_manager, enterprise agents) and `:read:assigned` (vendor) are never enforced; assignment is not modelled.
- Another agency: blocked (RLS `InTenantTx` + explicit tenant check).

**Confidence:** Confirmed.
**Suggested direction:** Gate create/update/delete/transfer and unit writes on `properties:create|update|delete` (or `write`). Apply the same gate to DELETE as to status changes.

### AZB-04 | High | AuthZ | OCR routes reachable by persona tokens; job and cache reads not creator-scoped
**Evidence:** `internal/shared/infrastructure/ocr/routes/ocr_routes.go:17-32`. The comments claim `ocr:read`/`ocr:write`, but the code is:
```go
ocr.Use(sharedMiddleware.AuthMiddleware())
ocr.Use(sharedMiddleware.TenantContextMiddleware())   // no DataAccessMiddleware, no RequirePermission
ocr.POST("/jobs", ...)  ocr.POST("/extract", ...)  ocr.GET("/jobs/:id", ...)  ocr.GET("/cache", ...)
```
`handler.go:206-233` (GetJob) and `:305-338` (LookupCache) ignore the caller and query by ID under tenant RLS only. Submit/Extract fetch the file by ID through `FileService.DownloadFile` (`files/application/services/file_service.go:459-476`) with the tenant RLS of the submitter. `ocr_enabled: true` in `configs/features/feature_flags.json`.

**Impact:** Same agency:
- A **renter** or **property_owner** token can submit sync or async OCR on any file ID in the agency and read the extracted text and fields (cheques, receipts, ID documents).
- They can read any other user's OCR job result or cache entry by ID. This bypasses whatever persona scoping the files module applies, and burns OCR provider capacity.
- Exploiting the data exposure requires knowing file or job UUIDs. Reaching the endpoint does not.
- Vendor: no login token.
- Another agency: blocked (RLS on `ocr.ocr_jobs`/`ocr.ocr_cache`, tenant-seeded file fetch).

**Confidence:** Confirmed for reachability. Likely for data exposure; it depends on the files repo `GetByID` being tenant-RLS-scoped, which belongs to the files agent.
**Suggested direction:** Add `DataAccessMiddleware` and `RequirePermission("ocr", …)` with a matching catalog permission, and scope job reads to the creator or staff.

### AZB-05 | Medium | AuthZ | Tax writes and unmasked reads gated only by `tax:view`
**Evidence:** `tax_routes.go:90-96`:
```go
// ... Per-verb tax:manage for writes is a tracked follow-up; this view gate is a strict improvement.
if authMw != nil { api.Use(authMw.RequirePermission("tax", "view")) }
```
Writes under this single gate: `POST/PATCH/DELETE /tax/accounts*`, `PUT /tax/accounts/:id/account-number`, `POST /tax/declarations`, `POST /tax/declarations/bulk-delete`, `DELETE /tax/declarations/:id`, `POST /tax/payments`, legal-proceedings CRUD, `POST /tax/assessments`, `POST /tax/statements/*`. `GET /tax/accounts/:id/full` decrypts the account number with no further check (`property_tax_account_service.go:134-166`). The catalog has no `tax:manage` permission (`configs/reference/permissions.json` holds only `tax:view`).

**Impact:**
- View-only roles (professional accountant and finance_manager; enterprise legal_manager, office_manager and agency_manager) can create and delete tax records, record payments and read decrypted tax account numbers.
- Personas are blocked twice (persona gate and missing `tax:view`).
- Another agency: blocked (RLS, tenant from context).
- Side effect, functional rather than security: professional and starter `agency_owner`/`agency_admin` have neither `tax:view` nor `*:*`, so under the legacy decision (AZB-06) they are **denied the whole tax module**.

**Confidence:** Confirmed.
**Suggested direction:** Add `tax:manage` (or create/update/delete) to the catalog and templates, gate writes and `/full` on it, and grant tax access to agency owner/admin.

### AZB-06 | Medium | AuthZ | A's `RequirePermission` under B: Casbin never consulted; legacy matcher drops scope and tenant
**Evidence:** `auth_middleware.go:21-28`
```go
func rolesFromContext(c *gin.Context) []string {
    if v, ok := c.Get("roles"); ok { if roles, ok := v.([]string); ok { return roles } }  // B stores []interface{}
    return nil }
```
→ `shadow.go:262-275` (no roles → `decided=false`) → `DecideGlobal` returns `ok=false` → `CanAccessResource` (`authorization_service.go:41-60,266-275`):
```go
resourceMatch := permission.Resource == resource || permission.Resource == "*"
actionMatch := permission.Action == action || permission.Action == "*"   // scope ignored
```
**Impact:** Every Casbin-style gate in the B groups is decided by the legacy engine: tax `tax:view`, the 7 owner gates and `properties:approve`.
- Scoped grants collapse to unscoped ones. For example, enterprise agency_manager's `properties:*:region` satisfies `properties:approve` for every property.
- The request tenant is not checked against the user's roles. For tenant-switch / cross-tenant-access tokens, the user's **home-tenant** roles authorize actions in the target tenant. Casbin would enforce the domain.
- The platform-admin short-circuit is skipped.
- Inactive users get a 500 (`permission_check_failed`) instead of a 403.
- `RequirePermission` itself works: `user_id` string parsing succeeds and it does not default to allow.

**Confidence:** Confirmed (code path); the cross-tenant-access consequence Needs verification of how grants are issued (auth agent).
**Suggested direction:** Have B set `roles` as `[]string` (or make A's `rolesFromContext` accept `[]interface{}`), or migrate these groups to A's `RequireAuth`.

### AZB-07 | Medium | AuthN | No session revocation on B groups; stale claims drive persona decisions
**Evidence:** `auth.go:52-120` checks signature and expiry only. A's `ValidateToken` does the same (`authentication_service.go:480-497`). `Logout` deletes only the refresh session (`:471-478`). Access tokens live 24h (`configs/app/production.yaml:44`, `config.go:151`).
**Impact:**
- A logged-out, deactivated or role-stripped user keeps full access to every ungated B route for up to 24h: property, owner and agreement writes, OCR, search, and the portals.
- Persona and role confinement uses the token's role list, so a renter promoted to staff (or vice versa) keeps the old behaviour until expiry.
- Only the handful of `RequirePermission` routes re-read the DB, where `user.IsActive()` is checked.
- No cross-tenant effect.

**Confidence:** Confirmed.
**Suggested direction:** Check `session_id`/user status against a cached revocation list in the auth middleware, or shorten the access-token lifetime.

### AZB-08 | Medium | AuthZ | Role and persona detection by hard-coded strings; financial-manager restriction is dead
**Evidence:** `data_access.go:318-325`:
```go
if role == "Agency Financial Manager" || role == "Financial Manager" || role == "financial_manager" {
```
The seeded role is slug `finance_manager`, name "Finance Manager" (`configs/reference/role_catalog.json`), so the "financial endpoints only / owners read-only" restriction (`:134-168`) never fires. Persona mapping is a fixed name/slug table (`persona/persona.go:35-39`), and `isPropertyOwner` in `data_access.go:336-343` misses `property_owner`. Harmless only because the persona gate runs first.
**Impact:**
- finance_manager is unrestricted across B groups. This compounds AZB-02 and AZB-03 (e.g. it can write owners).
- An agency-defined role used for renters or owners with another slug or name would not count as a persona, so it would get staff-level reach on every ungated route.

**Confidence:** Confirmed for the dead check. Needs verification for the custom-role scenario: can agencies create roles with renter/owner UI profiles under other slugs (user/role module)?
**Suggested direction:** Derive persona and role class from role metadata (category / ui_profile) loaded server-side rather than from string literals, and fix the slug list.

### AZB-09 | Low | IDOR | Owner portal mark-as-read is not owner-scoped
**Evidence:** `owner_portal_messages.go:117-126` calls `portalRepo.MarkMessageAsRead(ctx, tenantID, messageID)`. `owner_portal_repo_messages.go:201-216` updates by `id` + `tenant_id` only. The handler resolves the owner (`owner_portal_handler_content.go:232-249`) but the owner ID is used only in the event.
**Impact:** A property_owner can mark any other owner's or agency message in the same agency as read. Integrity only, no content disclosure; `GetMessageThread` does check ownership (`:320-331`). Another agency: blocked.
**Confidence:** Confirmed.
**Suggested direction:** Add `owner_id = $owner` to the update.

### AZB-10 | Info | Tenant | Tax SECURITY DEFINER by-ID functions are not HTTP-reachable
**Evidence:** `tax.get_tax_account_by_id` (baseline `:1950`) is called only via `GetTaxAccountByIDCrossTenant` → `ConsolidatedTaxStore.FindTaxAccountByID` → `MarkInstallmentsDue` (`consolidated_tax_installments.go:131-163`) → River `installment_due_worker.go:57`. `tax.list_property_tax_accounts_by_ids` (`:2113`) is called only by `TaxReminderReader` (`tax_reminder_reader.go:64-90`) with IDs read from installments. HTTP tax handlers use tenant-scoped `GetTaxAccountByID(id, tenantID)` (`consolidated_tax_repository.go:116-121`).
**Impact:** No cross-tenant read from user-supplied IDs today. Lead L5 is closed for tax. Both functions are `GRANT ALL … TO app_user`, so any future request-path caller would be cross-tenant.
**Confidence:** Confirmed.
**Suggested direction:** Keep them out of request paths. Consider restricting EXECUTE to a job role.

### AZB-11 | Info | Docs/Inventory | No public search surface
**Evidence:** `RegisterPublicSearchRoutes` (`search_routes.go:77-119`) has no caller (`grep -rn RegisterPublicSearchRoutes cmd internal`). Only `RegisterSearchRoutes` is wired (`bootstrap/modules/search.go:109`).
**Impact:** `/api/v1/public/search/*` and `/api/v1/search/public-health` return 404. The 00-map §2.2 entry is wrong, and no tenant can be supplied to a public handler because none exists. Wired search handlers take the tenant from context via a `.(string)` assertion (`search_handler.go:141-155`), which works under B only.
**Confidence:** Confirmed.
**Suggested direction:** Delete the dead function or wire it deliberately with an explicit tenant resolution and rate limit.

## 4. AuthZ matrix

✅ blocked · ❌ reachable · ⚠️ partial. "Persona gate" = `DataAccessMiddleware` → `persona.AllowRoute` (`data_access.go:191`).

| Route group | Route-level gate | Handler/service-level check | Renter (same agency) | Owner (same agency) | Vendor (same agency) | Other tenant | Staff note |
|---|---|---|---|---|---|---|---|
| Property + units (`property_routes.go:53-122`) | B + TC + persona gate; only `PATCH /:id/status` → `properties:approve` (legacy decision, AZB-06) | Tenant equality + RLS (`property_service.go:455,470,891`; `unit_service.go:182,294`); file routes role list (`property_file_handler.go:41-59,475`) | ✅ persona gate 403 | ✅ persona gate 403 (owner branch in list handler dead) | ✅ no token; no grants | ✅ RLS + tenant check | ❌ any staff role writes (AZB-03) |
| Owner agency (`owner_routes.go:108-268`) | B + TC + persona gate; 7 Casbin-style gates | `/full` role allow-list (`sensitive_data_service.go:62-86`); statement↔owner match (`owner_financial_handler.go:173,319,405`) | ✅ 403 | ✅ only `/owners/me/*`; `/owners/me/<agency-subpath>` falls through to `/:id` with id="me" → UUID parse 400 | ✅ | ✅ tenant ctx + RLS | ❌ 52/59 ungated (AZB-02) |
| Owner portal (`owner_portal_routes.go:24-99`) | B + TC + persona gate (owner granted) | Owner resolved from JWT `user_id` (string OK, `owner_financial_handler.go:1134-1151`) → `GetByUserID`, email fallback (`owner_portal_handler.go:49-87`); statement PDF owner check (`owner_portal_handler_finance.go:445`); agreement by owner (`owner_portal_dashboard.go:193`); thread check | ✅ 403 | ⚠️ own-scoped except mark-read (AZB-09) | ✅ | ✅ | Staff get 404 (no owner profile) |
| Agreements (`agreement_routes.go:27-61`) | B + TC only, **no persona gate, no gates** | Tenant only | ❌ full CRUD/sign/terminate (AZB-01) | ❌ incl. other owners' agreements | ⚠️ no login token, but any vendor token works | ✅ | ❌ |
| Tax (`tax_routes.go:86-235,250-281`) | B + TC + persona gate + group `tax:view` (legacy decision) | Tenant-scoped repos; `/full` no extra check | ✅ (persona + perm) | ✅ | ✅ | ✅ RLS; SECDEF fns not HTTP-reachable (AZB-10) | ⚠️ view roles write (AZB-05); prof. agency_owner/admin locked out |
| Search (`search_routes.go:16-73`) | B + TC + persona gate | Tenant from ctx; `RunInTenantTx` + `tenant_id` predicates; tenant in cache key | ✅ | ✅ | ✅ | ✅ | Any staff incl. owner/renter PII search (no `renters:read`/`owners:read` check) |
| Public search | **not wired** (AZB-11) | — | n/a | n/a | n/a | n/a | — |
| OCR (`ocr_routes.go:21-33`) | B + TC only, **no persona gate, no gates** | Tenant RLS only; no creator check | ❌ (AZB-04) | ❌ | ⚠️ | ✅ RLS | ❌ any staff |
| Renter portal (`renter_portal_routes.go:15-65`) | B + TC + persona gate (renter granted); no `RequirePermission` | Renter resolved from JWT `user_id` (string parsed by `ParseIDFromContext`, `renter_handler.go:64-78`) → `GetByUserID(user, tenant)`, no fallback (`renter_portal_handler.go:124-145`) | ✅ own-scoped resolution (business logic: other agent) | ✅ 403 | ✅ | ✅ | Staff get 404 (no renter profile) |
| Renter move (`renter_move_routes.go:16-31`) | Same as renter portal | `resolveRenter` from `user_id` (`renter_move_handler.go:40-56`); ownership in service (other agent) | ✅ | ✅ 403 | ✅ | ✅ | Staff get 404 |

A-`RequirePermission`-under-B verdict: it does not fail open and parses B's string `user_id` correctly. But B stores `roles` as `[]interface{}`, so Casbin never decides; every gate falls back to the legacy DB matcher, which ignores scope and request tenant (AZB-06). No renter-portal or renter-move route uses `RequirePermission` or a persona check other than the DataAccessMiddleware gate. That gate does work under B (it handles `[]interface{}`, `data_access.go:31-47`).

Revoked or logged-out tokens (B does no session check) still reach every row above until expiry (24h), except the few permission-gated routes, which re-read user status (AZB-07).

## 5. Cross-module leads
- Auth: tenant-switch tokens carry role names only and do not call `persona.CanSignIn` (`tenant_switching_service.go:520-564`), so a vendor token may be obtainable. Combined with AZB-06, home-tenant roles authorize in the target tenant.
- Auth: A's `RequireAuth` also has no session or revocation check (`authentication_service.go:480-497`); this applies platform-wide.
- Files: renter/owner personas are granted `GET /api/v1/files/*` and `/files/entity/*` (`persona/routes.yaml:20-33`). Confirm that file reads are persona-scoped, not just tenant-scoped. OCR (AZB-04) reads files by ID with no persona scope.
- Files/property: `property_file_handler.go:489-495` deletes S3 files asynchronously with `context.Background()`, so there is no tenant in ctx and the RLS-scoped delete likely no-ops or fails.
- Owner: the `/full` allow-list omits `agency_owner` (`sensitive_data_service.go:62-76`); `SignAgreementByOwner` accepts any caller as owner signatory.
- Financial: `/owners/me/financial/advances` (middleware A) is reachable by owner tokens via the persona grant; confirm it is own-scoped.
- User/role: check whether agencies can create or rename roles so that persona slugs are lost or gained (AZB-08), and whether `Platform Administrator` can be assigned (L1).

## 6. Doc vs code mismatches
1. `ocr_routes.go:17-20` documents `ocr:read`/`ocr:write` requirements, but none are enforced.
2. `tax_routes.go:90-93` calls `tax:manage` a "tracked follow-up", but the permission does not exist in `configs/reference/permissions.json` or in any role template.
3. `owner_routes.go:186-187` says `/full` requires "finance_manager, agency_admin, platform_admin". The code excludes platform admins and omits agency_owner.
4. `data_access.go:134-168` describes financial-manager confinement that never triggers (AZB-08).
5. `00-map.md` §2.2 lists `/api/v1/public/search/*` as public surface, but it is not registered (AZB-11).
6. `00-map.md` §2.1 / L4: "auth-only" for property, owner portal and tax overstates persona exposure. The persona gate in DataAccessMiddleware blocks renter/owner/vendor on property, owner, tax and search. Only agreements and OCR lack it.
7. `persona/model.conf:5` says staff are governed by "RequirePermission + RLS". On B groups the permission gates are mostly absent, and where present they run on the legacy engine, not Casbin.

## 7. Not verified statically
- Gin v1.12 backtracking from a static `me` segment to `:id` (`/owners/me/<agency-subpath>`). Assumed from gin's `skippedNodes` logic; either way the handlers reject "me" as a UUID.
- Whether existing tenants' `identity.roles`/`role_permissions` match `configs/reference/role_catalog.json`. The catalog is seed-once; older tenants may differ.
- Whether agencies can create custom roles that end up held by renters or owners (AZB-08).
- Files repo `GetByID` RLS scoping (AZB-04 data-exposure part).
- FORCE RLS on `property.*`, `owner.*`, `tax.*`, `ocr.*` at runtime and the dev `executionRole` behaviour (map L6).
