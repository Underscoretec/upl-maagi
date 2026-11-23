# Event Publishing Audit — Current State

**Date:** 2026-03-17
**Status:** Current architecture snapshot

## Overview

MAAGI has a transactional outbox pattern that is **active and operational** (the background processor polls `messaging.event_outbox` continuously). However, several modules **bypass the outbox** and publish directly to JetStream via `eventBus.Publish()`, losing transactional guarantees. This document catalogues which modules use the outbox vs which bypass it, and identifies a Core NATS workaround added for WebSocket delivery.

## Event Flow Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  CORRECT PATH (Outbox Pattern)                              │
│                                                             │
│  Service → DB Transaction {                                 │
│    1. Save domain entity                                    │
│    2. outboxStore.SaveEvent(ctx, tx, event)  ← same TX     │
│  }                                                          │
│  → PG LISTEN/NOTIFY trigger fires                           │
│  → OutboxProcessor.processEvent()                           │
│  → eventBus.Publish() {                                     │
│      1. js.Publish() → JetStream (persistent delivery)      │
│      2. conn.Publish() → Core NATS (WebSocket hub delivery) │
│  }                                                          │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  BYPASS PATH (Direct JetStream)                             │
│                                                             │
│  Service → eventBus.Publish(ctx, event)                     │
│  → js.Publish() → JetStream + conn.Publish() → Core NATS   │
│  ⚠ NOT transactional — event may publish even if DB         │
│    transaction rolls back, or may be lost if publish fails   │
└─────────────────────────────────────────────────────────────┘
```

### Dual Publish in NATSEventBus (2026-03-17)

**File:** `internal/shared/infrastructure/events/nats_event_bus.go`

`NATSEventBus.Publish()` now performs a **dual publish** for every event:

1. **JetStream** (`js.Publish`) — persistent, at-least-once delivery for consumers
2. **Core NATS** (`conn.Publish`) — fire-and-forget for WebSocket hub delivery

This was added because JetStream `js.Publish()` does **not** reliably deliver messages to Core NATS subscribers. The WebSocket hub subscribes via Core NATS (`natsConn.Subscribe`), so it needs the direct Core NATS publish. The Core NATS publish failure is non-fatal (logged as warning).

## Outbox Pattern — Active Infrastructure

The outbox is fully operational:

| Component | File | Status |
|-----------|------|--------|
| `OutboxStore` | `internal/shared/infrastructure/messaging/outbox/store.go` | **Active** — `SaveEvent()`, `ProcessEventsWithLock()` |
| `OutboxProcessor` | `internal/shared/infrastructure/messaging/outbox/processor.go` | **Active** — background worker polling every 1s (dev) |
| `OutboxListener` | `internal/shared/infrastructure/messaging/outbox/listener.go` | **Active** — PG LISTEN/NOTIFY for <100ms latency |
| DB table | `messaging.event_outbox` | **Applied** — `FOR UPDATE SKIP LOCKED` concurrency |
| Performance indexes | Migration `20251025000001` | **Applied** |
| Health endpoint | `/api/v1/health/outbox` | **Active** — unpublished/failed counts |

**Processor publish path:** `OutboxProcessor.processEvent()` (line 266) calls `p.eventBus.Publish(ctx, domainEvent)` → JetStream.

## Modules Using the Outbox (Correct)

These services save events transactionally via `outboxStore.SaveEvent(ctx, tx, event)`:

| Module | Services |
|--------|----------|
| **tenant** | `TenantService`, `OnboardingService`, `TenantEventPublisher` |
| **auth** | `RegistrationService` (also has direct `eventBus.Publish` — see below) |
| **user** | `UserService`, `UserProvisioningService`, `UserEventPublisher` |
| **financial** | `InvoiceService`, `TransactionService`, `LedgerService`, `WorkflowService`, `AgencyAccountService`, `OwnerAccountService`, `RenterAccountService`, `CommissionService`, `RecurringInvoiceGenerationService` |
| **rental** | `EventPublisher`, `OwnerEventPublisher`, `VettingWorkflowRepository`, `ProspectRepository`, `RenterActivationRepository`, **`PaymentService`** (migrated 2026-03-17) |
| **documents** | **`DocumentGenerationService`** (migrated 2026-03-17) — `document.generated`, `document.sent`, `document.archived` |
| **owner** | `CommissionService`, `PaymentBatchService`, `OwnerPortalService`, `FinancialIntegrationService`, `FinancialEventHandler`, `PaymentEventHandler`, `OwnerStatementService` |
| **tax** | `ConsolidatedTaxService`, `PropertyTaxAccountService`, `TaxReminderService` |
| **maintenance** | `EventPublisher` |
| **import** | `ImportJobRepository` |

## Modules Still Bypassing the Outbox (Direct JetStream)

These services still call `eventBus.Publish()` directly, **skipping the outbox**:

| Module | Service | Events | Risk |
|--------|---------|--------|------|
| **messaging** | `TemplateService` | template events | Non-critical |
| **messaging** | `AnnouncementService` | announcement events | Non-critical |
| **messaging** | `ConversationService` | conversation events | Non-critical |
| **reporting** | `KPITrackerService` | KPI count events | Non-critical (derived data) |
| **auth** | `RegistrationService` | user registered events | **Dual path** — also saves to outbox |

## Core NATS Direct Publishes

### Receipt Generation Notification — RESOLVED (2026-03-17)

The `ReceiptGeneratorAdapter` previously had a direct `natsConn.Publish("document.generated", data)` workaround because JetStream messages weren't reaching the WebSocket hub. This has been **removed**. The fix was twofold:

1. `DocumentGenerationService` migrated to the outbox pattern
2. `NATSEventBus.Publish()` now dual-publishes to both JetStream and Core NATS

Document events now flow: outbox → processor → eventBus → JetStream + Core NATS → WebSocket hub.

### WebSocket Client Relay

**File:** `internal/modules/realtime/hub/client.go:256`
**Subject:** `client.{topic}`

Intentional — client-to-client messages are ephemeral and don't need persistence or the outbox.

## WebSocket Hub — How Events Reach the Frontend

**File:** `internal/modules/realtime/hub/websocket_hub.go:297-326`

The hub subscribes to **Core NATS** using `h.natsConn.Subscribe()`:

```
property.>, listing.>, user.>, rental.>, maintenance.>,
financial.>, notification.>, document.>, shared.>, import.>,
kpi.>, health_metric.>, service_health.>, system_health.>,
health_check.>, health_dashboard.>, tenant.>, admin.>
```

Events reach the hub because JetStream's `js.Publish()` flows through the Core NATS transport layer. This works **only when the JetStream stream exists** for the published subject. If stream creation fails at startup, `js.Publish()` errors before the message enters the NATS transport, and no subscriber (Core NATS or JetStream) receives it.

## RLS Impact on Event Publishing

The RLS (Row-Level Security) introduction created a specific issue for background event processing:

- **HTTP requests:** `TenantContextMiddleware` wraps each request in a DB transaction with `SET LOCAL app.current_tenant_id`
- **Background goroutines** (like receipt generation): Use `context.Background()` with no RLS context → all DB queries return empty results
- **Fix applied:** `ReceiptGeneratorAdapter.setupRLSContext()` creates its own RLS-scoped transaction, mirroring the middleware

This RLS gap does **not** affect the outbox processor directly (it reads from `messaging.event_outbox` which is not RLS-protected), but it affects services that run in background goroutines and need to query tenant-scoped data before publishing events.

## Completed Actions (2026-03-17)

- **DocumentGenerationService** migrated to outbox pattern — `document.generated`, `document.sent`, `document.archived` events now saved transactionally
- **PaymentService** migrated to outbox pattern — `rental.payment.received` event saved in same transaction as payment record
- **ReceiptGeneratorAdapter** Core NATS workaround removed — no longer needed
- **NATSEventBus** dual-publishes to JetStream + Core NATS for WebSocket delivery
- **Document repository** switched to `database.GetDB(ctx, r.db)` for transaction participation

## Remaining Actions

### Priority 1: Migrate Remaining Bypass Services to Outbox

The messaging module (`TemplateService`, `AnnouncementService`, `ConversationService`) and `KPITrackerService` still bypass the outbox. These are non-critical but should be migrated for consistency.

### Priority 2: Investigate JetStream Stream Initialization

Determine why the `document-events` stream may fail to initialize. Check startup logs for stream creation errors. This was the root cause that required the dual-publish workaround in NATSEventBus.

## Related Documents

- `01-inbox-integration-plan.md` — Inbox (consumer) side integration
- `07-event-enhancement-plan.md` — Event system enhancement roadmap
- `docs/implementation/refactoring/outbox/` — Outbox pattern design docs
