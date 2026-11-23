# Prospect Approval → Proforma Invoice — End-to-End Trace

**Date:** 2026-05-27
**Status:** Documentation — captures current behaviour; flags one open bug for follow-up
**Related:** `prospect-workflow-ux-gaps-v2.md` (rev 1.0 mentions "duplicate proforma fix" — see §5 below for why that earlier fix did NOT close the gap)

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-27 | Initial document. End-to-end trace of `POST /api/v1/rental/prospects/:id/approve` through to proforma PDF generation. Clarifies trigger model (workflow-driven auto + optional manual API). Documents an unmitigated duplicate-document risk where the sync and async generation paths both fire for every approval. |
| 2026-05-27 | Corrected endpoint path — the Swagger annotation on `ApproveProspect` (`prospect_handler.go:366`) declares the path without the `/rental/` segment, but the route is actually mounted at `/api/v1/rental/prospects/:id/approve` (`rental_routes.go:47,53,271,287`). FE base path `/rental/prospects` confirms. Filed follow-up to fix the stale Swagger docstring. |

---

## TL;DR

Clicking **Approve** on a prospect:
1. Calls **`POST /api/v1/rental/prospects/:id/approve`** (no body required, optional `{ reason }`).
2. Server mutates the prospect, saves it atomically with a `ProspectApprovedEvent` outbox row.
3. **Two document-generation paths run** for the same approval:
   - **Sync** (in-request, blocking): `StageDocumentGeneratorAdapter` → `WorkflowDocumentOutputService.ProcessStageOutputs` → `DocumentGenerationService.GenerateDocument` → `ProformaAssembler.AssembleData` → render HTML → PDF.
   - **Async** (eventually-consistent): outbox publishes `rental.prospect.approved` → NATS → `ProspectApprovedHandler` calls the **same** `ProcessStageOutputs` with the **same** args.
4. Frontend subscribes to `document.generated` over WebSocket, falls back to polling after 10 s.

The proforma is **auto-generated** when the workflow stage is configured with `document_outputs[].enabled: true` — no second API call is needed. A **manual** `POST /api/v1/documents/generate` exists for on-demand regeneration, but is independent of the workflow.

**Bug (unmitigated):** sync + async produce two `documents_management.documents` rows per approve, each with a distinct sequence and document number. See §5.

---

## 1. Frontend

**View:** `frontend/maagi-ui/src/features/prospects/views/ProspectDetailView.vue:758` (`confirmApproveProspect`)

```ts
const docsPromise = waitForDocumentGeneration()   // ① subscribe FIRST
await approveProspect(prospectId.value)           // ② fire HTTP
const generatedDocs = await docsPromise           // ③ await WS or 10 s timeout
```

- `approveProspect` (composables `useProspects.ts:138`) calls `prospectApi.approveProspect` (`services/prospectApi.ts:133`):
  - `POST /api/v1/rental/prospects/:id/approve` with optional `{ reason }`.
- `waitForDocumentGeneration()` opens a `subscribe('document.generated', ...)` on the shared WebSocket, filtered by `related_entity == "prospect:<UUID>"`. After 10 s with no event, falls back to `GET /api/v1/documents?related_entity=prospect:<UUID>&limit=5&sort_order=desc`.

> The WebSocket subscription is currently a **dead-letter** (see §6). The 10-s timeout always fires; the FE always recovers via the polling fallback. This is a UX-only issue but worth knowing when timing the success modal.

## 2. Backend — HTTP route + handler

**Route:** `internal/modules/rental/presentation/routes/rental_routes.go:287`
```go
prospects.POST("/:id/approve", prospectHandler.ApproveProspect)
```

**Handler:** `internal/modules/rental/presentation/handlers/prospect_handler.go:367`
- Extracts `tenant_id` / `user_id` from the JWT.
- Sets a 10-second context timeout (`context.WithTimeout`).
- Calls `prospectService.ApproveProspect(ctx, prospectID, tenantID, req)`.

Error mapping:
| Service error | HTTP |
|---|---|
| `ErrProspectNotFound` | 404 |
| `ErrInvalidStatusTransition`, `ErrApplicationNotSubmitted` | 409 |
| any other | 500 |

## 3. Service layer — state transition + two parallel paths

**Service:** `internal/modules/rental/application/services/prospect_service.go:403`

```go
// (a) load + validate transition
prospect.Status.CanTransitionTo(ProspectStatusApproved)

// (b) domain mutation — adds ProspectApprovedEvent to aggregate
prospect.Approve(req.ApprovedBy, req.Reason)

// (c) persist — outbox writes the event in the SAME tx as the prospect row
prospectRepo.Save(ctx, prospect)

// (d) ★ SYNCHRONOUS doc generation, called BEFORE returning
stageDocumentGenerator.GenerateStageDocuments(
    ctx, prospect.TenantID,
    "prospect_to_renter",  // workflow_type
    "approved",            // stage_id
    "prospect:<UUID>",     // entityRef
    req.ApprovedBy,
)
```

Two outputs emerge from `(c)` + `(d)`:
- **Sync** (`d`) — primary, fires before the HTTP response returns.
- **Async** (`c` via outbox) — `rental.prospect.approved` → NATS → `ProspectApprovedHandler` (`internal/modules/documents/infrastructure/events/rental_event_handlers.go:456`) calls the *same* `ProcessStageOutputs(...)` with the *same* args. Intended as a retry safety net but **fires unconditionally** even when sync succeeded (see §5).

## 4. Sync adapter — workflow → assembler → PDF

### 4.1 RLS adapter

`StageDocumentGeneratorAdapter` (`internal/modules/documents/infrastructure/adapters/stage_document_generator_adapter.go:42`):
1. Sets up an RLS context (`SELECT set_config('app.current_tenant_id', ...)`), opens a raw tx, installs a savepoint pool on the gorm session.
2. Calls `outputService.ProcessStageOutputs(rlsCtx, tenantID, workflowType, stageID, entityRef, generatedBy)`.
3. On `cleanup()`, commits its own raw tx — **independent of the prospect service's outer tx**.

### 4.2 Workflow output dispatch

`WorkflowDocumentOutputService.ProcessStageOutputs` (`internal/modules/documents/application/services/workflow_document_output_service.go:46`):
1. **Resolve effective workflow** — `workflowResolver.ResolveWorkflow(ctx, tenantID, "prospect_to_renter")` merges the platform default with the tenant's regulatory profile and any per-tenant overrides, all stored as JSONB in `tenant.workflow_definitions`.
2. **Find the `approved` stage** and read its `DocumentOutputs` array.
3. **For each output**, skip if `!output.Enabled`, else build `GenerateDocumentRequest{TenantID, DocumentType, EntityRef, RelatedEntity, Language="fr", GeneratedBy}` and call `DocumentGenerationService.GenerateDocument`.

**Default seeding** (`internal/infrastructure/database/migrations/20260424000003_seed_workflow_document_outputs.sql:25`):
```sql
'[{"document_type": "proposal_invoice", "enabled": false, "auto_send": false}]'
```
The proforma is **off by default**. A tenant must enable it via the Template-Workflow Integration admin UI; otherwise approve produces no document.

### 4.3 Document generation

`DocumentGenerationService.GenerateDocument` (`internal/modules/documents/application/services/document_generation_service.go:141`):
1. Fetch template + active version for `document_type = "proposal_invoice"`.
2. Fetch tenant branding.
3. **Assemble entity data** — looks up the `ProformaAssembler` from `assemblerRegistry` (matched on `EntityType = "prospect"`).
4. `GetNextSequence(tenant, "proposal_invoice", year, entityCode, period)`.
5. Render HTML → PDF (Gotenberg/Chromium).
6. **Atomic save** (`document_generation_service.go:287`):
   ```go
   RunInTransaction:
     documentRepo.Create(doc)
     outboxStore.SaveEvent(tx, &DocumentGeneratedEvent{...})
   ```
7. Outside the tx: register PDF in the Files module (S3 / Garage), non-fatal. Idempotency check at this step skips duplicate file uploads if `FileName == "<DocumentNumber>.pdf"` already exists for the entity (added in commit `a7331a89` — see §5 for why it does NOT prevent duplicate documents).

### 4.4 Proforma assembler

`ProformaAssembler.AssembleData` (`internal/modules/documents/application/services/assemblers/proforma_assembler.go:48`):
- Loads the prospect (`prospectRepo.GetByIDWithTenant`).
- Loads the first interested property (`propertyRepo.FindByID`) — optional.
- Computes proposed rent: `options["proposedRent"]` → `BudgetRange.Max` → `BudgetRange.Min` → 0.
- Builds 7 line items with hard-coded Côte d'Ivoire defaults:

| # | Item | Quantity | Unit price | Amount |
|---|---|---:|---:|---:|
| 1 | Dépôt de garantie | 2 | rent | 2 × rent |
| 2 | Charges locatives | 2 | chargesAmount | 2 × chargesAmount |
| 3 | Avance de loyers | 2 | rent | 2 × rent |
| 4 | Honoraires Agence | 1 | rent | 1 × rent |
| 5 | Frais de dossiers | 10% | rent | 0.10 × rent |
| 6 | Frais de timbres | – | 5 000 | 5 000 XOF |
| 7 | Honoraires de renouvellement (1 an) | 1,5% | – | – *(deferred)* |

- Generates a proforma number `PF-<YYYY>-<short-hash>`.
- Stamps `__entity_context = {entity_type: "prospect", entity_code: "<initials>-<short-id>", billing_month: "MM-YYYY", ...}` which the generation service uses for document naming and sequencing.

## 5. Trigger model — auto vs explicit API call

> **Question:** "Is the file auto-generated simply when the workflow is configured, or do we need a separate API call?"
>
> **Answer:** **Both paths exist and serve different purposes.**

### 5.1 Auto-generation (the default path the UI uses)

The PDF is generated automatically by the workflow when **all three** conditions hold:

| Condition | Where checked |
|---|---|
| 1. Prospect transitions to a stage with `document_outputs` configured | `tenant.workflow_definitions.config->'stages'[i]->'document_outputs'` |
| 2. The matching output has `enabled: true` | `WorkflowDocumentOutputService.ProcessStageOutputs` line 82 |
| 3. The output's `document_type` has a registered assembler for the entity type | `assemblerRegistry.GetAssembler("prospect")` returns `ProformaAssembler` |

If any condition fails, the approve call still succeeds but no document is produced. The FE will time out on the WS subscription and the polling fallback returns an empty list.

**No second API call is needed.** The `POST /api/v1/rental/prospects/:id/approve` request alone produces the PDF (or doesn't, per the conditions above). The FE just waits for it.

### 5.2 Manual generation (the escape hatch)

There is *also* an explicit endpoint that any caller can use to produce a document independent of the workflow:

```
POST /api/v1/documents/generate
{
  "document_type": "proposal_invoice",
  "entity_ref":    "prospect:<UUID>",
  "related_entity":"prospect:<UUID>",
  "language":      "fr",
  "template_id":   "<optional>",
  ...
}
```

Handler: `internal/modules/documents/interfaces/http/document_handler.go:99`. This is **not** invoked by the prospect approve flow today. It is wired up for:
- Admin / power-user regeneration ("regenerate proforma with different proposedRent / chargesAmount").
- Other workflows that need a one-off document outside a stage transition.

A second related endpoint, `POST /api/v1/documents/:id/regenerate` (`document_handler.go:358`), re-runs generation against an existing document — useful after a template update.

### 5.3 Decision matrix

| Caller wants… | Use… |
|---|---|
| Standard "approve → user sees proforma" | Just `POST /api/v1/rental/prospects/:id/approve`. The workflow auto-fires. |
| One-off proforma with custom rent / charges | `POST /api/v1/documents/generate` with `data: { proposedRent, chargesAmount }`. |
| Re-issue same proforma against a newer template | `POST /api/v1/documents/:id/regenerate`. |
| Cancel/void a proforma | `POST /api/v1/documents/:id/void`. |

## 6. Event topology

| Event | Topic | Producer | Consumers | Notes |
|---|---|---|---|---|
| Prospect approved | `rental.prospect.approved` | `prospect.Approve()` via outbox dispatcher | `ProspectApprovedHandler` (re-runs `ProcessStageOutputs`) | See §7 for the duplicate-document risk |
| Document generated | `document.generated` | `DocumentGenerationService` via outbox | `DocumentGeneratedHandler` (logs + inbox-dedup) | **No WebSocket bridge** — FE subscription never fires |

### The dead-letter WebSocket

The FE `subscribe('document.generated', ...)` connects to `GET /ws?token=…` (`internal/modules/realtime/routes/realtime_routes.go:77`), but **no backend code calls `RealtimeService.BroadcastToTenant(..., "document.generated", ...)`**. Verified by searching all `BroadcastToTenant` callers — only `owner`, `import`, and `messaging` modules push; never `documents`. The FE always times out on the WS and falls back to polling.

**Easy win:** add a `DocumentGeneratedRealtimeHandler` that forwards the outbox event to `realtimeHub.BroadcastToTenant(tenantID, &Message{Type: "event", Topic: "document.generated", Data: payload})`, mirroring the pattern in `internal/modules/owner/infrastructure/events/payment_event_handler.go:92`.

## 7. Bug: duplicate proforma per approval

**Status:** Open. The `prospect-workflow-ux-gaps-v2.md` revision history claims a "duplicate proforma fix" was landed on 2026-04-26 (commit `3f8c43bf` — "fix: make critical steps synchronous"), but that commit's claim that *"the NATS handler's inbox check prevents duplicate generation"* is **incorrect**. See §7.2 below.

### 7.1 The duplication

`cmd/api/bootstrap/modules/documents.go` wires **both** paths at startup:
- Line 462 — `RegisterProspectDocumentHandlers` registers the async `ProspectApprovedHandler`.
- Line 492 — `SetStageDocumentGenerator` wires the sync `StageDocumentGeneratorAdapter` into the prospect service.

On every successful `Approve`:
1. **Sync** (HTTP thread) — `ProcessStageOutputs(...)` creates `documents` row **D1** with sequence S, document number `PF-2026-S`.
2. **Outbox** commits the `rental.prospect.approved` event atomically with the prospect save.
3. **Async** (NATS worker) — `ProspectApprovedHandler.Handle` calls `inboxStore.ProcessIdempotent(tenantID, eventID, "ProspectApprovedHandler.Handle", ...)`.
   - Inbox table has **no prior row** for this `(tenant, eventID, handler)` (because the sync path doesn't write to the inbox).
   - `ProcessIdempotent` claims the event and proceeds.
4. Async calls the same `ProcessStageOutputs(...)` → creates `documents` row **D2** with sequence S+1, document number `PF-2026-(S+1)`.
5. DB ends with two proformas, two different doc numbers, same `related_entity = "prospect:<UUID>"`, same `document_type = "proposal_invoice"`.

### 7.2 Why the 2026-04-26 "fix" didn't close the gap

The commit `3f8c43bf` message says:

> If the synchronous generation succeeds, the NATS handler's inbox check prevents duplicate generation.

This is a misunderstanding. `inboxStore.ProcessIdempotent` is keyed on **`(tenant_id, message_id, handler_name, event_type)`** — where `message_id` is the NATS event UUID (`internal/shared/infrastructure/messaging/inbox/store.go:125`). The unique constraint dedupes against **the same NATS message being delivered twice**, not against "the sync path already generated a document for the same prospect approval".

The sync path:
- Runs in the HTTP handler.
- Calls `ProcessStageOutputs` directly (no event, no inbox row).
- Commits its own raw tx via `StageDocumentGeneratorAdapter.cleanup`.

So when the NATS handler picks up the `rental.prospect.approved` event, the inbox lookup sees a clean `(tenant, eventID, handler)` tuple, claims it, and runs `ProcessStageOutputs` a second time.

### 7.3 Why the 2026-05-07 file-level dedup ALSO doesn't close the gap

Commit `a7331a89` ("fix: duplicate records during payments") added an idempotency check in `DocumentGenerationService.GenerateDocument`, but **only at the file-registration step** (S3 / Garage upload):

```go
// internal/modules/documents/application/services/document_generation_service.go (after commit a7331a89)
expectedFileName := fmt.Sprintf("%s.pdf", doc.DocumentNumber)
for _, ef := range existingFiles {
    if ef.FileName == expectedFileName { alreadyRegistered = true; break }
}
if !alreadyRegistered { s.fileService.UploadFile(...) }
```

This guards against API retries that land on **the same document number**. It does **not** help here because each call to `GenerateDocument` allocates a fresh sequence via `GetNextSequence`, so `doc.DocumentNumber` is **different** on the second call → `expectedFileName` is different → no match → upload proceeds → two files registered as well.

### 7.4 Evidence the bug is reproducible

Three observations are sufficient to conclude the bug exists in production:

1. `cmd/api/bootstrap/modules/documents.go:462` and `:492` both fire — verified by reading the bootstrap.
2. `DocumentGenerationService.GenerateDocument` (lines 141–311) contains no lookup of `documentRepo.FindByRelatedEntity` / `ExistsBy(related_entity, document_type)` before creating the new row — verified by grep.
3. `inboxStore.ProcessIdempotent` is keyed on `messageID` (the NATS event ID) — verified at `store.go:125` and at the unique-constraint behaviour in `Create(inboxEvent)` line 153.

If the bug were not happening, the `documents` table for any tenant with the proforma output enabled would have at most one `proposal_invoice` per approved prospect. Quick check (read-only):

```sql
SELECT related_entity, COUNT(*) AS n
FROM documents_management.documents
WHERE tenant_id = '<tenant>'
  AND document_type = 'proposal_invoice'
  AND related_entity LIKE 'prospect:%'
GROUP BY related_entity
HAVING COUNT(*) > 1
ORDER BY n DESC;
```

### 7.5 Proposed fixes (smallest first)

**Option A — Sync writes an inbox claim before the async event dispatches** (least intrusive). After a successful sync run, write a row keyed on the *would-be* event ID into the inbox table with the async handler's `handler_name`, so the eventual NATS handler hits a `duplicate_key` on `ProcessIdempotent` and skips. Requires the prospect aggregate's event to expose a stable event ID at save time (already true — domain events generate the ID at construction).

**Option B — Stage-aware idempotency in `DocumentGenerationService`** (best fix). Add a guard before `GetNextSequence`:

```go
// New repo method: returns the most-recent doc for (tenant, related_entity, document_type)
existing, err := s.documentRepo.FindLatestByRelatedEntity(ctx, req.TenantID, req.RelatedEntity, req.DocumentType)
if err == nil && existing != nil {
    // Already generated within the dedup window — return it instead of creating a duplicate.
    return responseForExisting(existing), nil
}
```

This is **correct for both the sync-vs-async case AND for genuine API retries** with idempotency keys. The dedup window can be infinite (one-and-done) for `proposal_invoice` since regeneration goes through the explicit `POST /documents/:id/regenerate` endpoint.

**Option C — Delete one of the two paths**. Either:
- Drop the async `ProspectApprovedHandler` registration in bootstrap. Sync becomes the only path; if it fails the user gets a 500 and re-clicks Approve. *Trade-off:* loses the "retry on transient failure" safety net.
- Drop the sync `StageDocumentGenerator` wiring. Async becomes the only path; the FE must rely on the WS bridge (which doesn't exist) or polling. *Trade-off:* loses the "PDF ready before HTTP response returns" UX.

**Recommendation:** **Option B**, optionally combined with deleting the *async* path (it currently provides no benefit — sync runs in the same RLS-scoped tx and the FE polls anyway). Total surface area: one new repo method, one new branch in `GenerateDocument`, one bootstrap deletion, one regression test.

### 7.6 Tests this fix needs

- Unit test on `DocumentGenerationService.GenerateDocument`: when an existing document for the same `(related_entity, document_type)` is returned by the repo lookup, the new call returns it (or a wrapper indicating "already generated") **without** allocating a new sequence, calling the assembler, rendering HTML, or writing a new outbox event.
- Integration test on `ApproveProspect`: invoking the service end-to-end (sync + async paths both wired) results in **exactly one** row in `documents_management.documents` for the prospect.
- Regression: existing `RegenerateDocument` test path must still produce a new row (it goes through a different command).

## 8. Sequence summary (single click → PDF on screen)

```
[FE] click Approve
[FE] subscribe('document.generated', filter=prospect:<id>)   ← dead-letter
[FE] POST /api/v1/rental/prospects/:id/approve
     [BE] prospect.Approve() → outbox(rental.prospect.approved)
     [BE] prospectRepo.Save (atomic with outbox)
     [BE] StageDocumentGeneratorAdapter (sync, own RLS tx)
       └─ ProcessStageOutputs("prospect_to_renter","approved")
            └─ for each enabled output (proposal_invoice if tenant flipped it on):
                 └─ DocumentGenerationService.GenerateDocument
                      ├─ ProformaAssembler.AssembleData (prospect+property)
                      ├─ render HTML → PDF
                      └─ atomic: documentRepo.Create + outbox(document.generated)
     [BE] return 200 with the prospect
[FE] await 10s for WS event (never arrives — no bridge wired)
[FE] timeout → GET /api/v1/documents?related_entity=prospect:<id>
[FE] display PDF in success modal

(in parallel, after outbox dispatch — see §7)
[BE] NATS → ProspectApprovedHandler → ProcessStageOutputs(same args)
     ↳ re-runs document generation — creates a SECOND doc row (bug)
[BE] NATS → DocumentGeneratedHandler → logs + no-op (no WS forwarder)
```

## 9. Three things worth fixing (in priority order)

1. **Duplicate proforma (§7)** — P1 data-integrity issue. Currently every successful approve produces two `proposal_invoice` documents with different doc numbers. Fix per Option B above.
2. **Default disabled (§4.2)** — confusing UX: out of the box, approving produces *no* document. Either flip the migration's default to `enabled: true` for `proposal_invoice` on the `approved` stage (least surprise), or add a clearer banner in the admin UI explaining the workflow output must be turned on first.
3. **Dead WebSocket subscription (§6)** — UX-only: success modal hangs for the full 10 s when it could show the PDF in ~800 ms. Mirror the owner/payment realtime forwarder pattern.
