# My Work — Unified Work Queue Design

A redesign of **Home → My Work** so the board shows *all* actionable work across
modules (maintenance, leasing, collection, owner decisions, move-in/out) as one
filterable queue — not just rows from the `tasks` table. Motivated by a concrete
number mismatch reported on KCRA and inspired by the `MAAGI My Work Dashboard 1`
mockup.

## Revision History

| Date | Change |
|------|--------|
| 2026-11-10 | Initial proposal. Grounded in live KCRA data + a code recon of `reporting/my_work_service.go`, the `tasks` module, and the `maintenance` module. |
| 2026-11-10 (rev 2) | Direction chosen: **Option C (hybrid)**. Visual mockups of all three options published for comparison. Starting implementation with the **P1 quick win** (union tasks + maintenance on the board; reconcile Agency-Queue tab ⇄ KPI tile). |
| 2026-11-10 (rev 3) | **P1 shipped.** New read-time aggregator `GET /reporting/my-work/items` (additive `WorkItemTasksReader`/`WorkItemCaseReader` ports) unions open tasks + non-terminal maintenance into normalized `WorkItem`s with `mine`/`agency`/`unassigned` counts from one fetch. FE board replaced with `WorkItemList` (task rows act inline; maintenance rows overlay live + link out); scope tabs now show reconciled counts. Verified on KCRA: Agency Queue went 0 → 2 (maintenance case now visible). Remaining: P2 (full mockup list — filters/pagination/right-rail), P3 (collection/owner-decision/move-in sources + maintenance staff assignment), P4 (optional materialization). |
| 2026-11-10 (rev 5) | **P3 agenda shipped.** "My agenda" widened to today + 7 days and now merges calendar events with the caller's upcoming dated work (tasks + scheduled maintenance) from the existing work-item readers, time-ordered; all-day entries show the date. Verified on KCRA (the Nov 12 task now appears). Also in P2: KPI tile titles no longer truncate (inline tiles replace the truncating `WideStatCard`); row actions moved to a kebab (⋯) menu; Quick Actions extracted to a shared `QuickActionsCard` reused by the Dashboard + My Work (translated from one place). Still open: dedicated `property_viewings` / `rental.move_events` agenda readers (empty on KCRA); collection / owner-decision work-item **sources**; maintenance **staff assignment** (claim-from-queue); the "Team Work" scope; the "All properties" filter + property-name column. |
| 2026-11-10 (rev 4) | **P2 shipped** (the mockup layout). Two-column layout: left = 4 KPI tiles (My open tasks / Overdue / Due today / Agency queue, counts from the union) + work-queue card with a filter bar (work type · priority · search) and pagination; right rail = My agenda + a **shared `QuickActionsCard`** now reused by both the Dashboard and My Work (raised buttons, one translated source). Row actions moved into a **kebab (⋯) menu**. Added a **Property / Unit** column — unit labels resolved via the existing `UnitRepository` (bounded, deduped, page-only). Findings: **My Agenda is correctly empty** on KCRA — the sole `tenant_schedules` row isn't a calendar event (no title, `is_calendar_event=false`, null start); broadening the agenda to operational items (viewings / signings / move-ins) is a **P3** item. Property-name (vs unit-number) resolution and the "All properties" filter also deferred to P3. |

---

## 0. Executive summary

My Work's **KPI strip** and **"My files"** card already aggregate across modules
at read time (maintenance cases + task counts), but the **task board** reads only
`GET /tasks`. Because maintenance requests, lease vetting, disbursements, rent
collection, and move-ins are **not** `tasks` rows, they never appear on the board.
The result is a dashboard that contradicts itself: "My files → Maintenance: 1" sits
directly above an **Agency Queue that reads 0**.

The `tasks` domain **already defines** the exact work-type taxonomy the mockup
wants (`maintenance`, `owner_decision`, `collection`, `move_in_out`, `dispute`,
`rental`, `general`) — but nothing populates those categories, so in practice the
board only ever shows manually-created `general` tasks.

**Recommendation:** adopt the mockup's **one unified work-item list** backed by a
**read-time aggregator (Option C, hybrid)** that unions the `tasks` table with
each module's live actionable queue into a single, filterable, paginated feed —
each row carrying a **work-type** chip, property/unit, priority, due date, and
actions that dispatch to the owning module. This avoids dual-write while making
the board tell the same story as the counters above it.

---

## 1. The problem (grounded in live data)

On KCRA, today:

| Surface | Source | Value |
|---------|--------|-------|
| My files → Maintenance | `maintenance` module (`FindByAssignee`) | **1** active (+1 cancelled) |
| KPI "Awaiting third party" | notifications | 2 |
| KPI "Overdue" | tasks + maintenance | 1 |
| Task board → **Agency Queue** | `GET /tasks?unassigned=true` | **0** |
| Task board → My tasks | `GET /tasks?assignee=me` | 1 (`general`, "schedule visit") |
| `financial.invoices` … | — | — |
| Maintenance requests (total) | `GET /maintenance/requests` | **2** (1 assigned, 1 cancelled) |

The user's observation — *"2 maintenance requests in the queue but the agency queue
shows zero"* — is exactly this: maintenance requests are a **separate store** from
`tasks`. Two further nuances make the mismatch worse:

1. **Assignment means different things per module.** A maintenance request's
   `assignee_user_id` is `null` even when `assigned_to` points at a **contractor** —
   so by task semantics it is neither "mine", "unassigned-to-staff", nor a task at
   all. The board can't classify it because it never sees it.
2. **The counters and the board use different pipelines.** KPIs/`my_files` are a
   read-time *union* (maintenance cases **added to** task counts — see the comments
   in `my_work_service.go`); the board is tasks-only. They were never guaranteed to
   agree.

## 2. Current architecture (two worlds)

```
                 ┌───────────────────────── My Work (FE) ─────────────────────────┐
                 │  KPI strip     My files card            Task board (Kanban)     │
                 └─────┬───────────────┬──────────────────────────┬───────────────┘
                       │               │                          │
        GET /reporting/my-work  GET /reporting/my-work      GET /tasks?scope
                       │               │                          │
      ┌────────────────┴───────────────┴───────┐          ┌───────┴────────┐
      │        my_work_service (aggregator)     │          │  tasks module  │
      │  AssignedCaseReader → maintenance       │          │  (tasks table) │
      │  TasksReader        → tasks counts      │          └────────────────┘
      │  NotificationReader → awaiting          │
      └─────────────────────────────────────────┘
```

- The **aggregator already exists** for counts, but there is **no aggregator for the
  list itself** — the board bypasses it and hits `tasks` directly.
- No cross-module code creates `tasks` (grep: zero `CreateTask` calls outside the
  tasks module). The category enum is defined but unused.

## 3. Target model (from the mockup)

One **work-item list**, every row uniform regardless of origin:

- Columns: **Task** (title + sub-line), **Work type** chip (Leasing / Maintenance /
  Finance / Collection …), **Property / Unit**, **Priority**, **Due date** (sortable),
  per-row `⋯` actions, selection checkbox for bulk ops.
- Tabs that are **counts, not just filters**: **My Tasks (n)** / **Agency Queue (n)** /
  **Team Work (n)** — the Agency-Queue count ties to the "Unassigned (Agency Queue)"
  KPI tile so they can never disagree.
- Filters: work type, property, priority + free-text search; pagination.
- Right rail: **My Agenda** (timed events) + **Quick Actions**.

The mockup is a **list**, not a Kanban — better for a mixed-source, filterable,
paginated feed than four fixed status columns.

## 4. Options & trade-offs

### Option A — Read-time aggregation only (virtual items, no tasks table at all)
Union every module's live queue at request time; drop the `tasks` table's role as
the board's backbone.

- **Pros:** zero duplication; each module stays the single source of truth; nothing
  to backfill or keep in sync.
- **Cons:** no place to store genuinely ad-hoc tasks or staff assignment for modules
  that lack it (owner-decision, collection, move-in today have **no** assignable work
  item — per `my_work_service.go`); cross-source sort/paginate is the hardest version
  of the problem; "assign to me" has nowhere to persist.

### Option B — Write-time task emission (materialize everything into `tasks`)
Each module emits a `Task` (via the existing `TaskCreatedEvent`) when actionable
work arises; the board becomes pure `tasks`.

- **Pros:** one store; uniform filter/sort/paginate/assign; the category enum finally
  gets used; the board's existing queries work unchanged.
- **Cons:** **dual-write** — every source lifecycle (request closed, lease vetted,
  disbursement paid) must reliably close its mirror task, or the board drifts;
  backfill of existing open items; duplicated state of record; most invasive.

### Option C — Hybrid (RECOMMENDED): tasks table + a read-time work-item overlay
Keep `tasks` as the store for **ad-hoc + staff-assignment** work. Add a **work-item
aggregator** (the list-level sibling of the existing count aggregator) that unions
`tasks` rows with each module's live actionable queue into one feed. Module-owned
items are **read-only overlays** whose actions deep-link into the owning module (or
dispatch via a small per-source action port); task-owned items keep full inline
actions.

- **Pros:** no dual-write for lifecycles the modules already own; one unified,
  filterable list (the mockup); reuses the pattern already proven by the count
  aggregator; incremental — add sources one at a time.
- **Cons:** the aggregator must normalize heterogeneous rows (a `WorkItem` view
  model) and handle cross-source paging/sort server-side; per-source action mapping;
  "assign a maintenance case to staff" still needs the maintenance module to grow
  staff assignment (today it assigns contractors only).

**Why C:** it matches how My Work **already** works (read-time union for counts),
turns the self-contradiction into consistency with the least architectural risk, and
leaves a clean path to materialize specific sources later if a true cross-module
work table is ever warranted.

## 5. Recommended design (Option C)

### Backend
- New read model `WorkItem { id, source ("task"|"maintenance"|…), work_type, title,
  subtitle, property_id, unit_label, priority, due_at, status, assignee_user_id,
  is_unassigned, actions[] }`.
- New `work_items` aggregator in reporting (sibling to the count aggregator): unions
  `TasksReader` + `AssignedCaseReader` (maintenance) first, then collection / owner-
  decision / move-in as those readers gain list (not just count) methods. Sorting,
  paging, and the `scope` (mine / agency-queue / team) applied **after** the union,
  server-side.
- `GET /reporting/my-work/items?scope=&work_type=&property_id=&priority=&page=&limit=`
  returning the standard paginated envelope. The existing `/reporting/my-work`
  (counts + agenda) stays; the board switches from `/tasks` to this endpoint.
- Agency-Queue semantics defined once: `is_unassigned` = (no staff owner) across
  sources, so the tile count and the tab count are computed from the **same** field.

### Frontend
- Replace the Kanban board with a **WorkItemList** (table) honoring the mockup:
  work-type chip, property/unit, priority pill, sortable due date, `⋯` actions,
  bulk-select. Tabs become count-bearing (My Tasks / Agency Queue / Team Work).
- Row actions: task-source rows keep Start/Complete/Snooze/Reassign; module-source
  rows show source-appropriate actions (e.g. "Open request", "Approve") that route
  into the owning module.
- Keep the right rail: My Agenda + Quick Actions (both already exist).

## 6. Quick win (ship before the full redesign)

Independent of Option C, resolve the **visible contradiction** now:

- Make the board's **Agency Queue** and the KPI tile read the *same* definition, and
  surface **maintenance cases on the board** (read-only rows that link into the
  maintenance module) via the already-wired `AssignedCaseReader`. Even a minimal
  union of tasks + maintenance makes "My files → Maintenance: 1" and the board agree.
- Alternatively (smallest change) relabel/scope the tile so it stops implying the
  board is the whole story — but that hides the gap rather than fixing it.

## 7. Phasing

1. **P1 — Quick win:** board unions tasks + maintenance (read-only overlay); tile ⇄
   tab counts reconciled. *(Fixes the reported bug.)*
2. **P2 — WorkItem model + `/reporting/my-work/items`** with tasks + maintenance;
   FE switches to WorkItemList (mockup layout).
3. **P3 — add sources:** collection, owner-decision, move-in/out as their readers
   gain list methods; grow maintenance **staff** assignment so cases can be claimed
   from the queue.
4. **P4 — (optional) materialization:** only if a source needs ad-hoc notes or
   staff-assignment it can't own itself, emit a mirror `Task` for *that* source.

## 8. Open questions

- **Team Work** scope: all agency staff, or the viewer's department/team only?
- Should module-source rows be **actionable inline** (per-source action port) or
  **link-only** into their module in P2? (Link-only is simpler; inline is the mockup.)
- Maintenance **staff** assignment: does the maintenance module grow an
  `assignee_user_id` distinct from its contractor `assigned_to`, or does claiming a
  case from the queue create a tracking task (P4) instead?
