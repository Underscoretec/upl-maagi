# Feature → Role Access Matrix

Comprehensive, cross-module mapping of **which role may reach which feature, and at what
access level** — the governance artifact that was deferred in the role templates (see the
`agency_staff` comment in `configs/roles/real-estate-enterprise.yaml`: *"full definition
deferred to the app-wide audit"*). It consolidates the partial matrices that already exist
(`docs/proposals/agency/financial-access-matrix.md`,
`docs/proposals/agency/home-and-leasing/permission-matrix.md`,
`docs/implementation/user/role/ROLE_PERMISSION_MATRIX.md`) and extends them to every module.

**Source of truth:** `configs/roles/real-estate-enterprise.yaml` (role → permission patterns),
applied to tenants via the YAML-driven role template service. This doc *proposes the proper
access per feature* (analysis below), then reconciles it against that YAML and the live DB so
drift and stubs (notably `agency_staff`) can be fixed by updating the YAML + re-backfilling.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-25 | Initial app-wide draft. Determines proper access per main feature for all 19 roles; flags `agency_staff` as deliberately stubbed and proposes its baseline; lists the YAML/DB reconciliation + remediation plan. |
| 0.2 | 2026-10-25 | Review feedback: (1) use **Renter (REN)** for the person + recommend renaming the `tenant` role slug → `renter`; (2) flag `compliance_officer` on the platform `admin_dashboard` → move to `agency_dashboard`; (3) add the owner-only **Insights / Agency Performance** feature (consolidates all business KPIs, separate from Financial Operations; companion pp. 5/11/39); (4) elevate `agency_staff` to read **+ basic write** (add portfolio/properties/maintenance now; owners/engagements blocked on the model gap) and clarify the write model (functional roles vs full `agency_admin`). Noted the unguarded `POST /owners` route. |
| 0.4 | 2026-10-26 | Record the **subscription-plan insight**: `configs/roles/*.yaml` are per-plan templates (starter/professional/enterprise) that duplicate shared roles → 4-way drift. Link the new DB-first design ([db-first-role-templates.md](./db-first-role-templates.md)) as the resolution; the owners/renters/leases template sync was done for Enterprise + all existing tenants (migrations), with Professional/Starter new-tenant sync deferred to DB-first rather than patching three YAMLs. |
| 0.3 | 2026-10-25 | **Decision: option (a)** — model `leases`/`renters`/`owners` as first-class read+write resources + guard the routes (incl. `POST /owners`). Added the **financial dashboard cleanup** (scope `financial_dashboard` to Financial Operations; strategic KPIs move to Insights). Added the **change-path caveat** (dual-update YAML + migration until DB-first) and a §Related pointer to the backlog item *"RBAC: move role templates DB-first (retire the YAML seed)"*. |

---

## Legend

**Access level** (increasing): `—` none · `V` view/read · `M` manage (create/update) ·
`A` approve/sensitive action (clear, reverse, disburse-approve, verify) · `F` full (manage +
approve + delete). A cell may combine level + **scope**:

**Scope:** `(all)` tenant-wide · `(reg)` region · `(off)` office · `(team)` team ·
`(asg)` assigned · `(own)` own records only. Absence of a scope = tenant-wide.

`†` = **recommended change** from the current YAML template (gap or over/under-grant — see §Reconciliation).

## Roles (codes used in the matrix)

| Code | Role (slug) | UI profile | Level | Intent |
|---|---|---|---|---|
| OWN | `agency_owner` | agency_dashboard | 1 | Founding member — full control + billing/subscription |
| ADM | `agency_admin` | agency_dashboard | 2 | Enterprise admin — full system access |
| MGR | `agency_manager` | agency_dashboard | 3 | Multi-office operations + regional oversight |
| OFM | `office_manager` | agency_dashboard | 4 | Single-office management |
| PM | `property_manager` | agency_dashboard | 5 | Portfolio oversight; view-only financial |
| TL | `team_leader` | agency_dashboard | 5 | Team/department lead; performance oversight |
| SPA | `senior_property_agent` | property_dashboard | 6 | Senior agent + mentoring |
| PA | `property_agent` | property_dashboard | 7 | Standard leasing/management agent |
| LA | `leasing_agent` | property_dashboard | 7 | Listings + tenant applications + handover |
| MC | `maintenance_coordinator` | property_dashboard | 7 | Maintenance + vendors + handover |
| STAFF | `agency_staff` | agency_dashboard | 8 | **Baseline internal staff — operational read + basic write (portfolio/leases/maintenance); no financial, no admin** (see §agency_staff) |
| FM | `finance_manager` | financial_dashboard | 3 | Full financial control |
| ACC | `accountant` | financial_dashboard | 4 | Accounting/bookkeeping ops |
| CA | `collections_agent` | financial_dashboard | 6 | Renter collections + arrears |
| LM | `legal_manager` | agency_dashboard | 4 | Legal + arrears case management |
| CO | `compliance_officer` | **agency_dashboard †** (currently `admin_dashboard`) | 3 | Audit + regulatory oversight — see §CO dashboard |
| OWNER | `property_owner` | owner_portal | 5 | External — owns properties |
| VND | `vendor` | vendor_portal | 6 | External — service provider |
| REN | `renter` **†** (currently slug `tenant`) | renter_portal | 6 | External — **renter** (the person renting); **distinct from the org "tenant"** — see §Renter vs Tenant |

> `system_admin` / `platform_admin` (platform) are cross-tenant and governed separately
> (`admin_dashboard`, full platform access); out of scope for this agency-tenant matrix. **Note:
> `admin_dashboard` is the platform-admin UI** — no agency-tenant role should use it (see §CO).

---

## Master matrix

### Table A — Agency operational roles

| Feature | OWN | ADM | MGR | OFM | PM | TL | SPA | PA | LA | MC | STAFF |
|---|---|---|---|---|---|---|---|---|---|---|---|
| **Insights / Agency Performance** (Pilotage) | **F** | F‡ | — | — | — | — | — | — | — | — | — |
| Properties | F | F | F(reg) | F(off) | M(asg)+V | V(team) | F(asg) | V+M(asg) | V+M(asg) | V | **M †** |
| Listings | F | F | F(reg) | F(off) | V | V(team) | F | M(own) | M(own) | V | **V †** |
| Leasing pipeline (prospects/viewings/applications) | F | F | F(reg) | F(off) | — | — | F | F(own) | F(own) | — | **V †** |
| Leases / Rentals (engagements) | F | F | F(reg) | F(off) | M(asg) | V(team) | M(asg) | M(asg) | M(asg) | V | **M †⛔** |
| Renters | F | F | F(reg) | F(off) | V | V(team) | M(asg) | M(asg) | M(asg) | V | **M †⛔** |
| Owners | F | F | F+approve(reg) | M(off) | V | — | V | V | V | — | **M †⛔** |
| Move-in / Move-out (handover) | F | F | M | M | M | — | — | — | M | M | **V †** |
| Maintenance & Work Orders | F | F | F(reg) | F(off) | V | — | — | V | V | F | **M †** |
| Vendors | F | F | F(reg) | F(off) | V | — | — | — | — | F | **V †** |
| Documents | F | F | M | M | V | V(team) | V | V(asg) | V(asg) | V | **V †** |
| Tasks (My Work) | F | F | M | M | M | V(team) | M | M | M | M | M |
| Notifications / Messaging | F | F | F | F | F | V | F(clients) | F(clients) | F(clients) | F(vendors) | V |
| Reports & Analytics | F | F | F(reg) | F(off) | V(own) | V(team) | V | V(own) | V(own) | V(own) | **V(own) †** |
| Settings | F | F | M(reg) | — | — | — | — | — | — | — | — |
| Users & Roles | F | F | M(reg) | M(off) | — | V+coach(team) | coach(jr) | — | — | — | — |
| Financial / Billing / Collections | F | F | see Table B | see Table B | V-only | — | — | — | — | — | **— (no financial)** |

`‡` agency_admin reaches Insights only via its `*:*` wildcard; the **dedicated gate must be
owner-scoped** (see §Insights). `⛔` = intended write is **blocked by the permission-model gap**
(no agency-level write resource for leases/renters/owners today — see §Permission-model gap).

### Table B — Finance, legal/compliance & external roles

| Feature | FM | ACC | CA | LM | CO | OWNER | VND | REN |
|---|---|---|---|---|---|---|---|---|
| Insights / Agency Performance | — | — | — | — | — | — | — | — |
| Financial control center (`financial_control`) | V | V | — | V | V(audit) | — | — | — |
| Agency financials / statements (`agency_financials`) | V | V | V | V | V(audit) | — | — | — |
| Invoices | F | F | V | — | V(audit) | F(own) | F(own) | V(own) |
| Payments | F | A(process) | — | — | V(audit) | F(own) | V(own) | F(own) |
| Collections / arrears (`collections`) | F | M | M | M | — | — | — | — |
| Reconciliation | M | M | M | — | — | — | — | — |
| Owner disbursements | prepare+**A** | prepare | — | — | — | V(own) | — | — |
| Commissions | F | A(calc) | — | — | — | — | — | — |
| Tax | V | V | — | V | V(audit) | — | — | — |
| Payment gateways | V | — | — | — | — | — | — | — |
| Payment clear / reverse (`lease:payment:*`) | A | — | — | — | — | — | — | — |
| Audit & Compliance | audit | — | — | audit | F | — | — | — |
| Properties (context) | V | — | — | — | V+audit | V/M(own) | V(asg) | V(rented) |
| Leases / Rentals | — | — | — | V | — | V(own) | — | F(own) |
| Maintenance | — | — | — | — | — | F(own) | M+complete+schedule(asg) | F(own) |
| Reports & Analytics | F | V(finance) | V | V(own) | V(compliance) | F(own) | V(own) | — |
| Documents | V | V | — | V | V+verify | V(own) | V(asg) | F(own) |
| Tasks (My Work) | — | — | M | M | — | — | — | — |
| Amenities | — | — | — | — | — | — | — | book+manage(own) |

---

## Per-feature analysis (why each level)

Each feature states the capability, who legitimately needs it, and the reasoning behind the
boundaries. Where the determination differs from the current YAML, it is marked `†` and
detailed in §Reconciliation.

### Insights / Agency Performance (Pilotage)  — NEW, owner-only
The agency-leadership **"Performance de l'agence / Agency Performance"** view (nav: *Pilotage →
Performance*; Dashboard-Positioning companion pp. 5, 11 & 39). It is the **single consolidated home
for all business KPIs**, and — per p. 5 — a **separate leadership view, deliberately NOT part of
Financial Operations**: Financial Operations is the current-month operational queue (expected vs
collected, unreconciled payments, arrears, ready-to-disburse, blocked payouts, statement
readiness), whereas Insights is the **multi-period strategic** view. All scattered business KPIs
should be **consolidated under this menu**.

**Accounting rule (p. 5):** renter payments, security deposits and owner funds are *liabilities /
client funds* until the accounting event turns an amount into agency revenue — a high collection
total does **not** prove profitability. Insights therefore reports *agency-earned* revenue
distinctly from collections/owner funds.

**Four performance layers (p. 5):**
1. **Agency economics** — commission revenue, fees, expenses, gross margin, cash available to the agency (filters: month, service, branch, property manager).
2. **Portfolio performance** — occupancy, vacancy loss, arrears, collection rate, lease renewal (filters: owner, property, unit type, geography).
3. **Relationship health** — owner retention, renter retention, disputes, SLA compliance (filters: owner/renter segment, staff/team).
4. **Operational efficiency** — time to reconcile, clear, disburse, resolve exceptions (filters: channel, workflow, assignee, aging).

**Access: `agency_owner` only.** This is the leadership economics view; it must **not** be exposed
to the broadly-held financial-view roles. There is **no dedicated permission today** (no
`insights:*` / `performance:*` slug; the only `/performance` route is the system-admin one), so a
new owner-scoped gate is required — proposed **`insights:view`** (held by `agency_owner`; reachable
by `agency_admin` only through its `*:*` wildcard).

### Properties
Core asset registry. **Leadership** (OWN/ADM) full; **operations managers** full within their
geographic scope (MGR region, OFM office). **Agents** (SPA full on assigned, PA/LA view + edit
assigned) manage the properties they work. **PM** edits assigned + views the portfolio.
**MC/FM/CO** need read context (maintenance planning, financial attribution, audit). **External
owners** view/update their own; **vendors/renters** view only what they're assigned/renting.
**STAFF** should **create + edit** properties (`properties:create`/`properties:write` exist) —
per the user's expectation that baseline staff add portfolio items.

### Listings & Leasing pipeline (prospects / viewings / applications)
The sales/leasing funnel. **Agents** own this (SPA tenant-wide, PA/LA on their own records).
Managers oversee within scope. **STAFF** should *view* listings and pipeline for coordination
(reception, scheduling) but not own records — a baseline staffer books viewings and answers
prospects without being the assigned agent.

### Leases / Rentals & Renters (engagements)
Tenancy lifecycle. Agents + managers manage within scope; **REN** manages its own lease;
**LM** views leases for arrears cases. **STAFF** should **create + edit** engagements
(leases/rentals) and renters — per the user's expectation that baseline staff add engagements.
**⛔ Blocked:** there is no agency-level lease/renter write permission today (only `lease:*:own`
for the renter portal; no `renters:*` resource) — see §Permission-model gap. The write intent
can't be granted until first-class `leases`/`renters` resources are added.

### Owners
Owner records + onboarding approval. MGR holds `owners:approve` (bug #88); OFM manages within
office. **STAFF** should **create + edit** owners (add portfolio owners). **⛔ Two problems:**
(1) there is **no `owners:create`/`owners:write` permission** — `owners:*` has only `approve`;
(2) the `POST /owners` (`CreateOwner`) route has **no `RequirePermission` guard** at all (unlike
`PATCH /owners/:id` and `bulk-status`, which require `owners:approve`) — so owner creation is
currently gated only by the route group's base auth, not an action permission. Both need fixing as
part of modelling owners as a first-class CRUD resource (§Permission-model gap).

### Move-in / Move-out (handover)
The `move:*` handover workspace. Granted to the roles that run handovers (MGR, OFM, PM, LA, MC
per YAML). **STAFF** should **view** handover status (front-desk visibility); managing stays
with the handover roles.

### Maintenance & Work Orders / Vendors
**MC** owns both (`maintenance:*`, `workorders:*`, `vendors:*`). Leadership + scoped managers
full. Agents view. **VND** acts on assigned work orders (update/complete/schedule). **OWNER/REN**
manage their own requests. **STAFF** should **create + edit** maintenance requests
(`maintenance:create`/`maintenance:write` exist — grantable now); vendors stays view-only for STAFF.

### Financial family — control center, statements, invoices, payments, collections, reconciliation, disbursements, commissions, tax, gateways, clear/reverse
This is the already-ratified `financial-access-matrix.md`, reproduced in Table B. Key points:
- **FM** = full financial control incl. `lease:payment:clear/reverse` and disbursement **approve**.
- **ACC** = operational finance (invoices full, payments process, commissions calculate,
  disbursements *prepare* but **not** approve — separation of duties).
- **CA** = collections/arrears + reconciliation; view-only elsewhere.
- **MGR/OFM/PM/LM** = view-tier financial visibility per their YAML (`financial_control:view`,
  `agency_financials:view`, etc.); PM is explicitly **view-only** financial.
- **STAFF** = **no financial access at all** (by design — "no financial"). This boundary is
  correct and must be preserved.
- **OWNER** = own invoices/payments (read-tier financial after the scope-bleed fix,
  `financial:read:own`, see permission-matrix.md §4). **VND** = own invoices + read own payments.
  **REN** = own payments + view own invoices.

### Reports & Analytics / Dashboards / Forecasting
Scoped to each role's data domain (region/office/team/own/finance/compliance). **STAFF** gets
`reports:read:own` (correct today).

### Documents
Read for most operational roles (scoped); **CO** adds `documents:verify`; **REN/OWNER/VND**
own/assigned. **STAFF** should read operational documents it's working with.

### Renter vs Tenant (terminology)  — #1
The platform overloads **"tenant"**: it is both the **organization** (the agency — `tenant.organizations`,
`app.current_tenant()`, RLS) *and* the person renting. To remove the ambiguity, this matrix uses
**Renter (REN)** for the person. The role **slug is still `tenant`** (`renter_portal`); renaming it
to **`renter`** is recommended in both the templates and the code so the domain term matches the UI
("Renter"/"Locataire") and never collides with the org-tenant. That rename touches the YAML
templates, `default_assignments.default_tenant_role`, the `tenant`→`renter` role lookups in the
renter accept/invite path, and FE profile mapping — it is a **coordinated change**, tracked as its
own item (not a drive-by).

### CO dashboard — compliance_officer on `admin_dashboard`  — #2
`compliance_officer` is currently mapped to **`admin_dashboard`**, which is the **platform-admin UI**
(shared only with `platform_admin`/`system_admin`). A **tenant-level** compliance officer should not
land in the platform console. Recommended: move it to **`agency_dashboard`** (or `financial_dashboard`
if its day-to-day is audit-of-finance), keeping its audit/compliance permission set unchanged. This
is a UI-profile correction, not a permission change.

### Financial dashboard cleanup — the "financial officer" UI
The `financial_dashboard` profile (used by **finance_manager / accountant / collections_agent**)
needs the same tidy-up. Per the leadership-view principle (companion p. 5: *"Do not overload
Financial Operations with strategic analytics"*), this dashboard should be scoped to **Financial
Operations** — the current-month operational queue (expected vs collected, unreconciled payments,
arrears follow-up, ready-to-disburse, blocked payouts, statement readiness) — and the **strategic,
multi-period business KPIs should move out to the owner-only Insights view** (§Insights). Treat this
as a dashboard-content cleanup paired with the Insights build; the permission sets for the three
finance roles are unchanged.

### Users & Roles
Admin-tier. OWN/ADM full; MGR/OFM manage + assign within scope; TL coaches team; SPA coaches
juniors. Everyone else (incl. **STAFF**) none — a baseline staffer must **not** manage users.

### Settings
OWN/ADM full; MGR writes within region; OFM reads. Everyone else none (incl. STAFF).

### Audit & Compliance
**CO** full; **FM/LM** audit; others none. Preserves the independence of the compliance function.

### Tasks (My Work) & Notifications / Messaging
`tasks:read/write` + `notifications:*` are near-universal for internal roles (the Home "My Work"
surface). Messaging scopes to the audience each role serves (clients/vendors/own). **STAFF** keeps
tasks + notifications (correct today).

### Amenities
Tenant-only (`amenities:book`, `amenities:manage:bookings`).

---

## Reconciliation — current vs proposed (the gaps to fix)

### 🔴 `agency_staff` — deliberately stubbed; the headline gap
**Current** (YAML + DB, 435 perms = wildcard expansion of 5 patterns):
`properties:read`, `notifications:*`, `reports:read:own`, `tasks:read`, `tasks:write`.

**Problem:** a baseline operations staffer can view *properties* but **cannot view or touch**
listings, leasing pipeline, leases, renters, owners, maintenance, move/handover, or documents — so
it can't perform routine coordination work, let alone **add portfolio items** (owners/properties/
engagements, leases/rentals, maintenance) as the user expects. This matches the user report
("agency_staff appears to not have proper access") and the YAML's own deferral note.

**Determined scope: operational read + *basic write* (no financial, no admin, no money movement).**
Per the user, baseline staff add portfolio items. Where the permission exists, grant it now;
where it doesn't, it's blocked on the model gap below.

**Grantable today** (slugs verified in `user_management.permissions`):
```yaml
# reads
- "listings:read"
- "prospects:read"
- "viewings:read"
- "applications:read"
- "move:view"
- "documents:read"
# basic write (user's "add portfolio items" expectation)
- "properties:create"
- "properties:write"
- "maintenance:create"
- "maintenance:write"
```
keeping the existing `properties:read`, `notifications:*`, `reports:read:own`, `tasks:read`,
`tasks:write`. **Explicitly NOT added:** any `financial*`, `collections`, `disbursements`,
`tax`, `invoices`, `payments`, `users`, `roles`, `settings`, `audit` — preserving the "no
financial, no admin" intent.

**⛔ Blocked on the model gap — owners / leases-rentals / renters.** The user wants staff to add
*owners* and *engagements (leases/rentals)* too, but there is **no agency-level write (or even
read) permission** for these — only `lease:*:own` for the renter portal, `owners:approve`, and no
`renters:*` at all. So that part of the write intent **cannot be granted until** first-class
resources are modelled (next section).

> **On "a different role vs agency_admin":** the model already offers write *without* full admin —
> `property_agent` (`properties:write:assigned`, listings/pipeline), `office_manager`
> (`properties:*:office`), `property_manager` (`properties:write:assigned`), `maintenance_coordinator`
> (`maintenance:*`). So "basic write" users need **not** be given `agency_admin` (full `*:*`). The
> determination above elevates `agency_staff` itself to a light read+write baseline; teams that want
> stricter separation can instead assign the functional role that matches the job. Either way,
> `agency_admin` (full control) should be reserved for actual administrators.

### 🔴 Permission-model gap — leases, renters, owners have no agency-level read resource
The fine-grained permission catalog (`user_management.permissions`) covers properties, listings,
prospects, viewings, applications, maintenance, move, documents, and the financial family — but
**not** leases, renters, or owners as agency-viewable resources:
- `lease:*` exists only as `lease:*:own` / `lease:read:own` / `lease:renew` (tenant-portal scope).
- `owners:*` exists only as `owners:approve`.
- there is **no** `renters:*` / `renter:*` resource at all.

So agency roles' access to the Leases, Renters, and Owners screens is **not gated by dedicated
permissions** today — it's implicitly gated by `properties:*` or by endpoint-level checks. This
is why the matrix rows for those features (Table A) are marked `†`: the intended access can't be
expressed in the current model.

**✅ Decision (2026-10-25): option (a).** Introduce **first-class `leases` / `renters` / `owners`
resources with read + write (+ manage/approve) permissions** and wire them into the rental/owner
endpoints (replacing the coarse `properties:*`/base-auth gating). Concretely:
- Add the permission slugs (`leases:read|write|…`, `renters:read|write|…`,
  `owners:read|write|create|approve|…`) to the permission catalog.
- Apply `RequirePermission` on the rental/owner routes — **including the currently-unguarded
  `POST /owners`** (`CreateOwner`).
- Grant them to each role per this matrix (agents/managers manage within scope; STAFF gets
  read + basic write; renter portal keeps `:own`).
Until these land, STAFF's lease/renter/owner access remains limited to what `properties:*` covers.

### Other roles — confirm, don't assume
The other 18 roles' YAML definitions already encode intent and broadly match this matrix. Two
checks are owed before closing this out (verification, not redesign):
1. **DB-vs-YAML drift per role** — re-run the YAML-driven backfill in a dry-run and diff each
   role's live `role_permissions` against the template; fix any role whose DB set diverges from
   its YAML (e.g. from historical partial seeds). The `agency_staff` 435 figure is *expansion*,
   not drift — confirm the same for peers.
2. **Scope-matcher caveat** — the runtime permission matcher **ignores scope** on unscoped
   agency checks (see the `property_owner` `financial:read:own` note in
   `permission-matrix.md §4`). Any newly-added `*:read` for STAFF must be validated so an
   action-wildcard doesn't bleed through an unscoped check.

---

## Remediation plan

> **Change-path caveat (until role templates go DB-first).** The default role→permission set lives
> in **three** places that must stay in sync — `configs/roles/*.yaml` (new tenants, via
> `RoleTemplateService.ProvisionRoles`), **a migration** (existing tenants), and the live
> `role_permissions` (runtime authority Casbin reads). So every matrix change below must update
> **both** the YAML **and** a migration/backfill for existing tenants. This dual-update is exactly
> what the backlog item **"RBAC: move role templates DB-first (retire the YAML seed)"**
> (`BACKLOG.md`) proposes to end — see §Related.

1. **STAFF quick win (unblocked now)** — add the grantable read + basic-write slugs from
   §`agency_staff` (reads: `listings:read`, `prospects:read`, `viewings:read`, `applications:read`,
   `move:view`, `documents:read`; writes: `properties:create`/`write`, `maintenance:create`/`write`)
   to `agency_staff` in `configs/roles/real-estate-enterprise.yaml` (+ any other plan template
   carrying it), replacing the "deferred to the app-wide audit" comment with a reference to this
   matrix, **and** a backfill for existing tenants (per the caveat above).
2. **Model leases/renters/owners as first-class resources — option (a), decided** — add the
   `leases`/`renters`/`owners` read + write (+ manage/approve) permission slugs, apply
   `RequirePermission` on the rental/owner routes **including the unguarded `POST /owners`**, and
   grant per this matrix (incl. STAFF read + basic write). Unblocks the STAFF write on engagements
   and owners.
3. **Insights / Agency Performance (#3)** — build the owner-only *Pilotage → Performance* view that
   consolidates all business KPIs (four layers: agency economics, portfolio performance,
   relationship health, operational efficiency), separate from Financial Operations; gate it with a
   new **`insights:view`** permission granted to `agency_owner` only.
4. **Financial dashboard cleanup** — scope `financial_dashboard` to Financial Operations and move
   its strategic multi-period KPIs to the Insights view (pairs with step 3). Content cleanup;
   finance-role permissions unchanged.
5. **CO dashboard (#2)** — change `compliance_officer.ui_profile` from `admin_dashboard` (platform
   console) to `agency_dashboard` in the templates + backfill; permissions unchanged.
6. **Renter rename (#1)** — coordinated change: rename the `tenant` role slug → `renter` (templates,
   `default_assignments`, the renter accept/invite `tenant`→`renter` lookup, FE `renter_portal`
   mapping), so the person is never confused with the org-tenant. Tracked as its own item.
7. **Reconcile peers** — dry-run diff all 19 roles DB-vs-YAML; remediate any drift (the
   `agency_staff` 435 figure is wildcard *expansion*, not drift — confirm the same for peers).
8. **Verify** — log in as an `agency_staff` user in a real tenant (not sysadmin) and confirm the
   operational read + basic-write surfaces render; confirm financial/admin remain blocked; confirm
   `compliance_officer` lands on the agency dashboard; confirm Insights is owner-only; re-run the
   authz enforcement/reconciliation tests.

## Related

### The `configs/roles/*.yaml` files are *subscription-plan* templates, not roles
Important framing: `configs/roles/` holds **three per-plan role templates** —
`real-estate-starter.yaml`, `real-estate-professional.yaml`, `real-estate-enterprise.yaml` — one per
subscription tier. The **same role is duplicated across plans** (e.g. `agency_manager`,
`property_agent` live in both professional and enterprise), so a single access change can need edits
in up to 3 files **plus** a migration **plus** the live `role_permissions` **plus** the Casbin seed
loader (which globs the same files) — a 4-way drift. The owners/renters/leases increments showed
this directly: the migration fixed existing tenants on all plans (it keys off the role slug), but the
template grant had to be added per plan file, and only Enterprise was synced — leaving new
Professional/Starter tenants short until their files are patched too. **The resolution is DB-first,
not patching three YAMLs.**

- **RBAC: move role templates DB-first (retire the YAML seed)** — `BACKLOG.md` (PENDING,
  architecture); design: [db-first-role-templates.md](./db-first-role-templates.md). Role create/edit
  APIs already exist (`POST`/`PUT /api/v1/roles`) and Casbin already reads the DB; what's pending is a
  DB-managed **template catalog** (keyed by `template_type` + `plan_type`) so provisioning + the
  Casbin seed read the catalog instead of disk YAML. Landing it collapses the per-plan duplication and
  the dual/triple-update caveat into a single catalog migration, and makes *this matrix* the spec the
  catalog implements rather than a doc shadowing three YAMLs.

## Out of scope
- `system_admin`/platform cross-tenant access (governed separately).
- The policy-engine mechanics (Casbin is enforcing by default); this doc defines *what* access
  each role should have, not *how* it is enforced.
- Per-tenant customization of role sets (tenants may clone/edit roles post-provisioning); this
  matrix governs the **default templates**.
