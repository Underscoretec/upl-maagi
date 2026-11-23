# Backend authZ sweep A — maintenance, documents, messaging, sales/engagement, files, notifications, reporting, scheduling/workflows/entitlements/health

## Status: complete

Finding prefix `AZA-`. Static audit at commit `4a1761f32`. Covers checklist items 1 (tenant isolation) and 2 (authZ + IDOR) only. Other issues are mentioned only when Critical, or as leads.

## 0. Correction to `00-map.md` (read this first)

The map counts route-level `RequirePermission` gates and calls most of these groups "auth-only". That misses the **persona route gate** inside `DataAccessMiddleware` (`internal/shared/presentation/middleware/data_access.go:188-203`).

How the gate works:
- It applies to any token whose roles include a persona name or slug: `renter`/`Renter`/`tenant`/`Tenant`, `property_owner`/`Property Owner`/`owner`, `vendor`/`Vendor`/`service_provider` (`internal/shared/authz/persona/persona.go:34-38`). The JWT carries both role names and slugs (`authentication_service.go:568-591`), and the catalog names "Renter", "Property Owner" and "Vendor" all match.
- Such tokens are **default-deny**. They may call only the routes listed in `internal/shared/authz/persona/routes.yaml` (Casbin keyMatch2 + method regex).
- Vendors have no grants, so `persona.CanSignIn` refuses them a token at login and refresh (`authentication_service.go:511`).
- Users who hold both a persona role and a staff role stay confined to their persona routes.

**So every group that mounts `DataAccessMiddleware` blocks renter, owner and vendor tokens, except on their granted paths.** The real gaps in this sweep are:
- **groups that don't mount it**: messaging, scheduling, workflow overrides, entitlements, health outbox/inbox. Personas reach these freely.
- **the granted paths themselves**: renter → `/renters/me[/*]`, `/renter-statements/me[/*]`, `/rental/invitations/*`, `/realtime/sse[/*]`, `/files/entity/*` (any method), `/secure/files/*` (any method), `/files/*` (GET). owner → `/owners/me[/*]`, `/notifications[/*]` (any method), sse, and the same three file grants (`routes.yaml:13-36`).
- **staff roles that lack the permission for an action**: these groups have no permission gate, so any staff role can act.

## 1. Scope

**Covered:**

| Group | Routes |
|---|---|
| Maintenance | `internal/modules/maintenance/presentation/routes/maintenance_routes.go:126-375` (92 routes) + `renter_maintenance_routes.go:20-31` (5) + `cmd/api/bootstrap/modules/maintenance_renter_scope_adapter.go` + `RenterMaintenanceService` |
| Documents | `cmd/api/bootstrap/modules/documents.go:729-797` (33 routes), template service, repo and SQL |
| Messaging | `internal/modules/messaging/interfaces/http/routes.go:35-131` (33 routes) + services and repos |
| Sales, Engagement | `sales_routes.go:34-98` (28) and `engagement_routes.go:32-55` (9), with RLS check |
| Files | `file_routes.go:16-79` (14). For `/files/:id/inline` and `/public/files/*filepath`, authZ, IDOR and path handling only |
| Notifications | `notification_routes.go:31-187` (23 + `/channels`) |
| Reporting | `reporting_routes.go:55-218` (29 + rollup jobs) |
| Scheduling | `schedule_routes.go:44-84` + `cmd/api/bootstrap/modules/scheduling.go:281-295` |
| Workflow overrides | `internal/shared/presentation/routes/workflow_routes.go:12-23` (mounted at `cmd/api/bootstrap/modules/tenant.go:430`) |
| Entitlements, health | `cmd/api/bootstrap/modules/entitlement.go:219-233`; `internal/modules/health/interfaces/http/routes/health_routes.go:73-150` |

**Role sources compared:**
- `configs/roles/real-estate-*.yaml`
- `configs/reference/role_catalog.json` (seeded by `internal/infrastructure/seed/role_catalog.go`)
- `configs/reference/permissions.json`

**Skipped:**
- Validation, money, events and the rest of the brief's checklist (this is an authZ-only sweep).
- Maintenance and document internals beyond the authZ and IDOR path.
- `/renters/me/*` routes other than maintenance (rental slice) and `/owners/me/*` (owner slice).

## 2. Summary

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| AZA-01 | Critical | Documents | Template versions readable across tenants (no tenant check, table has no RLS) | Confirmed |
| AZA-02 | High | Messaging | Messaging skips the persona gate; renters and owners can create, publish, edit and delete agency announcements and message templates | Confirmed |
| AZA-03 | High | Messaging | Any tenant user, renter and owner included, can read any conversation and all its messages by ID (no participant check) | Confirmed |
| AZA-04 | High | Scheduling | Renter and owner tokens can create, edit, pause and delete agency schedules and trigger `run-now`/`run-due` (owner statements, rental invoice documents, rent reminders) | Confirmed (reachability); side effects Likely |
| AZA-05 | High | Workflows | Renter and owner tokens can rewrite the agency's workflow stage toggles and document outputs (`PUT /settings/workflows/:type/overrides`) | Confirmed |
| AZA-06 | High | Files | The persona grant `GET /api/v1/files/*` plus tenant-only handler checks let a renter or owner read any file of the agency by ID or entity; presigned-URL expiry is unbounded | Confirmed |
| AZA-07 | Medium | AuthZ (staff) | No staff permission gate on maintenance, documents, sales, engagement, messaging, scheduling and workflows; the catalog has no permission slugs for most of these actions | Confirmed |
| AZA-08 | Medium | Documents | `documents.templates` RLS lets every tenant write system-tenant rows, and `Update` scopes the UPDATE by the row's own tenant: a latent cross-tenant template write | Needs verification (data) |
| AZA-09 | Low | Entitlements/Health | Entitlement usage and platform-wide outbox/inbox counters are readable by renter and owner tokens; the health endpoints return raw `err.Error()` | Confirmed |
| AZA-10 | Low | Maintenance | The renter's unit-based scope shows earlier tenants' requests and contact details on the same unit, and pending-lease units before the lease starts | Confirmed |
| AZA-11 | Info | Files | `HasRole("admin")` never matches a seeded role; `/public/files/*filepath` and `/secure/files/*` are non-functional; no path traversal | Confirmed |

Counts: **Critical 1 · High 5 · Medium 2 · Low 2 · Info 1**.

## 3. Findings

### AZA-01 | Critical | Documents | Template versions readable across tenants
**Evidence:**
- Routes `cmd/api/bootstrap/modules/documents.go:762-763` lead to `internal/modules/documents/interfaces/http/template_handler.go:676-705` (`GetTemplateVersion`) and `:707-735` (`ListTemplateVersions`). Neither handler reads the tenant, and `GetTemplateVersion` ignores `:id`.
- The queries call `versionRepo.FindByID(versionID)` and `versionRepo.FindByTemplateID(templateID)` (`application/queries/template_queries.go:164,200`).
- The repo runs on an ambient or system tx with no tenant predicate (`infrastructure/repositories/template_version_repository.go:17-21`):
```sql
-- sqlc/queries/template_version.sql
SELECT * FROM documents.template_versions WHERE id = $1;
SELECT * FROM documents.template_versions WHERE template_id = $1 ORDER BY version_number DESC;
```
- `documents.template_versions` and `documents.template_variables` have no `tenant_id` and no RLS policy in the baseline (`20261103201816_baseline_schema.sql:3260-3300`).

**Impact:** Any authenticated staff user of agency A who holds a template ID or version ID from agency B gets B's full template HTML and CSS, the changelog, `created_by` and the derived field list. The IDs are UUIDs, so the attacker needs a leaked ID, but nothing in the code stops the read. Personas are blocked by `DataAccessMiddleware`.

Writes are protected:
- `PublishVersion`, `CreateNewVersion`, `RollbackTemplate` and `SetActiveVersion` first load the parent template through the tenant-scoped `FindByID` (`template_service.go:200,258,394,487`).
- `PublishVersion` uses `version.TemplateID`, not the path `:id`, so it is still tenant-checked.

**Confidence:** Confirmed (route → handler → query → repo → SQL; no RLS on the table).
**Suggested direction:** Load the parent template with `templateRepo.FindByID(templateID, tenantID)` and require `version.TemplateID == templateID` before returning versions. Add `tenant_id` and RLS to `template_versions` and `template_variables`.

### AZA-02 | High | Messaging | Persona gate missing; renters and owners can run agency announcements and message templates
**Evidence:**
- `cmd/api/bootstrap/modules/messaging.go:184-187` mounts only `RequireAuth` and `TenantContextMiddleware` on `/api/v1/{conversations,announcements,message-templates}`. There is no `DataAccessMiddleware`, no `RequirePermission`, and no global persona middleware (`cmd/api/bootstrap/router.go`, `cmd/api/main.go:225`).
- The routes are `internal/modules/messaging/interfaces/http/routes.go:87-131`.
- The handlers (`announcement_handler.go:165,243,282,374,408,468,511,610`, `template_handler.go`) contain no role check. `isExternalRole` (`announcement_handler.go:136`) only filters `GET /announcements`.

**Impact:** A renter or property_owner token from the same agency can:
- `POST /api/v1/announcements` then `POST /:id/publish`: send an agency-branded broadcast to every renter and owner, delivered by the announcement delivery handler (a phishing channel).
- `PUT /:id`, `DELETE /:id`, `POST /:id/cancel`: rewrite or cancel real agency announcements.
- `GET /:id`: read drafts and announcements targeted at other audiences (the audience filter is skipped).
- `GET /:id/acknowledgments` and `GET /:id/analytics`: see which users acknowledged.
- `POST`/`PUT`/`DELETE /api/v1/message-templates[/:id]` plus `/activate`, `/deactivate`, `/duplicate`: create, change or remove agency message templates.

A vendor is blocked only because vendors cannot sign in today. Another tenant is blocked because `messaging.announcements` and `message_templates` have FORCE RLS on `tenant_id` and the repos use `InTenantTx` with the JWT tenant.
**Confidence:** Confirmed.
**Suggested direction:** Mount `DataAccessMiddleware` on the messaging group so personas fall under `routes.yaml`, and add permission gates on the announcement and template writes. Expose persona messaging only through own-scoped `/renters/me/…` and `/owners/me/…` routes.

### AZA-03 | High | Messaging | Conversations and messages readable without being a participant
**Evidence:**
- `conversation_handler.go:245-264` calls `GetConversationWithParticipants` (`conversation_service.go:141-152`).
- `conversation_handler.go:328-353` calls `GetMessages` (`conversation_service.go:262-275`).
- Both only check that the conversation exists in the tenant (`GetConversationByID … WHERE id AND tenant_id`, RLS). Neither checks the caller's participation.
- `messaging.messages` and `messaging.conversation_participants` have no `tenant_id` and no RLS, so the parent lookup is the only fence.
- By contrast, `SendMessage`, `ArchiveConversation`, `AddParticipant`, `RemoveParticipant`, mute and read all check participation (`conversation_service.go:165-178,213-230,339-354,402-408`).

**Impact:** A renter or owner (combined with AZA-02's missing persona gate), or any staff user, who has a conversation ID can read conversations they are not in: staff↔owner threads about a renter, other renters' threads, every message with attachment references, and the participant list. Another tenant is blocked by the tenant-scoped parent lookup.
**Confidence:** Confirmed.
**Suggested direction:** In `GetConversation` and `GetMessages`, require an active participant row for the caller, or an explicit staff permission, as `SendMessage` already does.

### AZA-04 | High | Scheduling | Personas can manage agency schedules and trigger run-now / run-due
**Evidence:**
- `cmd/api/bootstrap/modules/scheduling.go:289-295` mounts `RequireAuth` and `TenantContextMiddleware` only.
- `schedule_routes.go:44-84` registers CRUD, `/events`, `/:id/pause|resume|test|run-now`, `/run-due` and `/:id/history` with no gate. The gated variant `RegisterWithPermissions` (`schedule_routes.go:93-133`) is never called, and the `schedules:*` permissions it names don't exist in `configs/reference/permissions.json`.
- Every by-ID lookup is tenant-scoped (`FindByIDAndTenant`, `postgres_tenant_schedule_repository.go:116-141`). `run-due` filters to the caller's tenant (`tenant_schedule_handler_execution.go:120-139`) before `executor.ExecuteScheduleNow` (`:60,:141`).
- The executor routes schedule types to real side effects (`cmd/api/bootstrap/modules/scheduling.go:165-185`):

| Schedule type | Effect |
|---|---|
| `invoice_generation` | document generation |
| `monthly_owner_statements` | batch documents, overridden by `OwnerStatementScheduleActionHandler`, which persists statements (`internal/modules/owner/integration/statement_schedule_action_handler.go:23-60`) |
| `monthly_rental_invoices` | batch documents |
| `rent_reminder` | messaging notification handler |

**Impact:** A renter or owner token of the same agency can:
- create a `monthly_owner_statements` or `monthly_rental_invoices` schedule (or use the agency's existing one) and `POST /:id/run-now` to issue owner statements or invoice documents for the whole agency with an arbitrary `config` period;
- `POST /run-due` to fire every due schedule of the agency early;
- `POST /:id/test` to send test notifications;
- pause or delete the agency's rent-reminder and statement schedules;
- read `/schedules`, `/calendar` and `/upcoming`, which expose agency viewings, inspections and contract signings.

Another tenant is blocked.
**Confidence:** Confirmed for reachability and the tenant check. The exact downstream effects of each action handler are Likely (not traced to the end).
**Suggested direction:** Mount `DataAccessMiddleware` and switch to `RegisterWithPermissions` after adding real permission slugs. `run-now` and `run-due` should be admin-only.

### AZA-05 | High | Workflows | Personas can rewrite agency workflow configuration
**Evidence:**
- `internal/shared/presentation/routes/workflow_routes.go:12-23` (mounted at `cmd/api/bootstrap/modules/tenant.go:430`) applies `RequireAuth`, `TenantContextMiddleware` and `RequireChangeReason`. There is no `DataAccessMiddleware` and no permission check.
- `PUT /api/v1/settings/workflows/:workflowType/overrides` reaches `WorkflowConfigHandler.SaveOverrides` (`internal/shared/presentation/handlers/workflow_config_handler.go:134-…`). It validates only stage IDs and required flags. The tenant comes from the context.
- Optional, togglable stages in the seeded definitions (`configs/reference/workflow_definitions.json`):
  - prospect_to_renter: `in_vetting`, `payment_received`, `pre_delivery`, `keys_handed_over`, `lease_created`
  - maintenance_request: `reviewing`, `approved`, `assigned`
  - renter_account_settlement: `in_collections`, `awaiting_refund`
  - lease_lifecycle: `pending`, `renewed`
  - The body can also replace `document_output_overrides`, i.e. which documents each stage generates.

**Impact:** A renter or owner token, or any staff user, can switch off the agency's vetting, approval and collections stages, or change which contracts and receipts are generated, for every lease and prospect of the agency. Another tenant is blocked because the tenant comes from the JWT.
**Confidence:** Confirmed (route → handler; no check). How each disabled stage changes downstream processing is Likely.
**Suggested direction:** Gate the route with `settings:write` (admin) and mount `DataAccessMiddleware`.

### AZA-06 | High | Files | Renter and owner file grants plus tenant-only checks expose every file of the agency
**Evidence:**
- `routes.yaml:20-22,31-33` grants renter and owner `GET /api/v1/files/*` ("download URLs, metadata, inline preview") and any method on `/api/v1/files/entity/*`. The comment claims "RLS-scoped", but RLS on `storage.files` is tenant-only (`baseline:27759`).
- The handlers check only `file.TenantID == userClaims.TenantID` (or nothing beyond RLS):

| Handler | `file_handler.go` |
|---|---|
| `GetFile` | `:121-158` |
| `GetFileURL` (no handler check; RLS only) | `:160-202` |
| `GetFilesByEntity` (any `entity_type/entity_id`) | `:288-316` |
| `DownloadFile` | `:344-397` |
| `ServeFileInline`, on a separate group without `DataAccessMiddleware` (`file_routes.go:51-56`) | `:399-466` |

- `GetFileURL` takes a caller-chosen `?expiry=<minutes>` with no upper bound (`file_handler.go:176-181`).
- By contrast, `/secure/files/*` does per-user checks (`canUserAccessFile`: uploader, entity `user` = self; `secure_file_serving_handler.go:336-370`). So the persona grants bypass the scoping the secure route was written to enforce.

**Impact:** A renter can read every stored file in the agency: other renters' ID and KYC uploads, lease contracts, owner title deeds and statements, receipts. It needs a file ID, or the owning entity's ID. For entities the renter already knows (their property ID, their lease's IDs), `GET /files/entity/property/<id>` lists everything attached, including owner documents. The renter can also mint presigned URLs with a very long lifetime. The owner persona has the same reach. Another tenant is blocked by RLS.
**Confidence:** Confirmed.
**Suggested direction:** Drop `/files/*` and `/files/entity/*` from the persona grants. Serve persona files only through own-scoped `/renters/me/…` and `/owners/me/…` endpoints, or through `/secure/files` with completed entity checks. Cap `expiry`.

### AZA-07 | Medium | AuthZ (staff) | No staff permission gates; catalog cannot express them
**Evidence:**
- Groups with no `RequirePermission`:

| Group | Routes |
|---|---|
| maintenance (`maintenance_routes.go:126-375`) | 92 |
| documents (`documents.go:735-797`) | 33 |
| sales (`sales_routes.go:34-98`) | 28 |
| engagement (`engagement_routes.go:32-55`) | 9 |
| messaging | 33 |
| scheduling | 15 |
| workflows | 3 |

- No handler or service in maintenance, documents, sales, engagement or files does a role or permission check (grep for `HasPermission|CanAccessResource|IsAgencyAdmin|c.Get("role")` finds none).
- The catalog (`configs/reference/role_catalog.json`, professional plan):
  - Holders of `maintenance:*`/`workorders:*`/`vendors:*`: only `maintenance_coordinator`. The renter and owner hold the `:own`/`:approve` variants; nobody else does.
  - There are **no permission slugs at all** for document templates, brand settings, sales listings and offers, engagements, schedules, workflows or announcements (`configs/reference/permissions.json`).

**Impact:** Any staff role, e.g. accountant, collections_agent, agency_staff or leasing_agent, can:
- create, blacklist and approve contractors. Contractor create and update syncs into financial vendors (payees) through `newContractorVendorSyncAdapter` (`cmd/api/bootstrap/modules/maintenance.go:150-156`);
- approve work-order budgets (`POST /work-orders/:id/approve-budget`);
- edit, publish and delete the lease and receipt templates;
- change brand settings (`/settings/brand`), document automation settings and workflow document outputs;
- accept or reject sales offers and mark listings sold;
- close engagements (owner mandates);
- run schedules.

Role templates therefore cannot restrict these actions.
**Confidence:** Confirmed.
**Suggested direction:** Add permission slugs for these resources to the catalog and gate the write routes, at least template publish, settings, budget approval, contractor status, offer acceptance and `run-now`.

### AZA-08 | Medium | Documents | `documents.templates` system-tenant rows writable by any tenant (latent)
**Evidence:**
- Policy (`baseline:26097`):
```sql
CREATE POLICY tenant_isolation ON documents.templates
  USING ((tenant_id = app.current_tenant()) OR (tenant_id = '00000000-0000-0000-0000-000000000001'::uuid) OR (tenant_id IS NULL))
  WITH CHECK (… same …);
```
- `FindTemplateByID` admits own, system-tenant and NULL rows (`sqlc/queries/template.sql:9-13`).
- `templateRepository.Update` runs under the **row's** tenant and scopes the UPDATE with `WHERE id = $1 AND tenant_id = $2`, where `$2 = template.TenantID` (`template_repository.go:39-44,61-82,367-370`).
- The service blocks only `IsSystemTemplate == true` (`template_service.go:138,206,264,306,371,401,488`).

**Impact:** Suppose a template has `tenant_id = system tenant` and `is_system_template = false`. Then `PUT /documents/templates/:id`, `POST /:id/versions` → `publish`, `PUT /:id/active-version` and `POST /:id/rollback` from **any** agency modify it, and that changes it for every agency that resolves system templates. Seeded base templates all have `is_system_template = true` (`internal/infrastructure/seed/document_templates.go:122-125`), so whether this is exploitable today depends on data.
**Confidence:** Needs verification. Check with `SELECT id FROM documents.templates WHERE tenant_id = '00000000-0000-0000-0000-000000000001' AND NOT is_system_template;`.
**Suggested direction:** Restrict the RLS `WITH CHECK` (and UPDATE/DELETE) to `tenant_id = app.current_tenant()`, and pass the caller's tenant, not the row's, into `Update`.

### AZA-09 | Low | Entitlements/Health | Agency and platform counters readable by personas
**Evidence:**
- `cmd/api/bootstrap/modules/entitlement.go:227-230`: `GET /api/v1/entitlements/usage` with `RequireAuth` and `TenantContextMiddleware` only.
- `internal/modules/health/interfaces/http/routes/health_routes.go:73-150`: `GET /api/v1/health/outbox|inbox` with `RequireAuth` only. These return **platform-wide** unpublished, failed and processed event counts, and raw `err.Error()` on failure.

**Impact:** A renter or owner sees the agency's plan usage (property, user and storage counts). Any authenticated user of any tenant sees platform-wide event throughput and backlog, and DB error text on failure. This is operational information disclosure, not tenant data.
**Confidence:** Confirmed.
**Suggested direction:** Mount `DataAccessMiddleware` on entitlements, and make the health outbox/inbox routes `SystemAdminOnly`.

### AZA-10 | Low | Maintenance | Renter scope includes predecessors' requests and pending-lease units
**Evidence:** `RenterMaintenanceService.owns` (`internal/modules/maintenance/application/services/renter_maintenance_service.go:99-116` `ownScope.owns`, `:118-141` `resolveScope`) matches on `requestor_id ∈ {user, profile}` **or** `unit_id ∈ units of ACTIVE or PENDING leases`. Nothing compares the request date with the lease start.
**Impact:** A new renter of a unit sees every earlier maintenance request on that unit, including the previous occupant's contact name, email and phone (`ContactInfo`), and can rate or cancel open ones. A renter with only a pending lease sees the current occupant's requests on that unit.
**Confidence:** Confirmed.
**Suggested direction:** Limit unit-based visibility to requests created on or after the renter's lease start, and to active leases. Strip contact info from requests the renter did not file.

### AZA-11 | Info | Files | Dead admin checks and non-functional public and secure routes
**Evidence:**
- `UserClaims.HasRole` matches the literal string `"admin"` (`auth_middleware.go:514-523`), which no seeded role carries. As a result `GET /files/stats/usage` always returns 403 (`file_handler.go:327`), and delete is limited to the uploader (`file_handler.go:240`).
- `GET /api/v1/public/files/*filepath` (`file_routes.go:74-78`) has no auth middleware, so the context carries no tenant. `GetFileByPath` uses only the last path segment as a DB `file_name` lookup (`file_service.go:495-509`), and `RunInTenantTx` refuses an empty tenant (`pgx_tenant_context.go:54-56`), so the route always returns 500. `serveFileContent` is an empty stub (`secure_file_serving_handler.go:521-523`), so `/secure/files/:fileId` returns an empty 200.
- There is no filesystem or storage path built from user input, so no traversal.

**Impact:** No security exposure, but the comments and the persona grants assume behaviour that doesn't exist.
**Confidence:** Confirmed.
**Suggested direction:** Remove or finish these routes, and replace `HasRole("admin")` with the shared agency-admin check.

## 4. AuthZ matrix

Legend: ✅ blocked · ❌ reachable · ⚠️ partial. "A" = `RequireAuth`, "TC" = `TenantContextMiddleware`, "DA" = `DataAccessMiddleware` (persona default-deny).

| Route group | Route-level gate | Handler/service check | Renter | Owner | Vendor | Other tenant |
|---|---|---|---|---|---|---|
| Maintenance `/api/v1/maintenance/*` (`maintenance_routes.go:126-375`, 92) | A+TC+DA; no permission | none; tenant from context; repos `runInTenantTx` + RLS | ✅ | ✅ | ✅ (no token) | ✅ RLS |
| Renter maintenance `/api/v1/renters/me/maintenance` (`renter_maintenance_routes.go:20-31`, 5) | A+TC+DA (renter grant) | own scope from token (`renter_maintenance_service.go`); create forces requestor and requires an active lease on the property and unit | ⚠️ own + unit history (AZA-10) | ✅ | ✅ | ✅ |
| Documents `/api/v1/documents/*` (`documents.go:735-797`, 30) | A+TC+DA; no permission | system-template writes refused; RLS on documents, templates, brand | ✅ | ✅ | ✅ | ❌ versions (AZA-01); ⚠️ system-tenant rows (AZA-08) |
| Brand settings `/api/v1/settings/brand` (`documents.go:774-780`, 3) | A+TC+DA | none (any staff) | ✅ | ✅ | ✅ | ✅ RLS |
| `/documents/:id/pay` (`documents.go:750`) | A+TC+DA | none; amount from client; document not loaded | ✅ | ✅ | ✅ | ✅ (payment row in caller tenant) |
| Messaging conversations (`routes.go:51-79`) | A+TC only | participant check on send, archive, add/remove, mute, read-mark; **none on get and messages** | ❌ AZA-03 | ❌ AZA-03 | ✅ (no token) | ✅ RLS on parent |
| Messaging announcements and message templates (`routes.go:83-131`) | A+TC only | list filtered for personas; nothing else | ❌ AZA-02 | ❌ AZA-02 | ✅ (no token) | ✅ RLS |
| Sales (`sales_routes.go:34-98`, 28) | A+TC+DA; no permission | none | ✅ | ✅ | ✅ | ✅ RLS (FORCE) |
| Engagement (`engagement_routes.go:32-55`, 9) | A+TC+DA; no permission | none | ✅ | ✅ | ✅ | ✅ RLS (FORCE) |
| Files `/api/v1/files/*` (`file_routes.go:16-47`) | A+TC+DA (persona GET grant) | tenant equality only; delete limited to uploader | ❌ AZA-06 (GET) | ❌ AZA-06 (GET) | ✅ | ✅ RLS |
| Files `/files/:id/inline` (`file_routes.go:51-56`) | A (header or `?token=`)+TC; no DA | tenant equality only | ❌ AZA-06 | ❌ AZA-06 | ✅ | ✅ RLS |
| Files `/secure/files/*` (`file_routes.go:61-69`) | A+TC; no DA | `canUserAccessFile` per user; serving is a stub | ✅ own | ✅ own | ✅ | ✅ |
| Files `/public/files/*filepath` (`file_routes.go:74-78`) | none | DB lookup by file name; empty tenant is refused | ✅ (500) | ✅ | ✅ | ✅ (no traversal) |
| Notifications (`notification_routes.go:34-117,172-186`) | A+TC+DA; `notifications:create` on send and bulk, `reports:view` on stats, `system:admin` on templates | read and mark-read check `RecipientID == user`; preferences keyed by user | ✅ (no grant) | ✅ own only | ✅ | ✅ |
| Reporting analytics `/api/v1/analytics/*` (`reporting_routes.go:141-158`) | A+TC+DA; no permission | `MockDataAggregator`, so no real data | ✅ | ✅ | ✅ | ✅ (mock) |
| Reporting `/reporting/*` (`reporting_routes.go:162-218`) | A+TC+DA; 6 routes plus jobs gated | control-center and close gated in the service on `financial:view`; KPI reader `InTenantTx`; job store has an explicit `tenant_id` predicate | ✅ | ✅ | ✅ | ✅ |
| Scheduling `/api/v1/schedules*` (`schedule_routes.go:44-84`) | A+TC only (gated variant unused) | `FindByIDAndTenant`; `run-due` filtered by tenant | ❌ AZA-04 | ❌ AZA-04 | ✅ (no token) | ✅ |
| `/admin/scheduling/cron-status` | A+TC+SystemAdminOnly | — | ✅ | ✅ | ✅ | ✅ |
| Workflow overrides `/api/v1/settings/workflows*` (`workflow_routes.go:12-23`) | A+TC+change reason | stage validation only | ❌ AZA-05 | ❌ AZA-05 | ✅ (no token) | ✅ |
| Entitlements `/api/v1/entitlements/usage` (`entitlement.go:227-230`) | A+TC | none | ⚠️ read (AZA-09) | ⚠️ read | ✅ | ✅ |
| Health `/api/v1/health/outbox|inbox` (`health_routes.go:73-150`) | A only (no TC) | none; platform-wide counters | ⚠️ AZA-09 | ⚠️ AZA-09 | ✅ | ⚠️ platform aggregate |

Staff below admin (accountant, collections_agent, agency_staff, leasing_agent, property_agent): ❌ on every group without a permission gate (AZA-07).

## 5. Cross-module leads
1. **Auth.** `TenantSwitchingService` (`tenant_switching_service.go:520-580`) and `TenantContextService` (`user/application/services/tenant_context_service.go:270-316`) issue tokens without `persona.CanSignIn`. A user who is staff in A and vendor in B can obtain a vendor token for B. That token is denied on DA groups but reaches messaging, scheduling, workflows and entitlements.
2. **Auth/user.** The persona gate keys on role **names and slugs**. A custom agency role (e.g. a renamed renter role with a new slug) assigned to external users escapes the persona gate entirely. Check whether agencies can create roles and assign them to renters.
3. **Financial-payments.** `POST /documents/:id/pay` (`document_handler.go:498-563`, `infrastructure/adapters/payment_adapter.go:39-121`) initiates a gateway payment with a client-chosen amount and currency (default `"USD"`). The document is never loaded, because `amount > 0` makes the derive-from-invoice branch dead. Check what webhook completion does with `payment_type=document`.
4. **Files and auth.** `RequireAuthWithQueryToken` accepts the full access JWT in `?token=` for `/files/:id/inline` (`auth_middleware.go:405-421`), so it leaks into access logs, the `HealthTelemetry` API call log and Referer headers.
5. **Rental and owner.** Renter document, message and notification needs are expected under `/renters/me/*`, and owner needs under `/owners/me/*`. Verify those handlers are own-scoped, since they are the only persona surface left once AZA-06 is fixed.
6. **Messaging.** `CreateConversation` accepts arbitrary participant `user_id`s without checking they belong to the tenant (`conversation_handler.go:180-195`). Low impact, because listing is tenant-scoped.
7. **Tenant-dbcontext.** `documents.template_versions`, `template_variables`, `messaging.messages`, `conversation_participants` and `announcement_acknowledgments` have no `tenant_id` and no RLS. Every access path must go through a tenant-checked parent, which AZA-01 shows doesn't always happen.

## 6. Doc vs code mismatches
1. `00-map.md` §2.1 and lead L4 call maintenance, documents, sales, engagement and files "auth-only, 0 gates". In fact `DataAccessMiddleware`'s persona route gate blocks renter, owner and vendor on all of them. The real persona gaps are the groups without DA (messaging, scheduling, workflows, entitlements, health) and the file grants.
2. The `routes.yaml:20,22` comments say "read-only listing by entity ref (RLS-scoped)" and "download URLs, metadata, inline preview". RLS is tenant-only, the handlers don't own-scope, and `/files/entity/*` is granted for every method, not read-only.
3. `schedule_routes.go:93` `RegisterWithPermissions` references `schedules:read`, `schedules:write` and `schedules:test`, which are absent from `configs/reference/permissions.json`.
4. The `file_routes.go:45` "(admin only)" and `secure_file_serving_handler.go` "admin"/"agent" checks rely on role strings no seeded role has.
5. Role sources:
   - The vendor role holds permissions in both the YAML templates and the catalog (`maintenance:update:assigned`, `invoices:create:own`, …), yet vendors cannot sign in (`routes.yaml:34-36`).
   - The starter catalog has no vendor role.
   - The enterprise catalog gives the vendor `messages:*:assigned` and `maintenance:schedule`; professional does not, which matches its YAML, where they are commented out.
   - No other YAML vs catalog disagreement for renter, property_owner or vendor.
6. The comment at `reporting_routes.go:141` presents analytics as live metrics, but they come from `NewMockDataAggregator()`.
7. CLAUDE.md describes RBAC via `PermissionGuard` and permission categories (maintenance, reporting …), but most of these backend groups enforce no permissions.

## 7. Not verified statically
- Whether any `documents.templates` row has the system tenant with `is_system_template = false` (AZA-08). Needs a DB query.
- The actual downstream effects of `run-now` per schedule type (AZA-04) and of disabled workflow stages (AZA-05). Traced to the handler registration, not to the end.
- Whether `TenantContextMiddleware`'s lazy UoW always stores an ambient tx. It doesn't change any finding here: every ambient tx carries the JWT tenant.
- Casbin enforcement for the few gated routes (notifications, reporting) depends on `AUTHZ_CASBIN_ENFORCE_ENABLED` and enforcer load at runtime.
- Whether a deployed DB role setup (empty `executionRole` in dev) weakens FORCE RLS for the tables relied on above.
