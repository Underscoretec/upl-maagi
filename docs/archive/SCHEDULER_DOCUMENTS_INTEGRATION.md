# Scheduler ↔ Documents Integration

This change wires the recurring scheduler to generate Documents (Invoice, Lease, etc.) directly using the Documents module instead of the legacy Invoice module.

## What Changed
- Added a pluggable action handler mechanism in the scheduler executor (`internal/shared/infrastructure/scheduler/schedule_executor.go`).
- Implemented a Documents-aware action handler at `internal/modules/documents/integration/scheduler_action_handler.go`.
- Registered the handler in `cmd/api/bootstrap/modules/scheduling.go` for the schedule type `invoice_generation`, mapping it to `documents` `DocumentType=invoice`.

## How It Works
When a recurring schedule triggers (via cron):
- The executor looks up a registered action handler for the schedule type.
- If found, it invokes the handler to generate documents using `DocumentGenerationService`.
- Execution progress (items processed/success/failed) is recorded, and the schedule run stats are updated.
- An event is still published for backward compatibility.

## Schedule Config Shape
Provide the schedule `config` with one of the following shapes:

Single document example:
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

Batch generation example:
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

Notes:
- `template_id` is optional; if omitted, the default template for the `document_type` is used by the Documents module.
- `language` defaults to `en`.
- `title` defaults to the schedule name; a date suffix is appended.

## Extending to Other Document Types
To map other schedule types to the Documents module, register additional handlers in `SchedulingModule.Startup`:

```go
defaultType := docDomain.TypeLease
handler := docIntegration.NewDocumentScheduleActionHandler(svc, app.Logger, &defaultType)
m.executor.RegisterActionHandler("lease_generation", handler)
```

## Rollback
- Remove the handler registration lines from `scheduling.go`.
- The executor will fall back to event-only behavior.
