# Workflow Engine Architecture (Go + Postgres + Containers + RLS)

## Overview

This document describes a production-ready architecture for a **multi-tenant configurable workflow system** designed for a SaaS platform (e.g., real estate management).

The stack includes:
- **Backend:** Go (Golang)
- **Database:** PostgreSQL (with JSONB + Row-Level Security)
- **Infrastructure:** Docker / Containers
- **Workflow Engine:** Custom lightweight engine
- **API Layer:** REST (or gRPC optional)

---

# 1. High-Level Architecture

```
Frontend (Vue.js)
        ↓
API Gateway / Backend (Go)
        ↓
----------------------------------
| Workflow Engine                |
| - State Machine               |
| - Step Handlers               |
| - Event Processor             |
----------------------------------
        ↓
PostgreSQL (RLS + JSONB)
        ↓
Async Workers (Payments, SMS, etc.)
```

---

# 2. Database Design (Postgres + RLS)

## Core Concepts

- **Workflow Template** → default system workflows
- **Agency Workflow** → tenant-specific configuration
- **Workflow Instance** → runtime execution
- **Events** → async triggers

## Key Tables

### agency_workflows
Stores workflow configuration per tenant

```sql
CREATE TABLE agency_workflows (
  id UUID PRIMARY KEY,
  agency_id UUID NOT NULL,
  workflow_type TEXT NOT NULL,
  version INT NOT NULL,
  config JSONB NOT NULL,
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT now()
);
```

---

### workflow_instances

```sql
CREATE TABLE workflow_instances (
  id UUID PRIMARY KEY,
  agency_id UUID NOT NULL,
  workflow_type TEXT NOT NULL,
  entity_id UUID NOT NULL,
  status TEXT NOT NULL,
  current_step TEXT,
  context JSONB DEFAULT '{}',
  created_at TIMESTAMP DEFAULT now(),
  updated_at TIMESTAMP DEFAULT now()
);
```

---

### Row-Level Security (RLS)

```sql
ALTER TABLE agency_workflows ENABLE ROW LEVEL SECURITY;

CREATE POLICY agency_isolation ON agency_workflows
USING (agency_id = current_setting('app.current_agency')::uuid);
```

### In Go (per request)

```sql
SET app.current_agency = 'agency-uuid';
```

---

# 3. Workflow Engine (Go)

## Core Components

### 1. Workflow Definition Loader
- Fetch JSON config from DB
- Cache per agency

### 2. State Machine
- Controls valid transitions
- Prevents invalid flows

### 3. Step Handlers
Each step maps to Go logic

```go
type StepHandler interface {
  Execute(ctx context.Context, instance *WorkflowInstance) error
}
```

---

### Example: Payment Step

```go
type PaymentStep struct{}

func (p *PaymentStep) Execute(ctx context.Context, instance *WorkflowInstance) error {
  // Trigger payment request
  emitEvent("payment.requested", instance)
  return nil
}
```

---

### 4. Workflow Executor

```go
func (e *Engine) RunNextStep(ctx context.Context, id string) error {
  instance := e.repo.GetInstance(id)
  config := e.repo.GetWorkflow(instance.AgencyID)

  next := getNextStep(config, instance.CurrentStep)

  handler := e.handlers[next.ID]
  if err := handler.Execute(ctx, instance); err != nil {
    return err
  }

  instance.CurrentStep = next.ID
  e.repo.Update(instance)

  return nil
}
```

---

# 4. API Design (Critical Section)

## Principles

- Stateless APIs
- Multi-tenant aware (agency_id)
- Workflow-driven endpoints
- Event-triggered actions

---

## 🔹 Workflow Management APIs

### Create / Update Workflow

```
POST /api/workflows
```

Payload:

```json
{
  "workflow_type": "rental",
  "version": 3,
  "config": {
    "steps": [
      {"id": "visit", "type": "task", "enabled": true, "order": 1},
      {"id": "application", "type": "form", "enabled": true, "order": 2},
      {"id": "payment", "type": "payment", "enabled": true, "order": 3}
    ],
    "rules": [
      {
        "id": "rule_1",
        "if": {"field": "payment_status", "op": "eq", "value": "paid"},
        "then": {"action": "allow_next_step"}
      }
    ],
    "events": [
      {
        "on": "payment.received",
        "actions": ["generate_receipt", "send_sms"]
      }
    ]
  }
}
```

---

### Get Active Workflow

```
GET /api/workflows/{type}
```

---

## 🔹 Workflow Execution APIs

### Start Workflow Instance

```
POST /api/workflow-instances
```

```json
{
  "workflow_type": "rental",
  "entity_id": "prospect-123"
}
```

---

### Advance Workflow

```
POST /api/workflow-instances/{id}/next
```

---

### Get Instance Status

```
GET /api/workflow-instances/{id}
```

---

## 🔹 Event APIs (Important for Async Flows)

### Emit Event

```
POST /api/events
```

```json
{
  "event_type": "payment.received",
  "agency_id": "agency-1",
  "entity_id": "prospect-123",
  "payload": {
    "amount": 500000,
    "method": "wave"
  }
}
```

---

# 5. JSON Workflow Structure (Detailed)

## 🔹 Top-Level Structure

```json
{
  "workflow_type": "rental",
  "version": 3,
  "steps": [],
  "rules": [],
  "events": []
}
```

---

## 🔹 Steps Definition

```json
{
  "id": "payment",
  "type": "payment",
  "enabled": true,
  "order": 3,
  "config": {
    "methods": ["wave", "orange_money", "mtn_momo"],
    "auto_confirm": true
  }
}
```

---

## 🔹 Rules Definition

```json
{
  "id": "rule_payment_required",
  "if": {
    "field": "payment_status",
    "op": "eq",
    "value": "paid"
  },
  "then": {
    "action": "allow_next_step"
  }
}
```

Supported operators:
- eq, neq
- gt, lt
- in

---

## 🔹 Events Definition

```json
{
  "on": "payment.received",
  "actions": [
    "generate_receipt",
    "send_sms",
    "advance_workflow"
  ]
}
```

---

# 6. Event-Driven Architecture (NATS Backbone)

## 🔹 Why NATS

- Lightweight and fast
- Easy to run in containers
- Supports pub/sub + queue groups
- Ideal for microservices and async workflows

---

## 🔹 Architecture

```
            +-------------------+
            |   Go API Server   |
            +-------------------+
                     |
                     | publish
                     ↓
              +-------------+
              |    NATS     |
              +-------------+
               /     |      \
              /      |       \
             ↓       ↓        ↓
     +---------+ +---------+ +---------+
     | Worker  | | Worker  | | Worker  |
     | Payments| | SMS     | | Emails  |
     +---------+ +---------+ +---------+
```

---

## 🔹 Event Format

```json
{
  "event_id": "uuid",
  "event_type": "payment.received",
  "agency_id": "agency-1",
  "entity_id": "prospect-123",
  "timestamp": "2026-03-20T10:00:00Z",
  "payload": {
    "amount": 500000,
    "method": "wave"
  }
}
```

---

## 🔹 NATS Subjects Convention

```
workflow.events.payment.received
workflow.events.application.submitted
workflow.events.delivery.completed
```

---

## 🔹 Publishing Event (Go)

```go
nc.Publish("workflow.events.payment.received", data)
```

---

## 🔹 Subscribing (Worker)

```go
nc.QueueSubscribe("workflow.events.*", "workers", func(msg *nats.Msg) {
  processEvent(msg.Data)
})
```

---

## 🔹 Event Processing Flow

1. API receives trigger (e.g. payment confirmation)
2. Publishes event to NATS
3. Workers consume event
4. Workflow engine evaluates rules
5. Actions executed (advance step, notify, etc.)

---

## 🔹 Idempotency (IMPORTANT)

- Store processed event IDs
- Prevent duplicate execution

---

## 🔹 Retry Strategy

- Use NATS JetStream for persistence
- Configure retries + backoff

---

# 7. Async Workers (Critical for Your Market)

## Responsibilities

- SMS parsing (Wave / Orange / MTN)
- Payment confirmation
- Notification dispatch

## Worker Loop

```go
for {
  events := fetchEvents()
  for _, e := range events {
    process(e)
  }
}
```

--- (Critical for Your Market)

## Responsibilities

- SMS parsing (Wave / Orange / MTN)
- Payment confirmation
- Notification dispatch

## Worker Loop

```go
for {
  events := fetchEvents()
  for _, e := range events {
    process(e)
  }
}
```

---

# 6. Container Architecture

## Docker Services

```
- api (Go backend)
- db (Postgres)
- worker (async processing)
- frontend (Vue)
- reverse proxy (Traefik/Nginx)
```

---

## Example docker-compose (simplified)

```yaml
version: '3.8'
services:
  api:
    build: ./api
    ports:
      - "8080:8080"

  db:
    image: postgres:15

  worker:
    build: ./worker

  frontend:
    build: ./frontend
```

---

# 7. Security & Multi-Tenancy

- Use RLS for strict isolation
- Pass `agency_id` via JWT
- Set DB session variable per request

---

# 8. Future Enhancements

- Add message queue (NATS / Kafka)
- Add retry & dead-letter queues
- Add audit dashboards
- Add AI-driven workflow optimization

---

# Final Insight

This architecture gives you:

- Flexibility (configurable workflows)
- Control (state machine enforcement)
- Scalability (event-driven + workers)
- Multi-tenancy (RLS)

It is intentionally **simple but extensible**, allowing you to evolve into a full workflow platform without early over-engineering.

