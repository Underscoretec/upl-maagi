# Maagi Frontend — Demo Notes (Expense Module Integration PR)

> **Audience:** demo / standup
> **Branch:** current
> **Backend requirement:** Phase-11 build or later (expense module live, OCR sidecar optional)
> **Last updated:** Apr 2026

This document is the **single source of truth for the demo**. Start at §1 for the walkthrough script, use §2 as a cheat sheet if you need to jump to a specific surface, and §3 for the technical detail if anyone asks "how does it work?".

---

## 1. Demo script (≈10 min, happy-path)

### 1.1 Expenses — end-to-end lifecycle (3 min)

1. **Sidebar → Financial → Expenses** → lands on `ExpensesListPage`.
   - Point out: filters (status / bearer / property / vendor / date range), server-driven pagination, KPI cards at top (count + totals by status).
2. **Click "Record expense"** → `/expenses/new` (`ExpenseCreatePage`).
   - **OCR dropzone at the top** — drag a receipt. Show: upload progress → "Reading document..." → extracted fields with confidence chips → click "Apply to form". The amount, date, vendor, and reference auto-fill (blank fields only, never overwrites what the user typed).
   - Pick a **category** → the **bearer_type selector auto-suggests** (utilities → renter, taxes → owner, maintenance → owner, office supplies → agency). Mirrors backend `ExpenseCategory.DefaultBearer()`. If the user already picked a bearer, we don't surprise them by flipping it.
   - Submit — lands on the detail page.
3. **ExpenseDetailPage** — show:
   - Status chip
   - **Lifecycle timeline** (`ExpenseTimeline.vue`): Draft created → Submitted → Approved → Marked paid, with timestamps + rejection notes if any.
   - Action buttons gate purely on **workflow state** (e.g. "Approve" only shows when `status = pending_approval`). **Authorization is enforced by the backend** — 403s are caught by `apiClient` and surfaced as a toast. We do not try to second-guess permissions in the UI.
4. Click **Submit → Approve → Mark paid** → watch the timeline grow.
5. (Optional) Click **Void** → shows the void reason in the timeline.

### 1.2 Cross-surface entry points (1 min)

- Go to **Owner detail → Record expense** → drops you into the create form with `?owner_id=<uuid>` pre-filled (bearer auto-set to `owner`).
- Go to **Property detail → Record expense** → same, with `?property_id=<uuid>` pre-filled.
- Go to **Owner statement detail → Add expense** → routes to the same modern flow (old legacy modal is gone).
- Old URL `/properties/:id/expenses/record` — **301-redirects** to the new form.

### 1.3 Vendors (2 min)

- **Sidebar → Financial → Vendors** → `VendorsListPage`. Filters by kind, status, search.
- **New vendor** → form with kind (supplier / service provider / utility / tax authority / partner / other — **no contractor**, backend rejects it, those come from the maintenance module).
- **Vendor detail** — three tabs:
  - **Identity** — name, kind, contact
  - **Account** — A/P balance (shows "—" if `/vendors/:id/account` returns 403; no crash)
  - **Expenses** — paginated history scoped to this vendor
- **Edit** on detail page — inline edit, backend enforces authz on `PATCH`.

### 1.4 Ledger Adjustments (2 min) — **four-eyes approval flow**

- **Sidebar → Financial → Ledger adjustments** → `LedgerAdjustmentsPage`.
- Create a correction → **draft**.
- **Submit** → requires ≥ 20-char description + counterparty account + supporting document.
- **Approve** → first approval.
- **Second approve** → must be a **different user** (backend rejects the same actor). We disable the button for the first approver with a tooltip.
- **Post** → ledger entry is actually created.
- **Reverse** → posts the mirror entry (audit trail preserved).

### 1.5 Recurring Schedules (1 min)

- **Sidebar → Financial → Recurring schedules** → list of CRON-driven expense templates.
- **Pause / Resume / Run now** inline actions. "Run now" creates the next expense immediately, useful for testing + catch-up.

### 1.6 OCR feature flag (30 s)

- Set `VITE_OCR_ENABLED=false` in `.env` → dropzone disappears, rest of the form works unchanged. No error toast, no broken layout.
- Backend can also quiet-disable: if `/api/v1/ocr/cache` returns `404 feature_disabled` at runtime, UI hides the dropzone automatically.
- **Per-field accept/reject** — after extraction each field has a ✓/✗ toggle. Low-confidence fields (<60%) are **pre-rejected by default** so a sloppy pass can never silently overwrite carefully-typed manual input. One-click "Skip low-confidence fields" button on the banner. Footer shows `X skipped` / `All fields will be applied`.

### 1.7 Productivity polish (30 s — worth showing)

- **Silent polling** on `/expenses` and `/ledger-adjustments` — list refreshes every 20 s while the tab is visible, and immediately when it regains focus. No flash of a loading spinner — queues never go stale for reviewers working in parallel.
- **Keyboard shortcuts** on those same list pages — press `?` for the legend. `j/k` or `↑/↓` navigate rows, `Enter` opens, `n` creates. Useful for reviewers processing a batch.
- **Hydrated account names** on the adjustments list — we fetch owner/renter/vendor names in the background and replace the raw UUIDs once they resolve. No blocking, no flicker.
- **Native dialogs are gone** — every `window.prompt` / `window.confirm` has been replaced by a themed `PromptDialog` / `ConfirmationDialog`. Min-length validation on reject reasons, `Cmd/Ctrl+Enter` to submit, ESC to cancel.
- **Unified account picker** (`AccountPicker.vue`) on the adjustment + schedule create forms — one searchable component handles owner / renter / vendor / agency. Auto-resolves the singleton agency account so reviewers never paste UUIDs.
- **File previews** — receipts on the expense detail page and supporting docs on the adjustment detail page render as real thumbnails with a lightbox (images) or a "Open" button (PDFs). Old UUID-suffix stubs are gone.
- **Friendly error messages** — `apiErrors.ts` maps backend `error_code` values (e.g. `invalid_category`, `insufficient_balance`, `same_approver`) to localized strings. The user never sees raw backend JSON during the demo.

---

## 2. Cheat sheet — URL → page map

| URL | File | What to show |
|---|---|---|
| `/expenses` | `views/expenses/ExpensesListPage.vue` | List, filters, KPI cards |
| `/expenses/new` | `views/expenses/ExpenseCreatePage.vue` | Form + OCR + default bearer logic |
| `/expenses/:id` | `views/expenses/ExpenseDetailPage.vue` | Detail + timeline + lifecycle actions |
| `/vendors` | `views/expenses/VendorsListPage.vue` | Vendor list |
| `/vendors/new` | `views/expenses/VendorCreatePage.vue` | Create vendor |
| `/vendors/:id` | `views/expenses/VendorDetailPage.vue` | Tabs: identity / account / expenses |
| `/ledger-adjustments` | `views/ledger/LedgerAdjustmentsPage.vue` | List + four-eyes status |
| `/ledger-adjustments/new` | `views/ledger/LedgerAdjustmentCreatePage.vue` | Create draft |
| `/ledger-adjustments/:id` | `views/ledger/LedgerAdjustmentDetailPage.vue` | Submit → approve → 2nd approve → post → reverse |
| `/expense-schedules` | `views/schedules/ExpenseSchedulesPage.vue` | Recurring templates |
| `/owners/:id` | Owner detail | **Record expense** CTA |
| `/properties/:id` | Property detail | **Record expense** CTA |
| `/owners/:id/statements/:stId` | Owner statement | Expenses ledger-sourced, **Add expense** CTA |

### Sidebar structure (Financial group)

```
Financial
 ├─ Accounts
 ├─ Expenses        (NEW)
 ├─ Vendors         (NEW)
 ├─ Ledger adjustments (NEW)
 └─ Recurring schedules (NEW)
```

---

## 3. What changed under the hood (technical notes)

### 3.1 New files (frontend)

**Types**
- `src/types/expense.ts` — mirrors backend DTOs (21 canonical categories, 6 lifecycle states, bearer + source enums, Money with `amount`, `amount_major`, `currency`).
- `src/types/vendor.ts` — vendor kinds (no `contractor`).
- `src/types/ledgerAdjustment.ts` — reason enum, status enum, approval timestamps.
- `src/types/expenseSchedule.ts` — cron + lifecycle.

**Services (thin axios wrappers around `apiClient`)**
- `src/services/expenseApi.ts` → `/api/v1/expenses/*`
- `src/services/vendorApi.ts` → `/api/v1/vendors/*`
- `src/services/ledgerAdjustmentApi.ts` → `/api/v1/ledger-adjustments/*`
- `src/services/expenseScheduleApi.ts` → `/api/v1/expenses/schedules/*`
- `src/services/ocrApi.ts` → `/api/v1/ocr/*` and `/api/v1/files` (multipart upload)

**Composables**
- `src/composables/useOcrFeatureFlag.ts` — two-layer gate: env var + runtime probe.
- `src/composables/useExpenseTotals.ts` — derived totals for KPI cards.

**Stores (Pinia)**
- `src/stores/expensesStore.ts` — list + filters + pagination + lifecycle actions + `attachReceipt`.

**Components**
- `src/components/expenses/ExpenseTimeline.vue` — reconstructs the lifecycle from timestamps (no new backend fields needed).
- `src/components/expenses/OCRUploader.vue` — generic receipt/document dropzone, feature-flagged.

**Views** (see §2 table).

### 3.2 Files deleted / replaced

- `src/views/RecordExpensePage.vue` — **deleted** (legacy property-scoped form).
- `src/services/expenseTrackingService.ts` — **deleted** (silent-404 wrapper around dead endpoints).
- `src/components/properties/ExpenseList.vue` — **deleted**.
- `src/components/properties/RecordExpenseModal.vue` — **deleted**.
- `PostLedgerEntryModal.vue` — **deleted** (direct ledger writes replaced by the adjustment flow).

### 3.3 Routing

All new routes live in `src/router/index.ts` under the authenticated `AppLayout` children. The old `/properties/:propertyId/expenses/record` URL now 301-redirects to `/expenses/new?property_id=<uuid>` — safe to keep in external bookmarks.

### 3.4 Styling convention (expense / vendor / ledger-adjustment / schedule pages only)

- **Raw HTML `<button>` elements**, styled with Tailwind design tokens.
- **Do not import** `@/components/ui/button` in any of these pages (intentional — other modules keep using `<Button>`).
- Native HTML `<select>` / `<input>` on all filter bars and form fields — we found `reka-ui`'s `<Select>` with `value=""` leaves `pointer-events: none` on `<body>`, which **freezes the whole app's navigation**. Do not re-introduce it in these pages.
- i18n via `i18next-vue` (`useTranslation()` → `t('key', 'fallback')`). `vue-i18n` is not used.

### 3.5 Permissions / authorization

**We do not gate UI on canonical permission slugs any more.** Earlier attempts (`financial:read`, `financial:create`, etc.) were unreliable — the backend emits its own names, UI couldn't keep up. Current rule:

- **Action buttons gate only on workflow status** (e.g. Approve is only visible when `status = pending_approval`).
- **Backend is the sole authority on authz.** `apiClient` catches every 403 and fires a toast with the backend's own error message. No frontend guessing.
- This also means: if a user *looks* like they can click "Approve" but isn't actually authorized, they'll get a clean toast — they won't be lied to by a missing button.

### 3.6 OCR feature flag — how it decides

```
isEnabled = VITE_OCR_ENABLED env var
           AND
           runtime probe of /api/v1/ocr/cache returned OK (not 404 feature_disabled)
```

The probe runs once per session and is cached across component mounts. If the env flag is off, **no network call is made** — OCR section simply never renders. Safe default: off.

### 3.7 Money / XOF trap (callout)

- **Requests** send `amount` in **major units** (e.g. `1500` XOF = 1500, not 150000).
- **Responses** include both `amount` (minor units) and `amount_major` (human units). We always read `amount_major` via `formatMoney(MoneyResponseDTO)`.
- This avoids the regression where XOF amounts were inflated by 100 (fixed in backend migration `20260412000001`).

---

## 4. Known omissions (demo safely)

If anyone asks, these are **deliberately out of scope** for this PR:

| Area | Status | Why |
|---|---|---|
| Bulk CSV import of expenses | Deferred | We already have a generic bulk-import flow; a dedicated expense template can ride its own PR. |
| Work-order-driven expense creation | Automatic (backend) | `WorkOrderCompletedEvent` fires → expense appears in list with `source_type=work_order`. No UI work needed. |
| Tax module linkage | Automatic (backend) | Appears as `source_type=tax`. |
| Dashboard widgets (`ExpensesSummaryCard`, `AdvanceExposureCard`) | Deferred to follow-up PR | POC has them; clean port, no new design. |
| `OwnerAdvancesView` | Deferred to follow-up PR | POC has it; clean port, no new design. |
| Read-only ledger UI cleanup | Intentionally not done | Backend still exposes `/accounts/renters/:id/ledger/charges`, `/agency/ledger/income`, etc. Per the "use what backend has" rule, we don't blank them out unless the backend removes them. |
| Statement review per-line actions (defer / annotate / split / dispute / add-adjustment) | Deferred to follow-up PR | Separate UX design, out of scope here. |
| Ledger-adjustment detail: inline edit of amount / description | Deferred | Backend supports `PATCH` on draft only; we can add it later once we have a split-view. For now, rejected adjustments are replaced by a new draft. |
| Schedule detail page (single-schedule view) | Deferred | The list page exposes all actions (pause/resume/cancel); detail is mostly a read-only reprise. |

---

## 5. "If something breaks during the demo" playbook

| Symptom | Likely cause | Fix |
|---|---|---|
| OCR dropzone never shows | `VITE_OCR_ENABLED=false` in `.env`, or backend returned `feature_disabled` | Check `.env`, restart dev server (`npm run dev`). |
| "expense category is not valid" (400) | Stale category in the form | This was fixed — 21 canonical categories only. If it comes back, we're out of sync with backend again. |
| All clicks stop working after visiting Expenses | Reintroduction of `reka-ui` `<Select value="">` | Replace with native `<select>` — see §3.4. |
| Timeline only shows "Draft created" | Expense is actually still a draft | Submit it — not a bug. |
| "Second approve" disabled | You're the same user who did the first approve | Switch users, or show this is the four-eyes rule working as designed. |
| Record expense from Owner page drops user to empty form | `owner_id` query param missing | Check the link; `useRouter().push({ name: 'expense-create', query: { owner_id } })`. |
| `Unterminated string constant` Vite error | i18next `{{var}}` placeholders sitting inside a Vue template mustache | Move the `t('key', 'text {{var}}', {...})` call into a `computed` in `<script setup>` and bind the computed. Same fix we applied in `PromptDialog.vue`, `LedgerAdjustmentsPage.vue`, `OCRUploader.vue`. |
| Keyboard shortcuts fire while typing in a filter | `onKeydown` not guarding against `<input>` / `<textarea>` | Confirm `isTypingInField(e.target)` is still first in the handler. |

---

## 6. Smoke checklist before the meeting

- [ ] `npm run dev` — clean start, no red in the terminal
- [ ] Navigate to `/expenses`, `/vendors`, `/ledger-adjustments`, `/expense-schedules` — all four render
- [ ] Create an expense end-to-end (draft → submit → approve → pay)
- [ ] Create a ledger adjustment draft (doesn't need to go all the way to post for the demo)
- [ ] Pause/resume a recurring schedule
- [ ] `.env` has `VITE_OCR_ENABLED=true` if the sidecar is running, else `false`

---

## 7. One-liner summary (for the meeting opener)

> "The expense module is fully integrated. Create/submit/approve/pay/void, ledger-aware timeline, OCR on every create page (feature-flagged), vendors with account balance, the four-eyes ledger adjustments flow, and recurring-schedule CRUD with pause/resume/run-now. Same entry points from owner, property, and owner-statement detail pages. Backend drives authorization — we don't second-guess permissions in the UI."

---

## 8. Appendix — Four-eyes flow walkthrough (screen-by-screen)

If someone drills in on the ledger adjustment flow, here's the exact narration:

1. **Draft** — `POST /ledger-adjustments` creates a draft with status `draft`. Required at creation: target account, amount, entry type, description (≥ 20 chars), reason. **Counterparty and supporting document can be added later.**
2. **Attach document** — on the detail page, click "Attach document". Under the hood: `POST /files` (multipart) returns `file_id`, then `POST /ledger-adjustments/:id/documents { file_id }`. The same generic file endpoint used by OCR.
3. **Submit** — button only appears when all three gates pass: status is `draft`, counterparty is set, and at least one doc is attached. Backend enforces the same preconditions — if the button is missing client-side for some reason, the backend 400 will surface a clear error.
4. **First approve** — any authorized user clicks "Approve" while status is `pending_approval`. Backend records the approver's user ID + timestamp, status → `approved`.
5. **Second approve** — a **different** user must click "Second approve". The UI disables the button for the first approver with a tooltip explaining why. Backend also enforces (HTTP 403 if same user).
6. **Post** — only available once both approvals are recorded. Writes the actual balanced entry into `financial.ledger_entries` via `LedgerService.PostTransaction`. Idempotent — safe to retry.
7. **Reverse** — only available from `posted`. Writes a mirror transaction with `reverses_adjustment_id` set. The original stays visible; we never delete ledger history.

**Why four-eyes:** SOX-style control. The operator and the reviewer cannot be the same human. This is the single hardest guarantee the financial module makes and it's worth ~30 seconds in the demo.
