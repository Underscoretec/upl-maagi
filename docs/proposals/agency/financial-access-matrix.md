# Financial Access Matrix — roles × financial features

> **Scope.** This is **phase 1** (financial features) of a planned **app-wide** access audit that maps every main feature → role/permission (see "Next phase"). It is deliberately financial-only.

## Revision History

| Date | Rev | Notes |
|---|---|---|
| 2026-10-18 | 0.1 (draft) | Initial draft — problem, confirmed findings (role catalog, role-membership data gap). |
| 2026-10-18 | 0.2 (draft) | Current-state gate inventory, proposed matrix, prioritized gaps + implementation plan (from the RBAC code audit). |
| 2026-10-18 | 0.3 (draft) | Approval authority & escalation-to-owner model; `agency_admin` over-privilege flagged for future narrowing; Tax separated onto its own `tax:view`; added `collections_agent` + generic `agent`; app-wide access audit noted as the next phase. |
| 2026-10-18 | 0.4 (draft) | Increment 4: provisioned all four new agency roles for every existing tenant (migration `20261018204026`) after finding they existed in 0–1 of 87 tenants; flagged the `legal_manager`-cannot-open-Arrears matrix gap. |
| 2026-11-14 | 0.5 (draft) | Approval-authority policy to be implemented as registry knobs in the `approvals` config group (`approvals.payouts.manager_limit` + flagged types), sharing the mechanism first shipped for proforma lease terms. |
| 2026-12-13 | 0.6 (draft) | Tax writes split onto `tax:manage` (owner, admin, finance manager, accountant); reads stay `tax:view`. Gate inventory, grants and implementation status updated. |
| 2026-10-18 | 0.5 (draft) | Increment 5: granted `legal_manager` `collections:view` (migration `20261018221431` + YAML) so it can open the Collections/Arrears queue it is named for. |

## Problem

The new Finance surfaces (Control Center, Collections, Payment Center, Statements, Ledger, …) are effectively usable only by **Agency Admin** and **Agency Owner** today. Other roles that should have financial access — Finance Manager, Accountant, Agency Manager — do not, and there is **no documented access matrix** stating which role gets which financial feature. We need (1) a documented role × feature matrix, (2) the permission gates (endpoint, nav, route guards) aligned to it, and (3) the data/role-assignment gaps that block it fixed.

### Reproduction (dev, KCRA Homes, 2026-10-18)

- `admin@kcra.com` (agency_admin) → `GET /api/v1/reporting/control-center` → 200.
- `finance@kcra.com` (finance_manager) → **403** `"Renters can only access their rental information"`, despite being a finance user.

## How access is enforced (mechanics)

1. **Route permission gate** — `authMiddle.RequirePermission(resource, action)` (Casbin). Wildcard-aware (`*:*`, `financial:*` satisfy a concrete check) and the runtime matcher **ignores scope suffixes** (`:region`/`:own` behave like the unscoped slug — see the property_owner caveat in `configs/roles/real-estate-enterprise.yaml:429`).
2. **Persona allowlist** — `DataAccessMiddleware` (`internal/shared/presentation/middleware/data_access.go:15`) runs before the permission check on most groups and allow/denies by **role name** (the renter/owner/vendor guards).
3. **Grants** are authoritative in the DB (`role_permissions`), read via SECURITY-DEFINER `app.list_role_permissions(role_id)` (recursive parent inheritance; surfaces global wildcard rows). New tenants seeded from `configs/roles/*.yaml`; existing tenants backfilled by migrations.

### The renter-guard (root cause of the repro)

`data_access.go:257` returns `"Renters can only access their rental information"` inside `if isTenant(userRoles)`. `isTenant` (`:432`) matches **role name** only (`Tenant`/`Renter`/`tenant`/`renter`) — not ui_profile or permissions. A user with an **empty `user_roles` membership** is not caught by `isTenant` directly, but resolves to **no permissions**, so every `RequirePermission` gate 403s; and where the request carries a renter role-name by default, the guard fires. Either way the fix is the same: give the user real role membership + the right grants.

## Approval authority & escalation to owner

A single binary `disbursements:approve` permission **cannot express** "this approval must escalate to the owner." We model approval as a **two-tier authority** on top of the permission:

- **accountant** → `disbursements:prepare` only (assembles payout batches; cannot approve).
- **agency_manager** → routine approvals, **up to a configurable authority limit**.
- **agency_owner** → the **escalation authority**: approvals above the manager's limit, or flagged types (e.g. first payout to a new beneficiary), require owner approval. (`agency_admin` can approve today only because of its temporary over-privilege — see below — not because approval is an administrative function.)

The current model has **no amount limits** — approval is all-or-nothing. So there is an interim choice (see Decision A):

- **A1 — owner-only approval (guaranteed escalation, simplest now):** `agency_manager` prepares/reviews but **cannot approve**; `agency_owner` is the sole approver. Every approval "escalates" to the owner by construction. Bottlenecks the owner but needs no new capability.
- **A2 — manager approves, owner escalation deferred:** grant `disbursements:approve` to both `agency_manager` and `agency_owner` now; the **approval-limit / flagged-type routing** that actually enforces escalation ships later as a tracked capability. Until then both can approve any amount (escalation not yet enforced).

The target state (both options converge on it) is: manager approves ≤ limit, owner approves above/flagged — enforced by an **approval-policy** (amount thresholds + flagged-type routing), tracked as a follow-up capability regardless of A1/A2. It will be the `approvals.payouts.*` knobs in the shared `approvals` config group (see [`leases/create-lease-ux-consolidation.md`](./leases/create-lease-ux-consolidation.md) §6), not a payouts-only setting.

## agency_admin — temporary over-privilege (future narrowing)

`agency_admin` currently holds `*:*` (everything, including all financial). The intended end-state is to **limit `agency_admin` to administrative activities** (user/role management, org config, integrations) and route financial authority through the finance roles and the owner. **Not urgent** — tracked as a follow-up; this phase leaves `agency_admin` as-is but records the intent so the matrix below shows its *target*, not just today's reality.

## Current-state gate inventory

| Feature | Endpoint (file:line) | API gate | FE nav computed (`StableEnhancedNavigation.vue`) |
|---|---|---|---|
| Control Center | `GET /reporting/control-center` (`reporting_routes.go:194`, in-handler `kpi_handler.go:250`) | `financial:view` | `canViewControlCenter` → `financial:view` (fail-open) |
| Collections | `GET /collections` (`financial_routes.go:726`) | `collections:view` | `canViewCollections` → `collections:view` (fail-open) |
| Payment Center (payouts) | `POST /disbursements` (`:519`), vendor/renter payouts (`:199`,`:202`), owner payouts (`:271`) | `financial:create` | `canPrepareDisbursements` → `disbursements:prepare` |
| Disbursement cleared-funds | `GET /disbursements/cleared-funds` (`:516`) | `agency_financials:view` | — |
| Invoices | `invoiceRoutes` (`:102`+) | `financial:read` / `:create` / `:update` | (Finance group → `canViewFinancial` = `financial:view`) |
| Rent Notices (renter statements) | `SetupRenterStatementRoutes` (`:772`+) | `financial:read` / `:update` | (Finance group) |
| Expenses | `expenseRoutes` (`:337`+) | `financial:read/create/update/delete` | (Finance group) |
| Vendors (moved to Operations) | `vendorRoutes` (`:358`+) | `financial:read/create/update` (generic) | (Operations group) |
| Statements workspace | `GET /statements` (`shared/statements/http/routes.go:22`) | `agency_financials:view` | `canViewAgencyStatements` → `agency_financials:view` |
| Ledger / accounts | `accountRoutes` (`:227`+), `ledger-adjustments` (`:373`+) | `financial:read` / `:create` / `:update` | `canViewGeneralLedger` → `financial_control:view` (fail-open) |
| Tax (dashboard + documents) | `tax_routes.go` `taxPermissionGate` | reads (GET) `tax:view`; every write (POST/PUT/PATCH/DELETE) `tax:manage`; statement PDFs (`POST /tax/statements/*`) `tax:view` | Tax group → `canViewTax` = `tax:view` (fail closed); write buttons → `canManageTax` = `tax:manage` |

### Current role → financial grants (from migrations + YAML templates)

| Role | `financial:view` | `collections:view` | `financial_control:view` | `agency_financials:view` | `disbursements:prepare` / `:approve` | Generic `financial:*` CRUD |
|---|---|---|---|---|---|---|
| agency_owner | ✅ | ✅ | ✅ | ✅ | ✅ / ✅ | ✅ (`*:*`) |
| agency_admin | ✅ | ✅ | ✅ | ✅ | ✅ / ✅ | ✅ (`*:*`) — *to be narrowed* |
| finance_manager | ✅ | ✅ | ✅ | ✅ | ✅ / ✅ | ✅ |
| accountant | ✅ | ✅ | ✅ | **❌** | ✅ / ❌ | read/write |
| agency_manager | ✅ | ✅ | ✅ | **❌** | ❌ / ❌ | region-scoped |
| office_manager | ✅ | ✅ | ✅ | **❌** | ❌ / ❌ | office-scoped |
| compliance_officer | ❌ | ❌ | ❌ | ❌ | ❌ | `financial:read` + `:audit` |
| property_manager | ✅ | ✅ | ❌ | ❌ | ❌ / ❌ | `financial:read` (view-only) |
| legal_manager | ❌ | ✅ | ✅ | ✅ | ❌ / ❌ | `financial:read` + `:audit`, `tax:view` |
| collections_agent | ✅ | ✅ | ❌ | ✅ | ❌ / ❌ | `reconciliation:manage`, `financial:read` |
| agency_staff (baseline) | ❌ | ❌ | ❌ | ❌ | ❌ / ❌ | none (no financial access) |
| property_agent / senior | ❌ | ❌ | ❌ | ❌ | ❌ | `commissions:read:own` only |
| leasing_agent / team_leader / maintenance_coordinator | ❌ | ❌ | ❌ | ❌ | ❌ | (team_leader: `commissions:read:team`) |
| property_owner / renter / vendor (external) | ❌ (by design) | ❌ | ❌ | ❌ | ❌ | own-scoped portal only |

## Proposed access matrix (for review)

Legend: **F** = full (view + create/manage) · **V** = view-only · **Prep/Appr** = prepare / approve payouts · **—** = no access · **P** = own data via portal (not the agency Finance nav). Columns map to the gate slugs above.

| Role | Control Center | Collections | Payment Center | Invoices / Rent Notices | Expenses | Statements | Ledger | Tax | Arrears † |
|---|---|---|---|---|---|---|---|---|---|
| agency_owner | F | F | **Approve (escalation)** | F | F | F | F | F | F |
| agency_admin § | F | F | F | F | F | F | F | F | F |
| finance_manager | F | F | F (prep + approve ≤ limit) | F | F | F | F | F | F |
| accountant | V | F | **Prepare only** | F | F | V ‡ | F | F | V |
| agency_manager | V | V | **Approve ≤ limit** ‡ | V (manage, region) | V | V ‡ | V | V | V |
| office_manager | V | V | — | F (office) | F | V ‡ | V | V | — |
| collections_agent (new) | V | F | — | V | — | V ‡ | — | — | F |
| property_manager ‡ | V (own props) | V (own) | — | V | V | — | — | — | V (own) |
| compliance_officer ‡ | V | — | — | V | V (audit) | V | V | V (legal) | V |
| legal_manager ‡ | — | — | — | V | — | V | V | V (legal) | F |
| agency_staff (baseline, new) | — | — | — | — | — | — | — | — | — |
| property_agent / senior | — | — | — | — | — | — | — | — | — |
| leasing_agent / team_leader / maintenance_coordinator | — | — | — | — | — | — | — | — | — |
| property_owner (external) | — | — | P | P | — | P | P | P | — |
| renter / tenant (external) | — | — | P | P | — | P | P | — | — |
| vendor (external) | — | — | P | P | — | — | — | — | — |

† **Arrears** = the future renter-arrears (Impayés) case queue (separate backlog item) — the matrix reserves its row.
‡ **Cells to confirm** — the debatable judgment calls (see "Decisions needed").
§ **agency_admin** shown at today's full access; the target is to narrow it to administrative activities (see above).

## Gaps & fixes (prioritized)

1. **Role-membership data gap (blocker).** KCRA users `finance@kcra.com`, `manager@kcra.com`, `agent@kcra.com` have a `primary_role_id` but **0 `user_roles` rows** → no permissions → renter fallback. Fix: (a) ensure the user-provisioning/import path writes a `user_roles` membership (not just `primary_role_id`); (b) backfill existing affected users via the YAML role-template service (`feedback_yaml_driven_role_backfill`); (c) make authz never silently downgrade a user who has a `primary_role_id` to renter. Re-verify `finance@kcra` → Control Center 200.
2. **Statements invisible to accountant / agency_manager / office_manager / collections_agent.** They lack `agency_financials:view` (the Statements-workspace gate). Grant per the matrix (at least **V**).
3. **Tax has no permission gate.** Any authenticated agency role can reach `/api/v1/tax/*`. Add a **dedicated `tax:view`** slug (Tax is kept separate from financial access — confirmed) on the tax route group + group nav gate, and grant per the matrix.
4. **Disbursement slug/route divergence + approval tiering.** The API gates on `financial:create`; the nav gates on `disbursements:prepare`; there is no approve enforcement. Align the API to `disbursements:prepare` (prepare routes) and `disbursements:approve` (approve/mark-paid routes), grant per the matrix, and implement the **approval-authority limit + owner escalation** (see "Approval authority"); the amount-limit policy is a tracked follow-up capability.
5. **Missing roles.** Create **`collections_agent`** (collections + arrears case work) and a generic **`agency_staff`** (basic-access baseline — renamed from the vague "agent") in `configs/roles/*.yaml`; also define **`property_manager`** / **`legal_manager`** (today absent from templates).
6. **Ledger nav vs API divergence (lower).** GL nav uses `financial_control:view`; the `/accounts` API uses `financial:read`. Pick one source of truth (recommend `financial_control:view` for the read surface) and align.
7. **Vendors on generic `financial:*` (low).** A dedicated `vendors:*` slug would be cleaner; Vendors now lives under Operations, so low priority — note only.
8. **Fail-open nav computeds (note).** `canViewControlCenter`/`canViewCollections`/`canViewGeneralLedger` show their links when the permission catalog is empty (bootstrap race). Acceptable since the API still gates; documented so it isn't mistaken for a leak.

## Decisions — RESOLVED 2026-10-18

- **A. Approval model interim → A2.** Grant `disbursements:approve` to `agency_manager` now (alongside owner/admin/finance_manager); the amount-limit + owner-escalation routing ships later as the tracked follow-up capability. Until then approval is not amount-limited.
- **B. Statements (view) → confirmed.** `agency_financials:view` granted to accountant, agency_manager, office_manager, collections_agent (view).
- **C. property_manager → confirmed.** View-only Control Center + Collections (own properties), no Payment Center/Ledger.
- **D. collections_agent → confirmed.** Collections F, Arrears F, Control Center/Invoices/Statements V, no Payment Center/Ledger/Tax.
- **E. compliance_officer / legal_manager → confirmed** as proposed (legal/arrears-oriented view; legal_manager manages Arrears).

## Implementation status

1. ✅ **DONE (increment 1, commit 44fabe11f)** — grants for existing roles: `agency_financials:view` → accountant/agency_manager/office_manager; `disbursements:prepare`+`:approve` → agency_manager (A2); new `tax:view` slug + grants. Migration + enterprise/professional YAML mirror.
2. ✅ **DONE (#4, commit 69c12ad65)** — role-membership fix: `Create` persists memberships + backfill migration. Verified `finance@kcra` → Control Center 200.
3. ✅ **DONE (security audit, commit 777c8a1b1)** — the shared no-op `RequirePermission`/`RequireRole` now fail closed (only caller was dead rental code; no live exposure).
4. ✅ **DONE (increment 2, commit e7a3e3f47)** — Tax gated on `tax:view` (real AuthMiddleware wired into the tax routes; FE `canViewTax`); payout-create routes aligned to `disbursements:prepare`. Verified: property_agent → tax/disbursement 403; finance roles pass.
5. ✅ **DONE (increment 3)** — all four roles defined in `configs/roles/real-estate-enterprise.yaml` (`collections_agent`, `agency_staff` [renamed from "agent"], `property_manager`, `legal_manager`) with grants per the matrix + AGIRE mapping; migration grants the existing `property_manager`/`legal_manager` rows. New tenants get all four via `ProvisionRoles`.
6. ✅ **DONE (increment 4)** — provisioned all four new agency roles (`property_manager`, `legal_manager`, `collections_agent`, `agency_staff`) for **every existing tenant** + granted each its full template permission set (migration `20261018204026`). Found & fixed a latent gap: `collections_agent`/`agency_staff` existed in **0/87** tenants and `property_manager`/`legal_manager` in only **1/87** (the demo tenant), so the increment-3 grants were silent no-ops for ~86 tenants. Verified: all four now in 87/87 tenants with uniform grants (demo `property_manager` keeps its pre-existing extra grants — the migration is additive). No persona-allowlist change needed (the new roles fall through `DataAccessMiddleware` to the route `RequirePermission` gate; `property_manager`'s GET-only restriction is compatible with its view-only grants).
7. ✅ **DONE (increment 5)** — granted `legal_manager` `collections:view` (migration `20261018221431` + enterprise YAML) so the "arrears case management / service juridique" role can actually open the Collections/Arrears queue it is named for. Verified: 87/87 tenants.
8. ✅ **DONE (2026-12-13, migration `20261213180537`)** — per-verb `tax:manage`: every tax write route requires `tax:manage` (method-based gate `taxPermissionGate` in `tax_routes.go`, route-table test `tax_routes_permission_test.go`); reads keep `tax:view`; statement-PDF POSTs stay `tax:view`. Granted to `agency_owner`, `agency_admin` (explicit, so it survives narrowing `*:*`) `finance_manager` and `accountant` — the matrix's Tax **F** roles (accountant moved from V to F by product decision, 2026-12-13) — in every tenant, the role-template catalog, `role_catalog.json` and the plan YAMLs. `agency_manager`, `office_manager` and `legal_manager` keep `tax:view` only (matrix **V**): they could write through the old view-only gate and no longer can. FE: `useTaxPermissions` (`canViewTax` / `canManageTax`, both fail closed) hides write buttons; the Tax nav group no longer shows while permissions load.
9. ⏳ **PENDING (backlog)** — professional/starter template parity for the four new roles; Ledger nav-vs-API gate alignment; approval-authority amount limits + owner escalation; property-scoped reads; DB-first role templates; phase-2 app-wide audit.

## Verification

- Live-smoke each financial endpoint on dev KCRA as a user of each relevant role (real-tenant users, not sysadmin — `feedback_test_with_real_tenant_user`); assert 200/403 per the matrix.
- Nav-gate assertions per role (which Finance/Tax items render).
- Re-run the `finance@kcra` → Control Center repro → expect 200.

## Appendix — AGIRE org structure → role mapping

A real agency (AGIRE) is organized into "services" (departments). This validates the role set covers a real structure (our roles carry a `department` field):

| AGIRE department | Role(s) | Notes |
|---|---|---|
| **La Direction** | `agency_owner`, `agency_admin`, `agency_manager` | Leadership tier (full/near-full). `agency_admin` to be narrowed to admin-only (backlog). |
| **Le service Juridique** | `legal_manager` (head), `compliance_officer` | Legal/arrears/compliance — Arrears (Impayés), Statements/Ledger view, tax-legal. |
| **Le service travaux** | `maintenance_coordinator` (internal), `vendor` (external) | Works/maintenance → **Operations**, not Finance (reinforces Vendors → Operations). |
| **Le service commercial** | `leasing_agent`, `property_agent`, `senior_property_agent`, `agency_staff` (baseline); led by `team_leader`/`agency_manager` | Lettings & sales — minimal agency-financial access (own commissions). |
| **Le service comptabilité** | `finance_manager` (head), `accountant`, `collections_agent`; `office_manager` (finance-admin) | Accounting — the core Finance roles. |

Notes: no dedicated "commercial head" role today (`team_leader`/`agency_manager` cover it); `legal_manager`/`property_manager` are real org functions, confirming they belong in the templates (increment 3).

## Next phase — app-wide access audit

This financial matrix is phase 1. The next phase is a **holistic audit mapping every main feature → role/permission across all modules** (Portfolio, Leasing, Sales, Operations, Documents, Admin/Settings, Reporting, Tax), applying the same method: feature → endpoint gate + nav gate + role grants, a proposed matrix, and gap fixes. Tracked in the backlog.

## Out of scope (this phase)

- Building the Arrears view itself (separate backlog item) — the matrix only reserves its access row.
- The config-driven Rent Notices/Invoices consolidation (separate follow-up) — treated here as one billing-document feature.
- The `agency_admin` → administrative-only narrowing (tracked follow-up; not urgent).
- Fine-grained per-property/per-region scope enforcement (the runtime matcher ignores scope today) — known limitation, not fixed here.
