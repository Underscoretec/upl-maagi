# Expense Module – Integration Plan (POC → `maagi-ui-final`)

> **Status:** Draft, pre-PR
> **Author:** Frontend sync with backend owner
> **Last updated:** Apr 2026
> **Source of truth (backend):** [`docs/architecture/expense-module-architecture.md`](../../../docs/architecture/expense-module-architecture.md)
> **Reference frontend (POC, "app1"):** `frontend/maagi-ui/` (backend author's working copy)
> **Target frontend (production UI):** `frontend/maagi-ui-final/` (this repo)

This document captures **everything we need to port from the backend author's POC into
`maagi-ui-final` on a fresh PR** to bring the expense module in line with the new
backend contract (expenses posted to the ledger, read-only ledger with
`LedgerAdjustment` as the escape hatch, owner statements driven from the ledger,
OCR behind a sidecar). The goal is a **single, reviewable PR** — no behaviour changes
in other modules.

---

## 0. TL;DR

The backend now treats **expenses as first-class ledger citizens**: every approved
expense posts a balanced transaction, the ledger becomes read-only, and the owner
statement is re-derived from the ledger (`expense_accrual / expense_payment /
expense_void` source types). The POC has a full, well-factored `features/expenses/`
module wired to the real endpoints, plus entry points from **Owners**, **Properties**,
**Financial**, and the **Owner statement review**.

Our `maagi-ui-final` has an **old, property-scoped expense UI** (`/properties/:id/expenses/record`)
that talks to legacy `properties/expenses` endpoints — these no longer exist on the
backend. **It must be replaced, not extended.**

---

## 1. What the backend actually ships (summary of `expense-module-architecture.md`)

### 1.1 Six new aggregates under `financial`

| # | Aggregate | Purpose |
|---|---|---|
| 1 | `Expense` | Any cost the agency incurs or processes |
| 2 | `Vendor` | External party with a financial relationship (shares UUID with `maintenance.contractors` when `vendor_kind=contractor`) |
| 3 | `VendorAccount` | Per-vendor AP balance |
| 4 | `OwnerAdvance` | Cash paid to an owner ahead of rent, recovered via FIFO recoupment |
| 5 | `LedgerAdjustment` | The **only** UI-driven path to write corrective ledger entries (requires 4-eyes above threshold) |
| 6 | `RecurringExpenseSchedule` | Auto-generates expenses on a cadence (scheduler cron) |

### 1.2 Expense lifecycle & ledger effect

```
draft → pending_approval → approved → paid → voided
                         ↘ rejected
```

| Status | Ledger effect |
|---|---|
| `approved` | Accrual posted (`expense_accrual`): debit bearer, credit vendor |
| `paid` | Payment posted (`expense_payment`): debit vendor, credit agency cash |
| `voided` | Mirror of accrual (+payment if any), `expense_void` |

Bearer routing decides which account is debited: `owner` → `owner_accounts`, `renter` → `renter_accounts`, `agency` → `agency_accounts`, `passthrough` → agency first, recouped later.

### 1.3 Read-only ledger

| Surface | Before | After |
|---|---|---|
| `PostLedgerEntryModal.vue` (free-form credit/debit) | present | **removed** |
| Record-revenue / record-expense buttons on Agency tab | present | **removed**, replaced by read-only hint |
| Credit / debit / payout / charge buttons on owner & renter account detail | present | **removed**, read-only hint |
| Corrections | no model | `LedgerAdjustment` with approval + 4-eyes |

### 1.4 API surface we need to talk to (base `/api/v1`)

- `POST/GET/PATCH/DELETE /expenses` and `/expenses/:id` (+ lifecycle: `submit`, `approve`, `reject`, `mark-paid`, `void`)
- `/expenses/:id/receipts` (attach/remove)
- `GET /expenses/statistics`
- `/expenses/schedules` (CRUD + `pause`, `resume`, `cancel`, `run-now`)
- `/vendors` (CRUD, rejects `contractor` kind – contractors come from maintenance)
- `/vendors/:id/account`, `/vendors/:id/expenses`, `/vendors/payables/aging`
- `/ledger-adjustments` (CRUD + `submit`, `approve`, `second-approve`, `reject`, `post`, `reverse`, `documents`)
- `/owners/:id/advances`, `/owners/advances`, `/owners/advances/aging`, `/owners/advances/exposure-summary`
- `/owners/me/financial/advances` (owner self-service)
- `/dashboards/financial/expenses-summary`, `/dashboards/agency/expenses-kpi`, `/dashboards/property-manager/expenses-kpi`

### 1.5 OCR

Shared sidecar (`docker/ocr/`), per-tenant feature flag. On ARM dev it is **mocked** (no PaddleOCR binary). Front-end component is a shared `OCRUploader.vue` that emits `amount`, `date`, `vendor_name`.

### 1.6 Money / XOF trap

Backend `Money` is ISO 4217 aware: XOF has **exponent 0**. Never multiply by 100 on the front. Responses include both `amount` (minor units) and `amount_major` (human units); requests take `amount` in **major units** and the backend converts. Migration `20260412000001` had to fix inflated XOF amounts — do not reintroduce that bug.

---

## 2. What the POC (`frontend/maagi-ui/`, "app1") has built on top of this

### 2.1 New feature module

```
frontend/maagi-ui/src/features/expenses/
├── views/
│   ├── ExpenseListView.vue        # 504 lines, filter bar + pagination + bulk actions
│   ├── ExpenseDetailView.vue      # 307 lines, timeline + approval actions + receipts
│   ├── RecordExpenseView.vue      # 711 lines, OCR upload + vendor autocomplete + bearer picker
│   ├── VendorListView.vue
│   └── VendorDetailView.vue
├── components/
│   ├── ExpenseCard.vue
│   ├── ExpenseStatusBadge.vue
│   ├── ExpenseBearerPicker.vue
│   ├── ExpenseCategoryPicker.vue
│   ├── ExpenseFilterBar.vue
│   ├── ExpenseApprovalActions.vue
│   └── ExpenseTimeline.vue
├── composables/
│   ├── useExpenseFilters.ts
│   ├── useExpensePermissions.ts
│   └── useExpenseTotals.ts
├── services/
│   └── expenseApi.ts              # 139 lines, hits real /expenses endpoints, no mock fallbacks
├── stores/
│   └── expensesStore.ts           # 260 lines, Pinia + filters + pagination
└── types/
    └── expense.ts                 # 261 lines, mirrors backend DTOs (incl. Phase 11 stats)
```

### 2.2 New router entries (POC `src/router/index.ts`)

```
/expenses                 → expenses-list          (expenses:read)
/expenses/new             → expenses-new           (expenses:write)
/expenses/:id             → expenses-detail        (expenses:read)
/vendors                  → vendors-list           (expenses:read)
/vendors/:id              → vendors-detail         (expenses:read)
```

Plus `/owners/:id/advances` and an `AdvanceExposureCard` on the financial dashboard.

### 2.3 New menu items

The POC adds these menu entries (visible to agency/admin/financial/property profiles):

- **Financial → Expenses** (list + record)
- **Financial → Vendors**
- **Financial → Ledger adjustments** (new; replaces the ex-"Post entry" modal)
- **Owners → (advances tab, exposure dashboard)**
- Owner / property detail pages gain an **Expenses tab** that embeds `ExpenseListView` with a pre-filter:

  ```vue
  <!-- OwnerDetailView.vue -->
  <ExpenseListView :pre-filter="{ bearer_id: ownerId, bearer_type: 'owner' }" />

  <!-- PropertyDetailView.vue -->
  <ExpenseListView :pre-filter="{ property_id: property.id }" />
  ```

### 2.4 Owner statement integration

The POC's owner statement (annual statement in particular) now renders a new section driven by the ledger:

- `src/features/owners/components/reports/AnnualStatementExpenses.vue`
- Categories × months grid, sourced from ledger entries where `source_type IN ('expense_accrual','expense_payment','expense_void')` for the owner's account.
- Statement review adds per-line **defer / annotate / split / dispute / add-adjustment** (the last one opens a `LedgerAdjustment` draft).

### 2.5 Removed in the POC

- `features/financial/components/PostLedgerEntryModal.vue` is gone from all call sites (the file still exists but is no longer imported; we should delete it in the PR).
- Direct "Enregistrer un revenu / une dépense" buttons on the agency account tab.
- Credit / debit / payout / charge buttons on owner and renter account detail pages.

### 2.6 OCR

- Shared component: `src/shared/components/ocr/OCRUploader.vue`
- Consumed only from `RecordExpenseView.vue` today (designed to be reusable).
- Mocked on ARM — UI still shows progress + extracted fields, just returns canned data when the sidecar isn't reachable.

---

## 3. What `maagi-ui-final` has today

### 3.1 Legacy expense UI

| File | Size | Talks to |
|---|---|---|
| `src/types/expense.ts` | 133 lines, `PropertyExpense` shape (NOT aligned with backend DTO) |
| `src/services/expenseApi.ts` | 229 lines | `/properties/expenses`, `/properties/:id/expenses`, `/properties/:id/expenses/summary`, `/properties/:id/expenses/monthly-statement` — **endpoints that no longer exist** |
| `src/services/expenseTrackingService.ts` | 295 lines | Same legacy endpoints, swallows 404s with `console.warn` |
| `src/views/RecordExpensePage.vue` | 475 lines | Single form, property-scoped |
| `src/components/properties/ExpenseList.vue` | 206 lines | Read-only list on property detail |
| `src/components/properties/RecordExpenseModal.vue` | 340 lines | Modal version of the form |

### 3.2 Legacy router entry

```
properties/:propertyId/expenses/record  →  record-expense  →  RecordExpensePage.vue
```

No standalone `/expenses` list, no vendors, no schedules, no advances, no adjustments, no OCR.

### 3.3 Owner statement

- `src/views/OwnerStatementDetailPage.vue`, `src/views/GenerateStatementPage.vue` exist but are driven by `listingApi` / the old statement endpoint. They do **not** render an expense-by-category-by-month grid, and they're not sourced from the ledger.

### 3.4 Ledger UI

- `src/views/FinanceAccountLedgerPage.vue` exists.
- We'll need to audit it for the removed write buttons and replace them with a read-only hint.

---

## 4. Gap analysis (side-by-side)

| Area | Backend contract | POC (`maagi-ui`) | `maagi-ui-final` today | Gap |
|---|---|---|---|---|
| Expense types | DTO with `bearer_type`, `source_type`, `Money { amount, amount_major, currency }`, 6-state status | Exact mirror in `features/expenses/types/expense.ts` | `PropertyExpense` with a flat `number` amount, no bearer, no lifecycle | **Full rewrite of types** |
| Expense list | `/expenses` paginated + filters | `ExpenseListView.vue` + `expensesStore` | ❌ no standalone list | **Port from POC** |
| Record expense | `POST /expenses` (major units) | `RecordExpenseView.vue` with OCR + vendor autocomplete + bearer picker | `RecordExpensePage.vue` + `RecordExpenseModal.vue` (property-scoped, legacy endpoint) | **Replace** |
| Expense detail | `GET /expenses/:id` + lifecycle buttons | `ExpenseDetailView.vue` + `ExpenseTimeline` + `ExpenseApprovalActions` | ❌ | **Port from POC** |
| Approval workflow | submit/approve/reject/mark-paid/void | Implemented | ❌ | **Port from POC** |
| Vendors | `/vendors` CRUD + AP balance + aging | `VendorListView`, `VendorDetailView`, `VendorAutocomplete` | ❌ | **Port from POC** |
| Recurring schedules | `/expenses/schedules` | Store + list view in POC | ❌ | **Port from POC** (can be deferred to phase 2) |
| Owner advances | `/owners/:id/advances` + exposure | `OwnerAdvancesView` + `AdvanceExposureCard` | ❌ | **Port from POC** |
| Ledger adjustments | `/ledger-adjustments` + 4-eyes | View + submit/approve flow in POC | ❌ | **Port from POC** |
| Read-only ledger | Remove free-form writes | All call sites removed | `FinanceAccountLedgerPage.vue` may still expose them | **Audit + remove** |
| Owner statement | Ledger-sourced, category × month grid, review workflow | `AnnualStatementExpenses.vue` + Phase 9 review UI | Statement pages exist but not ledger-sourced | **Rewire** |
| OCR | Sidecar + shared `OCRUploader` (mock on ARM) | `shared/components/ocr/OCRUploader.vue` | ❌ | **Port + feature-flag** |
| Menus | Financial → Expenses / Vendors / Adjustments; Owner & Property tabs | Wired in MainLayout + tabs | Not present | **Add to `AppLayout.vue`** |
| Dashboard widgets | `/dashboards/financial/expenses-summary`, etc. | `ExpensesSummaryCard`, `AdvanceExposureCard` | ❌ | **Port from POC** |
| Money handling | ISO 4217 exponent (XOF = 0) | Respected via `amount_major` | Uses flat `number` (risks x100 bug) | **Use `MoneyResponseDTO` helpers** |

---

## 5. Stack differences that matter for the port

The POC and `maagi-ui-final` are **both Vue 3 + Pinia + TS + Vite + Playwright**, but styling and i18n differ. Anything we lift from the POC has to be re-skinned:

| Concern | POC (`maagi-ui`) | `maagi-ui-final` | Action on port |
|---|---|---|---|
| Tailwind | v3 | v4 (`@tailwindcss/vite`) | Tokens and arbitrary values still work; `tailwind.config.js` rules may need CSS-var equivalents |
| Component library | `@headlessui/vue`, `@quasar/*` bits | `reka-ui` + shadcn-style in `src/components/ui/*` | Rebuild dialogs/menus with `reka-ui`; drop Quasar deps |
| Buttons | POC uses its own button primitives | `src/components/ui/Button.vue` wrapper exists | **Do not use `<Button>` on the expenses pages.** Use raw styled `<button>` elements (Tailwind classes) — see §5.1 below for the canonical variants |
| Icons | `@heroicons/vue` | `@heroicons/vue` **and** `lucide-vue-next` + `@iconify/vue` | Prefer lucide where already used; fine to keep heroicons in new views |
| i18n | `vue-i18n` (`$t`, `useI18n`) | `i18next-vue` (`useTranslation`, `t()`), keys split per page | Translate POC's `expenses.json` + `vendors.json` into our i18next flat namespaces (`src/i18n/locales/{en,fr}/expenses.json`) |
| Toasts | custom `ToastContainer` via `useToast` | `vue-sonner` via `src/components/ui/sonner` | Swap `useToast().success(...)` → `toast.success(...)` |
| Confirm | ad hoc | global `useConfirm()` + `ConfirmationDialog.vue` (already in `App.vue`) | Reuse our global confirm for destructive actions (void/reject/delete) |
| Router | `createRouter` + `guards/roleGuards.ts`, `tenantGuard.ts` | single `router/index.ts` with `beforeEach` using `useAuthStore.safeCan` | Use our permission model (`safeCan('financial:read')`), not POC's `requiredPermission: 'expenses:read'` |
| Auth store | dual `User / EnhancedUser` + token refresh timers | lean `auth.ts` with `can/safeCan/record403Permission` | Keep ours; just map backend permission slugs |
| HTTP client | `createApiClient` with retry + logging (602 LOC) | `createApiClient` axios instance + `on403Return` helper (145 LOC) | Keep ours; port POC service classes onto our client |

### 5.1 Button convention (expenses module)

All the new expense / vendor / adjustment / advance pages **must use raw styled `<button>` elements**, not the `<Button>` wrapper at `src/components/ui/Button.vue`. This keeps the markup transparent, avoids prop drilling for simple actions, and makes it trivial to grep / adjust states (`:disabled`, `aria-*`, loading spinners) inline.

Canonical variants — copy verbatim:

```html
<!-- Primary (submit, approve, save) -->
<button
  type="button"
  class="inline-flex items-center justify-center gap-2 rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-slate-800 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-900 disabled:cursor-not-allowed disabled:opacity-60"
  :disabled="loading"
  @click="onApprove"
>
  <Icon v-if="loading" name="loader-2" class="h-4 w-4 animate-spin" />
  {{ t('expenses.actions.approve') }}
</button>

<!-- Secondary (cancel, close, neutral) -->
<button
  type="button"
  class="inline-flex items-center justify-center gap-2 rounded-md border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 shadow-sm transition hover:bg-slate-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-300 disabled:cursor-not-allowed disabled:opacity-60"
  @click="onCancel"
>
  {{ t('common.buttons.cancel') }}
</button>

<!-- Destructive (void, reject, delete) -->
<button
  type="button"
  class="inline-flex items-center justify-center gap-2 rounded-md bg-red-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-600 disabled:cursor-not-allowed disabled:opacity-60"
  @click="onVoid"
>
  {{ t('expenses.actions.void') }}
</button>

<!-- Ghost / tertiary (filter toggle, inline row action) -->
<button
  type="button"
  class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-300"
  @click="toggleFilter"
>
  <Icon name="filter" class="h-4 w-4" />
  {{ t('expenses.filters.toggle') }}
</button>

<!-- Icon-only (row actions, toolbar) -->
<button
  type="button"
  class="inline-flex h-8 w-8 items-center justify-center rounded-md text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-300 disabled:cursor-not-allowed disabled:opacity-40"
  :aria-label="t('expenses.actions.viewDetails')"
  @click="openDetail"
>
  <Icon name="eye" class="h-4 w-4" />
</button>
```

Rules:

- Always set `type="button"` unless the button actually submits a form (`type="submit"`).
- Every icon-only button needs an `aria-label`; i18n it.
- Loading state = `:disabled="loading"` + a `Lucide` spinner inside. No separate "LoadingButton" wrapper.
- Keep focus rings visible (`focus-visible:outline-2`). Do not strip them for aesthetics.
- If a variant repeats more than ~6 times in one file, extract the class string to a local `const buttonPrimary = '...'` — **still no wrapper component**.

Do **not** import `Button` from `@/components/ui/button` in any new expense / vendor / ledger-adjustment / advance page. This is intentional for this module; other modules keep using `<Button>`.

---

## 6. Target file layout in `maagi-ui-final`

We don't need a `features/` folder for this — the project uses `views/`, `components/<feature>/`, `services/`, `stores/`, `types/`. Follow that convention:

```
src/
├── views/
│   ├── ExpensesListPage.vue                    # NEW (from POC ExpenseListView)
│   ├── ExpenseDetailPage.vue                   # NEW
│   ├── RecordExpensePage.vue                   # REWRITTEN (new endpoint, new shape)
│   ├── VendorsListPage.vue                     # NEW
│   ├── VendorDetailPage.vue                    # NEW
│   ├── LedgerAdjustmentsPage.vue               # NEW
│   ├── LedgerAdjustmentDetailPage.vue          # NEW
│   ├── OwnerAdvancesPage.vue                   # NEW
│   └── OwnerAdvanceDetailPage.vue              # NEW
│
├── components/
│   ├── expenses/                               # NEW folder
│   │   ├── ExpenseCard.vue
│   │   ├── ExpenseStatusBadge.vue
│   │   ├── ExpenseBearerPicker.vue
│   │   ├── ExpenseCategoryPicker.vue
│   │   ├── ExpenseFilterBar.vue
│   │   ├── ExpenseApprovalActions.vue
│   │   ├── ExpenseTimeline.vue
│   │   ├── ReceiptDropzone.vue
│   │   └── VendorAutocomplete.vue
│   ├── ledger/
│   │   ├── LedgerAdjustmentForm.vue
│   │   └── LedgerReadOnlyHint.vue
│   ├── ocr/
│   │   └── OCRUploader.vue                     # port, feature-flagged
│   └── properties/
│       ├── ExpenseList.vue                     # DELETE
│       └── RecordExpenseModal.vue              # DELETE
│
├── composables/
│   ├── useExpenseFilters.ts                    # NEW (port)
│   ├── useExpensePermissions.ts                # NEW (port, rewrite with our auth store)
│   └── useExpenseTotals.ts                     # NEW (port)
│
├── services/
│   ├── expenseApi.ts                           # REPLACE (point at /expenses, not /properties/expenses)
│   ├── vendorApi.ts                            # NEW
│   ├── ledgerAdjustmentApi.ts                  # NEW
│   ├── ownerAdvanceApi.ts                      # NEW
│   ├── expenseTrackingService.ts               # DELETE
│   └── ocrApi.ts                               # NEW (feature-flagged)
│
├── stores/
│   └── expensesStore.ts                        # NEW (port)
│
├── types/
│   ├── expense.ts                              # REPLACE (mirror backend DTOs)
│   ├── vendor.ts                               # NEW
│   ├── ledgerAdjustment.ts                     # NEW
│   └── ownerAdvance.ts                         # NEW
│
├── i18n/locales/{en,fr}/
│   ├── expenses.json                           # NEW (translate POC keys)
│   ├── vendors.json                            # NEW
│   └── ledger.json                             # NEW (read-only hints + adjustment flow)
│
├── router/index.ts                             # add 9 new routes, see §7
└── layouts/AppLayout.vue                       # add 3 new sidebar entries, see §7
```

---

## 7. Router + navigation changes

Add to `src/router/index.ts` (inside the authenticated `AppLayout` children):

```ts
// Expenses
{ path: 'expenses',                      name: 'expenses-list',           component: () => import('@/views/ExpensesListPage.vue'),         meta: { permission: 'financial:read' } },
{ path: 'expenses/new',                  name: 'expenses-new',            component: () => import('@/views/RecordExpensePage.vue'),        meta: { permission: 'financial:create' } },
{ path: 'expenses/:id',                  name: 'expenses-detail',         component: () => import('@/views/ExpenseDetailPage.vue'),        meta: { permission: 'financial:read' } },

// Vendors
{ path: 'vendors',                       name: 'vendors-list',            component: () => import('@/views/VendorsListPage.vue'),          meta: { permission: 'financial:read' } },
{ path: 'vendors/:id',                   name: 'vendors-detail',          component: () => import('@/views/VendorDetailPage.vue'),         meta: { permission: 'financial:read' } },

// Ledger adjustments
{ path: 'ledger-adjustments',            name: 'ledger-adjustments',      component: () => import('@/views/LedgerAdjustmentsPage.vue'),    meta: { permission: 'financial:read' } },
{ path: 'ledger-adjustments/:id',        name: 'ledger-adjustment-detail',component: () => import('@/views/LedgerAdjustmentDetailPage.vue'),meta: { permission: 'financial:read' } },

// Owner advances
{ path: 'owners/:ownerId/advances',           name: 'owner-advances',        component: () => import('@/views/OwnerAdvancesPage.vue'),       meta: { permission: 'financial:read' } },
{ path: 'owners/:ownerId/advances/:advanceId',name: 'owner-advance-detail',  component: () => import('@/views/OwnerAdvanceDetailPage.vue'),  meta: { permission: 'financial:read' } },
```

**Deprecate (but keep a redirect for at most one release):**
```ts
{ path: 'properties/:propertyId/expenses/record', redirect: to => ({ name: 'expenses-new', query: { property_id: to.params.propertyId } }) }
```

### Sidebar (`src/layouts/AppLayout.vue`)

Add under the **Financial** group:

- `Expenses` → `/expenses` (visible if `can('financial:read')`)
- `Vendors` → `/vendors` (same gate)
- `Ledger adjustments` → `/ledger-adjustments` (visible if `can('financial:read')`; create action gated by `can('financial:create')`)

Add **tabs** on existing pages:

- `OwnerDetailPage.vue` → add **Expenses** tab embedding `ExpensesListPage` with pre-filter `{ bearer_id: ownerId, bearer_type: 'owner' }`; add **Advances** tab.
- `PropertyDetailPage.vue` → add **Expenses** tab with pre-filter `{ property_id: propertyId }`.

`ExpensesListPage` must accept an optional `preFilter` prop (or read a query param) and hide the bearer / property filter UI when it's locked.

---

## 8. Step-by-step PR plan

Keep this **one PR**. If it grows past ~3k LOC, split at the marked cut-lines.

### Phase A — types, services, store (no UI yet, fully typed, compiles)

1. Replace `src/types/expense.ts` with the POC shape (port `features/expenses/types/expense.ts` verbatim; keep snake_case on the wire).
2. Add `src/types/vendor.ts`, `src/types/ledgerAdjustment.ts`, `src/types/ownerAdvance.ts` mirroring the DTOs in §3–§11 of the architecture doc.
3. Rewrite `src/services/expenseApi.ts` against `/expenses/*` endpoints. Reuse our `apiClient` + `on403Return`. Keep the method surface from POC's `ExpenseApiClient` (13 methods).
4. Add `vendorApi.ts`, `ledgerAdjustmentApi.ts`, `ownerAdvanceApi.ts`.
5. Add `src/stores/expensesStore.ts` (port, but call `useAuthStore().safeCan` for permission gates, not the POC's `useOptimizedRoleSystem`).
6. Delete `src/services/expenseTrackingService.ts` and remove its imports.

> ✅ **Cut-line A:** repo compiles, legacy UI still renders (it'll 404 at runtime — that's fine for the bisect window).

### Phase B — core UI (list + detail + record)

7. Port components into `src/components/expenses/`: `ExpenseCard`, `ExpenseStatusBadge`, `ExpenseBearerPicker`, `ExpenseCategoryPicker`, `ExpenseFilterBar`, `ExpenseApprovalActions`, `ExpenseTimeline`, `ReceiptDropzone`, `VendorAutocomplete`. Rewrite styling to Tailwind v4 tokens and swap headless/Quasar primitives for `reka-ui` (`Dialog`, `DropdownMenu`, `Combobox` where we already use them — check `src/components/ui/`). **All buttons must be raw styled `<button>` elements per §5.1** — do not import `@/components/ui/button` here.
8. Create `ExpensesListPage.vue`, `ExpenseDetailPage.vue`, `RecordExpensePage.vue` (new, replacing the current one). Use `i18next-vue` `useTranslation`, our `useConfirm` for void/reject, `toast` from `vue-sonner`.
9. Wire the 3 routes.
10. Update `OwnerDetailPage.vue` and `PropertyDetailPage.vue` tabs to embed `<ExpensesListPage :pre-filter="..." />`.
11. Delete `src/components/properties/ExpenseList.vue` and `src/components/properties/RecordExpenseModal.vue`; remove `/properties/:propertyId/expenses/record` (or leave the redirect shim).

> ✅ **Cut-line B:** expenses can be listed, created, approved, paid, voided end-to-end against the real backend.

### Phase C — vendors + ledger adjustments + owner advances

12. Port `VendorsListPage.vue`, `VendorDetailPage.vue`, `VendorAutocomplete.vue` (already lifted in B but wire to `/vendors`), add vendor AP balance + payables aging views.
13. Add `LedgerAdjustmentsPage.vue` + `LedgerAdjustmentDetailPage.vue` with the approval pipeline (draft → submit → approve → second-approve → post → reverse). Use the global confirm dialog for the four-eyes warning.
14. Add `OwnerAdvancesPage.vue` + `OwnerAdvanceDetailPage.vue`. Add the **Advances** tab on `OwnerDetailPage`.
15. Port `AdvanceExposureCard` and `ExpensesSummaryCard` into `src/components/dashboard/` and mount them on the agency/financial dashboard.

> ✅ **Cut-line C:** If phases A–B ship first, phase C can land as a follow-up PR.

### Phase D — owner statement rewiring

16. On `OwnerStatementDetailPage.vue`, replace whatever sources the expenses block today with the category × month grid from `AnnualStatementExpenses.vue`.
17. Ensure totals come from the statement endpoint (which itself reads the ledger). Do **not** sum expense records in the UI — the ledger is the single source of truth.
18. Add per-line actions to `StatementReviewView` (defer / annotate / split / dispute / add-adjustment). The "add-adjustment" action opens a `LedgerAdjustment` draft with target account + counterparty pre-filled.

### Phase E — read-only ledger cleanup

19. In `FinanceAccountLedgerPage.vue` and any owner / renter / agency account detail view, remove:
    - Any "Post entry / credit / debit / payout / charge / record revenue / record expense" button or modal.
    - Any direct call to a `POST /accounts/.../ledger/*` write endpoint.
20. Replace with a small `LedgerReadOnlyHint.vue` explaining that corrections go through **Ledger adjustments** (link to `/ledger-adjustments/new`). This matches the POC's UX.
21. Grep the codebase before merging:
    ```
    rg -n "PostLedgerEntryModal|postLedgerEntry|/ledger/charges|/ledger/payments|/ledger/income|/ledger/expense|postRenterLedger|postAgencyIncome|postAgencyExpense"
    ```
    Only the `LedgerAdjustment` flow should call ledger-writing endpoints.

    And, to enforce the raw-button rule from §5.1:
    ```
    rg -n "from '@/components/ui/button'" src/views/Expense*.vue src/views/Vendor*.vue src/views/LedgerAdjustment*.vue src/views/OwnerAdvance*.vue src/components/expenses src/components/ledger
    ```
    This must return **zero matches**.

### Phase F — OCR (feature-flagged, optional to block the PR)

22. Port `src/shared/components/ocr/OCRUploader.vue` → `src/components/ocr/OCRUploader.vue`.
23. Add `src/services/ocrApi.ts` with the upload + polling methods.
24. Gate it behind a new entry in `src/stores/featureFlags.ts` (`ocrEnabled`), defaulted off in `.env.local` until the sidecar is deployed. On ARM dev the mock is fine.
25. Mount it inside `RecordExpensePage.vue` only when `ocrEnabled && VITE_OCR_MOCK !== 'false'`.

---

## 9. Things that will bite us

| Trap | Where | Fix |
|---|---|---|
| XOF inflated by 100 | anywhere we read `amount` instead of `amount_major`, or send `amount * 100` | Always send major units in requests, always read `amount_major` in responses. Add a `formatMoney(MoneyResponseDTO)` util in `src/utils/`. |
| Contractors vs vendors | Creating a vendor with `vendor_kind='contractor'` is rejected (400) | Filter `contractor` out of the `VendorKind` picker; if you need a contractor, go through the maintenance module |
| Status transitions | The state machine is strict — e.g. can't approve a `draft`, must `submit` first | Let `ExpenseApprovalActions.vue` derive allowed next states from `status`; hide unreachable buttons |
| Four-eyes | `second-approve` rejects the **same** user that approved first | Disable "Second approve" for the first approver; show a tooltip |
| 403 after permission change | Backend permissions may differ mid-session | We already have `on403Return` + `record403Permission` — use them in every new service method |
| i18n drift | POC uses nested `$t('expenses.list.title')`; ours is flat per-namespace | Reuse **keys**, not dotted paths from POC. Translate into `src/i18n/locales/{en,fr}/expenses.json`. |
| `PostLedgerEntryModal.vue` sneaking back in | Old imports in agency / owner / renter account detail pages | Delete the file if present, run the grep in §8 step 21 before merging |
| Legacy `/properties/expenses` endpoints | `expenseApi.ts` and `expenseTrackingService.ts` silently return empty on 404 | Those endpoints are dead — delete the services and the callers, don't let the "silent 404" mask regressions |
| Statement totals computed in UI | Tempting when porting `AnnualStatementExpenses.vue` | The statement API already aggregates from the ledger — UI must display, not sum |

---

## 10. Testing plan

### Unit (Vitest)
- `types/expense.ts` round-trip (serialize/deserialize the DTO against fixtures copied from backend tests).
- `utils/formatMoney.ts` for XOF (exponent 0), USD (2), KWD (3) — mirrors §16 of the architecture doc.
- `composables/useExpensePermissions.ts` with mocked `useAuthStore` for each UI profile in §14 of the architecture doc.
- `stores/expensesStore.ts` filter + pagination actions.

### E2E (Playwright, in `e2e/`)
Copy the POC fixtures where useful. Minimum coverage for this PR:

1. Agency admin: create → submit → approve → mark-paid → void lifecycle from `/expenses`.
2. Property manager: create from `PropertyDetailPage` **Expenses** tab; cannot approve.
3. Owner portal: sees own expenses under Owner detail; cannot create.
4. Ledger read-only: visit an owner account detail — no "post entry" button; "Make adjustment" CTA opens `/ledger-adjustments/new` with target account pre-filled.
5. Statement review: owner statement page renders the category × month grid for a seeded owner; totals match a known fixture.
6. Four-eyes: second-approve button is disabled for the same user that did the first approval.

### Smoke checklist before merge
- `npm run type-check` clean
- `npm run lint --cache` clean
- `npm run validate-translations` (we already have this in `package.json`) clean
- `npm run test:unit` clean
- `npm run test:e2e -- expense` green against a local backend running the Phase-11 build
- Feature flags: `ocrEnabled=false` in `.env.local`, module still renders

---

## 11. Open questions for the backend owner

Please confirm before we merge:

1. **Permission slug naming.** The POC router uses `expenses:read / expenses:write`; the architecture doc §11 uses `financial:read / financial:create / financial:update / financial:delete`. Which one does the backend actually emit in `user.permissionSlugs`? We need the exact strings for `safeCan(...)`.
2. **Paginated list envelope.** The POC's `listExpenses` handles three shapes (`items + total + page_size`, `data + meta`, flat). Which is the canonical one? Can we drop the fallbacks?
3. **Owner statement endpoint.** Does `GET /owners/:id/statements/:statementId` already embed the category × month expense grid, or do we need to compose from `/accounts/owners/:id/ledger` on the client?
4. **OCR feature flag.** Where does the per-tenant toggle live (`featureFlags` store, or a `GET /me` field)? We need a single source.
5. **`LedgerAdjustment` four-eyes threshold.** Is it per-tenant configuration? Where do we read the threshold to show/hide the "second approval required" hint at creation time?
6. **Owner advance recoupment UX.** When the agency creates an advance from the owner portal vs. the agency view, are the endpoints identical except for auth (`/owners/me/...` vs `/owners/:id/...`)? Any difference in allowed `RecoupmentMode`?

---

## 12. Out of scope for this PR

These are called out in the architecture doc but are deferred:

- Bulk CSV import of expenses (Phase 7) — we already have a generic bulk-import flow; adding the expenses template can ride a separate PR once we port the module.
- Work-order driven expense creation (Phase 4) — purely backend-side once `WorkOrderCompletedEvent` fires; the expense just shows up in the list with `source_type=work_order`. No UI work needed here.
- Tax module linkage (Phase 6) — same: surfaces automatically as `source_type=tax`. We'll add a small source badge in `ExpenseStatusBadge`, that's it.
- Scheduler UI (Phase 5, `RecurringExpenseSchedule` CRUD). Ship read-only "view schedule" on an expense detail; full CRUD comes later.

---

## 13. Checklist for the PR description

- [ ] Links to this doc and to `docs/architecture/expense-module-architecture.md`
- [ ] Before/after screenshots: expense list, detail, record, owner-detail expenses tab, property-detail expenses tab, owner statement (category × month), read-only ledger hint
- [ ] Migration note: the old `/properties/:id/expenses/record` route redirects; remove after one release
- [ ] Feature flag: `VITE_OCR_ENABLED` (default `false`)
- [ ] i18n: EN + FR complete, `validate-translations` passes
- [ ] Answers from §11 recorded in the PR description
