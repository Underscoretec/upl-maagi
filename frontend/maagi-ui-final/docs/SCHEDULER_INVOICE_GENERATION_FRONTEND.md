# Scheduler for Invoice Generation — Frontend Alignment

Summary of what the backend developer (Regi) implemented and how the frontend should use it.

## What Regi Did (Backend)

1. **Scheduler ↔ Documents integration**  
   Recurring schedules now generate **Documents** (e.g. invoices) via the **Documents module**, not the legacy Invoice module.

2. **Schedule type `invoice_generation`**  
   - Registered in `cmd/api/bootstrap/modules/scheduling.go`.  
   - When a recurring schedule with this type triggers (via cron), the executor calls `DocumentScheduleActionHandler`, which uses `DocumentGenerationService` to generate one or more documents.

3. **Config shape** (stored in `schedule.config`)  
   The handler expects one of:

   **Single document:**
   ```json
   {
     "document_type": "invoice",
     "template_id": "<uuid-optional>",
     "title": "Monthly Rent Invoice",
     "language": "en",
     "related_entity": "invoice:12345",
     "data": {
       "tenant_name": "John Doe",
       "amount": 1200,
       "period": "2025-12"
     }
   }
   ```

   **Batch (multiple documents):**
   ```json
   {
     "document_type": "invoice",
     "title": "Monthly Rent Invoice",
     "items": [
       { "tenant_name": "John Doe", "amount": 1200, "period": "2025-12" },
       { "tenant_name": "Jane Smith", "amount": 1400, "period": "2025-12" }
     ]
   }
   ```

   - `template_id` optional; if omitted, default template for `document_type` is used.  
   - `language` defaults to `en`.  
   - `title` defaults to schedule name; backend appends a date suffix.

4. **API (universal scheduler)**  
   - `GET /api/v1/schedules/definitions` — list definitions.  
   - `GET /api/v1/schedules/definitions/invoice_generation` — get definition for invoice generation.  
   - `POST /api/v1/schedules` — create schedule (body includes `definition_id`, `name`, `occurrence_type: "recurring"`, `cron_expression`, `timezone`, `config`).  
   - `POST /api/v1/schedules/:id/run-now?force=true` — run schedule once immediately (for testing).  
   - `GET /api/v1/schedules/:id/history` — execution history.

5. **Cron**  
   Regi tested with **2-minute intervals**. Backend uses **6-field cron** (with seconds), e.g.  
   - Every 2 minutes: `0 */2 * * * *`  
   - Postman example uses `*/30 * * * * *` (every 30 seconds) for quick tests.

## References (Backend)

- **Integration doc:** `docs/archive/SCHEDULER_DOCUMENTS_INTEGRATION.md`  
- **Handler:** `internal/modules/documents/integration/scheduler_action_handler.go`  
- **Postman:** `docs/postman/maagi-scheduler-documents.postman_collection.json`  
- **Event:** `schedule.invoice_generation.triggered` in `configs/events/event_streams.json`

## Current Frontend State

- **Schedules UI:** `SchedulesManagementPage.vue`, `GoogleCalendarEventModal.vue` — create/list/update schedules via `schedulesApi` (`/schedules`, `/schedules/definitions`).  
- **Schedule types:** Definitions are loaded from API; i18n already has `schedules.types.invoice_generation` and `schedules.typeDescriptions.invoice_generation`.  
- **Create payload:** `CreateScheduleRequest` includes `config?: Record<string, unknown>`.  
- **Gap:** The create-schedule flow is built for **calendar-style events** (start/end, recurrence, recipients). There is no dedicated flow for **invoice_generation** that:
  - Builds `config` in the shape above (`document_type`, `title`, `language`, `data` or `items`).  
  - Uses a cron expression (e.g. 2-minute for testing).  
  - Optionally calls **Run now** (`POST /schedules/:id/run-now?force=true`).

## Implemented (Frontend)

1. **Merged main**  
   Latest backend (scheduler–documents integration, `SCHEDULED_INVOICE_GENERATION_API.md`) is merged into this branch.

2. **Run now**  
   - `schedulesApi.runScheduleNow(scheduleId, force = true)` calls `POST /api/v1/schedules/:id/run-now?force=true`.  
   - **Schedules Management** table: for **recurring** and **active** schedules, the actions menu includes **“Run now”** (triggers run, then refreshes list).  
   - i18n: `schedules.actions.runNow`, `toasts.schedules.runNowSuccess`, `toasts.schedules.runNowFailed` (en + fr).

3. **invoice_generation config on create**  
   When creating a **recurring** schedule and the selected definition type is **invoice_generation**:
   - The modal emits `schedule_type` (from the definition).  
   - The parent builds `config` as: `document_type: 'invoice'`, `title` (event title), `language: 'en'`, and a minimal **data** object (invoiceNumber, invoiceDate, dueDate, status, currency, items, subtotal, total, etc.) so the backend can generate a document.  
   - User must set a **recurrence** (cron) in the modal; for 2‑minute testing use e.g. `0 */2 * * *` (5‑field; backend accepts 5- or 6‑field).

## Optional Next Steps

- **Cron preset:** Add “Every 2 minutes (testing)” in the recurrence UI when type is `invoice_generation`.  
- **Richer config:** Let user pick a lease/invoice and prefill `related_entity` and full invoice `data` from API (see `docs/archive/SCHEDULED_INVOICE_GENERATION_API.md`).  
- **Execution history:** Show execution status and document IDs in schedule history view.

## Quick Test (After Merge)

1. Create a schedule with type `invoice_generation`, cron `0 */2 * * * *`, and a minimal `config` (e.g. single `data` with one invoice).  
2. Save, then call **Run now** and confirm a document is generated.  
3. Check **Documents** list (or `/documents`) for the new invoice.
