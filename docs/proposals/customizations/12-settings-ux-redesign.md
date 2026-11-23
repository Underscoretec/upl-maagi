# Settings UX redesign — one shell, six logical groups

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-12 | 0.5 | **Built.** The Configuration shell + all 6 migration steps are implemented on branch `feat/first-invoice-country-tenant-resolution` (see *Implementation progress* below). Added the schema-driven-forms + full UI polish as an explicit **deferred** follow-up — the shell is **functional but not yet pretty/consistent**. |
| 2026-10-11 | 0.4 | **Taxonomy confirmed** — product-oriented section set is final. **Scope clarified:** the redesign targets the **Configuration** child under the **Settings** parent menu; **Data Management** stays its sibling under Settings **as-is** (unchanged, not renamed, not in the Configuration taxonomy). **First-invoice model corrected:** defaults set at the **country level (L1) by the platform admin**, with per-field **tenant override (L2)** — not a flat L0 platform default. Implementation starts from this revision. |
| 2026-10-11 | 0.3 | Decisions r2 + renumbered into the `NN-` series (now `12-`). **Nav → left rail (A)**. **Generation schedules → Finance & Payments** (drive renter + owner statements). **Numbering → a new Documents section** (adopted from the agency's alternative grouping; consolidates numbering + templates + doc branding). Added a **B1-aligned vs product-oriented taxonomy** cross-walk — recommendation: product-oriented labels mapped to B1 groups (last IA decision before build). Mockup updated to the recommended set. |
| 2026-10-11 | 0.2 | Agency feedback + open-question answers. **Numbering → a new "General" section** (cross-cutting, not just financial docs). **Role:** config sections are **ADMIN-only**; Personal for all. **Data Management stays self-contained** (no extra discovery step — the current import hub is good as-is). Added a **simplified first-invoice** card goal (sensible defaults + advanced expander). **Axis E is NOT a prerequisite** (B2 is UI-only; E is a backend L0→L1 move). Nav style (rail/tabs/cards) deferred to the **visual mockups**. Generation-schedule group left Financial (Q2 unanswered). |
| 2026-10-11 | 0.1 | Full redesign proposal for the sprawling settings surface. Realizes config-reorg **axis B2** (the frontend IA counterpart of the B1 knob→group registry). Decisions locked: **one shell with Personal as a group**; **proposal-first** (no build until the IA is approved). |

## Implementation progress

**Status (2026-10-12):** the redesign is **built and functional** on branch
`feat/first-invoice-country-tenant-resolution` (not pushed). It is **not yet
pretty / fully consistent** — a dedicated visual-polish pass is **deferred** (see
*Remaining* below). `/configuration` (the Settings → Configuration child) now
renders the left-rail shell.

### Done

| Step | Item | Status |
|---|---|---|
| 1 | `AgencyConfigurationView` → left-rail shell (7 sections + Overview), `?section=` deep-link, `agency:configure`-gated | ✅ |
| 2 | **Finance & Payments** inline stacked editors (reuses `AccountingSettings` via `embedded` prop) | ✅ |
| 3 | **Documents** numbering inline — the 3 near-identical editors **combined** into one doc-type-switch panel | ✅ |
| 4 | Management sections → compact **nav rows** (`SettingsNavRow`): People, Leasing, Agency profile, Notifications, Templates | ✅ |
| 5 | Consistency pass — uniform section headers, single-column everywhere, dropped the Security 2-col grid | ✅ |
| 6 | Retire `CustomizationsView` hub + **redirect old routes** (`/settings/accounting`, numbering, `/settings/customizations[/*]`) into the shell | ✅ |
| — | Payment Gateways inlined into Finance (last tile removed) | ✅ |
| — | Finance-chrome normalization — `SettingsPanel` primitive; attribution + renter-policy carded; `GenerationScheduleEditor` header aligned | ✅ |
| — | Bug fixes found in testing: rail colour → `primary`; `generationSchedule` i18n double-wrap; indigo→primary button; payment-methods `requires_fields` nil-slice crash | ✅ |

Companion backend (same branch): first-invoice **country→tenant (L1→L2)** resolution
+ the platform-admin **Country Payment Defaults** editor + the agency inherited/override
card. `make test-unit` green.

### Remaining

| Item | Priority | Notes |
|---|---|---|
| **Visual polish / consistency pass** — *"functional but not pretty"* | **Deferred (later)** | Tighten spacing/typography/empty-states; make the inline editors feel like one designed surface, not reused views. Best done once schema-driven forms land (below). |
| **Schema-driven forms** | Deferred | Render the inline editors from a typed knob registry (see `13-config-schema-versioning.md` Phase 1) instead of bespoke per-knob forms — the real fix for long-term consistency. |
| Inline the **country-schemas** viewer (`CustomizationsSchemas`) into Documents | Low | Currently orphaned (route redirects to Documents); not yet embedded. |
| Delete the now-orphaned components (`CustomizationsView/Financial/Schemas`, the retired `*Card` tiles) | Low | Left in place for now (user: don't delete yet). |
| Run the **integration lane**; **split** the branch (G5 vs Settings redesign vs docs) before PR | — | Pre-push hygiene. |

## Why (the sprawl today)

Settings are fragmented across competing patterns and overloaded pages:

- **`/settings`** (`SettingsView.vue`, ~600 lines) — *personal* settings via a left-rail
  (profile / notifications / security / privacy) **plus** a fallback panel for "other" groups.
- **`/settings/accounting`** (`AccountingSettings.vue`) — a catch-all: attribution mode, lease
  defaults (payment profile), fee catalog, payment-method catalog, renter-payment policy, AND the
  generation-schedule editor — many unrelated agency knobs in one view.
- **`/settings/customizations`** (+ `/financial`, `/schemas`) — a **second** hub (cards) that
  competes with the SettingsView left-rail for the same job.
- **Three** separate numbering pages — `/settings/lease-numbering`, `/settings/invoice-numbering`,
  `/settings/renter-statement-numbering`.
- **`/settings/payment-gateways`**, **`/settings/data-management`**, **`/settings/workflows`**,
  **`/owner/settings`**.

**Problems:** two competing navigation patterns (left-rail vs. cards hub); personal and
agency-config intermixed; `AccountingSettings` is a dumping ground; numbering split three ways;
the six logical groups (already the backend taxonomy — `customizations.KnobGroups`) aren't
reflected in the UI; knobs are hard to find; no consistent role-gating story.

## Goals / principles

1. **One Settings home.** A single shell + left-rail; retire the competing `CustomizationsView`
   hub.
2. **Organize by the six logical groups** (the B1 taxonomy) + a **Personal** section — the locked
   decision. Each group is a page; cards within.
3. **Role-gated.** The rail shows only groups/cards the user's permissions allow (reuse
   `useRolePermissions` / `PermissionGuard`).
4. **Reuse, don't rewrite.** Existing editors (`LeaseDefaultsEditor`, `FeeCatalogEditor`,
   `PaymentMethodCatalogEditor`, `GenerationScheduleEditor`, `AccountingSettings` sections,
   numbering, gateways) move as cards — minimal logic change.
5. **No broken deep-links.** Every current route redirects to its new home.
6. **Incremental + behaviour-neutral.** Ship the shell + redirects first, then move cards group by
   group; no backend/API change (this is IA + presentation only).

## Proposed information architecture

**Shell = left rail (option A), decided.** A single `SettingsShell` (route `/settings`) with a
left-rail of role-gated sections + Personal. Each section is a page composed of existing editor cards.
Two candidate *section sets* are on the table — see **Taxonomy** below. The primary table here is the
B1-aligned set with the one adopted refinement (**Documents** replaces the earlier "General").

| Section | Cards (existing component → new home) |
|---|---|
| **Finance & Payments** | Accounting mode (`AccountingSettings` attribution card) · **First-invoice / lease defaults** (`LeaseDefaultsEditor` — *simplified*, see below) · Fee catalog (`FeeCatalogEditor`) · Payment-method catalog (`PaymentMethodCatalogEditor`) · Renter-payment policy · **Generation schedules** (`GenerationScheduleEditor` — renter + owner statements) · Payment gateways (`PaymentGatewaySettings`) · Commission rules (stub → real, axis D) |
| **Legal & Regulatory** | Regulatory profile / country pack · Tax (`tax_rate`) |
| **Documents** | **Numbering** — lease / invoice / renter-statement, consolidated (was 3 pages) · Document templates · Document branding (numbering + templates belong together; both are about documents, not financials) |
| **Operations** | Workflows (`workflow-settings`) — *(Data Management is NOT a Configuration section; it stays Configuration's sibling under Settings, as-is — see Taxonomy)* |
| **Identity & Access** | Users · Roles · Self-registration · Default role · Max users |
| **Branding & Communication** | Branding · Languages (primary/supported) · Notification templates/center · Communication channels |
| **Approvals** | Approval policies (designed; placeholder until shipped) |
| **Personal** | Profile · Notifications (personal) · Security · Privacy (today's `SettingsView` tabs) |

> **Documents** is a UI-only section (not a B1 knob-group), adopted from the agency's alternative
> grouping — it consolidates numbering + templates + document branding, which previously scattered
> across General/Legal/Branding. Otherwise group assignment follows the B1
> `customizations.KnobGroups` registry.

### Decisions (2026-10-11, r2)
- **Nav shell** → **A, left rail** (scales to the section count, matches today's `SettingsView`,
  persistent context, deep-linkable). Decided.
- **Generation schedules** → **Finance & Payments**. They drive renter **and** owner-statement
  generation (both financial documents), so Financial is the right home. Decided.
- **Numbering** → **Documents** (see above). Decided.
- **Role** → config sections ADMIN-only; Personal for all. Decided.
- **Open:** final *section taxonomy* — the B1-aligned set (this table) vs the product-oriented set
  (Taxonomy, below). This is the last IA decision before build.

### Taxonomy — B1-aligned vs product-oriented (the remaining decision)
The agency proposed a **product-oriented** section set. It reads more naturally for an admin but
diverges from the B1 knob-group registry (labels are user-facing; B1 keys stay internal). Cross-walk:

| Product-oriented section (agency) | Maps to B1 group(s) | Verdict |
|---|---|---|
| **Organization** — agency info · branding · regional/locale | Branding & Communication (identity part) | useful — a clear "about the agency" home |
| **People & Access** — team · roles & permissions | Identity & Access | adopt the friendlier label |
| **Leasing & Workflows** — workflow settings · regulatory profile | Legal & Regulatory + Operations (workflows) | reasonable; pairs workflow + regulatory |
| **Documents** — numbering · document templates | *(UI-only)* | **already adopted** above |
| **Finance & Payments** — accounting · gateways · fees · schedules | Financial | adopt the friendlier label |
| **Communications** — channels · notification center | Branding & Communication (comms part) | optional split from Branding |
| **Security & Integrations** — security & compliance · integrations | *(new area)* + Approvals | useful — a home for integrations we currently lack |

**Confirmed (2026-10-11):** the product-oriented **labels** are the final section set — Organization,
People & Access, Finance & Payments, Leasing & Workflows, Documents, Communications, Security &
Integrations — each mapped to its B1 group underneath. **7 config sections + Personal.**

> **Scope: this redesign is the "Configuration" child, not the whole Settings menu.** The sidebar
> **Settings** parent has two children today — **Data Management** and **Configuration**. The 7-section
> shell replaces **Configuration** (the sprawling config surface). **Data Management stays as-is** —
> same label, same self-contained import hub — as Configuration's sibling under Settings. It is not a
> Configuration section and this redesign does not touch it.

### Role visibility
**Every config section is ADMIN-only** — only the agency/platform **ADMIN** profile sees them. The
**Personal** section is visible to every authenticated user. The rail filters sections by the
viewer's profile accordingly (`useRolePermissions`), so non-admins see only Personal.

### Simplified first-invoice / lease-defaults (agency feedback) — layered defaults
The lease/first-invoice config (basis, frequency, due day, lead time, deposit months, prepaid
months, fee codes) is too complex to present raw, **and** the defaults must be *country-correct*, not
one flat platform value. The resolution model:

- **L1 — country pack (platform admin).** The platform admin sets the sensible defaults **per country**
  (e.g. Côte d'Ivoire: advance · monthly · due day · deposit months). This is the baseline every tenant
  in that country inherits.
- **L2 — tenant override (agency admin).** The tenant admin sees the inherited country defaults and may
  **override any field** for their agency. Un-overridden fields keep tracking the country pack.
- **L0** remains the safety floor (code default) for tenants with no country set, so nothing breaks.

The redesigned card leads with a **simple view**: the effective values shown as a readable summary,
each marked *inherited (country)* or *overridden (agency)*, with an **"Advanced" expander** for the
full per-field control. An agency can onboard touching nothing (country defaults apply) and tune later.
Resolution via the existing `customizations.Resolve[T]` (L0 → L1 → L2). **This introduces the first real
L1 country-pack slice for the lease-defaults knobs** (scoped — not the whole fee-catalog E move).

### Axis E dependency
**None.** B2 is presentation/IA only; it relocates *where* knobs are edited, not how they resolve.
Axis E (moving Ivorian L0 defaults → L1 country packs) is an independent backend change gated on a
`country` backfill. B2 proceeds without E.

## Route → new home (deep-link preservation)

Keep all current paths as **redirects** into the shell with a section (and optional card anchor):

| Current route | New target |
|---|---|
| `/settings` | shell → Personal (default) |
| `/settings/accounting` | shell → Financial |
| `/settings/customizations` (+ `/financial`, `/schemas`) | shell → Financial / Legal (hub retired) |
| `/settings/lease-numbering` | shell → Legal → numbering |
| `/settings/invoice-numbering`, `/settings/renter-statement-numbering` | shell → Financial → numbering |
| `/settings/payment-gateways` | shell → Financial → gateways |
| `/settings/data-management` | shell → Operations |
| `/settings/workflows` | shell → Operations |
| `/owner/settings` | unchanged (owner portal; out of scope) |

## Component architecture

- `SettingsShell.vue` — the rail + routed section outlet; rail items are declarative
  `{ id, group, labelKey, icon, requires }` filtered by `useRolePermissions`.
- One thin `*SettingsGroup.vue` per section that composes the existing editor cards (no editor
  rewrites). `GenerationScheduleEditor`, `LeaseDefaultsEditor`, etc. move verbatim.
- Nested routes `/settings/:group` (+ `#card` anchors) so each group is linkable; the old flat
  routes become redirects.
- i18n: a `settings` namespace with the 7 group labels + card titles, **en + fr** (reuse existing
  per-card keys; add the group-level nav keys).

## Migration plan (incremental, behaviour-neutral)

1. **Shell + rail + redirects** — add `SettingsShell` with the 7 sections (Personal reuses the
   current `SettingsView` body as a card-set); redirect all old routes. No editor moves yet.
2. **Move cards group by group** — relocate each existing editor into its group page (Financial
   first — it's the densest and already partly there via `AccountingSettings`). Split
   `AccountingSettings` into discrete cards.
3. **Consolidate numbering** — one "Numbering" card-set (lease / invoice / renter-statement) instead
   of three pages.
4. **Retire `CustomizationsView`** — fold its links into the shell; delete the hub.
5. **Role-gating + polish** — per-group permission guards; empty-state for Approvals.

Each step is independently shippable and leaves deep-links working.

## Out of scope / non-goals

- No backend/API change (this is presentation + routing only; the B1 registry already exists).
- No new config *capabilities* (axis D adds the missing controls separately; this is IA).
- Owner/renter portal settings (`/owner/settings`) — separate surfaces.
- Approvals content (designed-not-shipped) — placeholder only.

## Visual mockups
An interactive mockup set accompanies this revision (shell nav A/B/C comparison + the simplified
first-invoice card): **artifact `6183037d-6db2-4073-8b3f-f888354b0821`** (toggle the three nav shells;
expand the first-invoice Advanced panel). It renders the IA in this doc so the nav style can be chosen
visually before any build.

## Open questions — answers (2026-10-11)

1. **Numbering placement** — ✅ **Decided:** a new **Documents** section (numbering + templates + doc
   branding), adopted from the agency's alternative grouping.
2. **Generation schedules** — ✅ **Decided: Finance & Payments** — they drive renter + owner-statement
   generation (both financial docs).
3. **Rail vs. top-tabs vs. cards-grid** — ✅ **Decided: left rail (A)** (all three were rendered for
   comparison; rail scales, matches today's `SettingsView`, persistent context, deep-linkable).
4. **Role matrix** — ✅ **Decided:** config sections **ADMIN-only**; Personal for all.
5. **Section taxonomy** — ✅ **Decided: product-oriented** (7 sections + Personal), mapped to B1 groups.
   Scope = the **Configuration** child under Settings; **Data Management** stays its sibling, as-is. IA is final.

## References
- `08-config-reorganization-plan.md` (axis B2) · `09-config-inventory-by-level.md` (per-knob groups) ·
  `customizations/groups.go` (`KnobGroups` registry) · `01-framework-proposal.md` (logical groups).
