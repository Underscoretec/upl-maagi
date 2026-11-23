# Property Management SaaS Architecture
## DDD + Event-Driven Architecture + NATS JetStream + Temporal + Traefik

### Status
Proposed

### Overview

This architecture combines:

- Domain-Driven Design (DDD)
- Event-Driven Architecture (EDA)
- NATS JetStream for durable messaging
- Temporal for workflow orchestration
- PostgreSQL for persistence
- Traefik as reverse proxy
- Docker Compose on Hetzner

## Infrastructure

### Server 1 (Application)

- Traefik
- Vue Frontend
- Go API
- NATS + JetStream
- Temporal Server
- Temporal UI
- Workflow Workers

### Server 2 (Database)

- PostgreSQL
- Backups
- Monitoring

Databases:

- app_db
- temporal_db

## High-Level Architecture

Internet
    |
 Traefik
    |
+---+-------------------+
|       |               |
Vue    API        Temporal UI
        |
   Application Layer
        |
      Domain
        |
  Domain Events
        |
 NATS JetStream
        |
+-------+--------+-------+
|       |        |       |
Payments Leasing Owners Maintenance
        |
     Temporal
        |
     Workers
        |
    PostgreSQL

## DDD Responsibilities

Bounded Contexts:

- Payments
- Leasing
- Owners
- Maintenance
- Accounting

Business rules remain inside domain services and aggregates.

## NATS JetStream Responsibilities

JetStream is the platform event backbone.

### Domain Events

- PaymentReceived
- LeaseSigned
- LeaseRenewed
- MaintenanceRequested
- OwnerDisbursementCreated

### Benefits of JetStream

- Durable consumers
- Message replay
- At-least-once delivery
- Event retention
- Consumer acknowledgements
- Dead-letter patterns
- Easier recovery from outages

### Recommended Streams

events.payments
events.leasing
events.maintenance
events.owners
events.accounting

## Temporal Responsibilities

Temporal does NOT replace NATS.

Temporal handles:

- Long-running workflows
- Human approvals
- Delays and timers
- Retries
- Compensation logic
- Workflow visibility
- Durable execution

Temporal should not contain business rules.

## Integration Pattern

Domain Event
    |
    v
NATS JetStream
    |
Workflow Starter Consumer
    |
    v
Temporal Workflow
    |
Activity
    |
Application Service
    |
Domain Model

## PMS Workflows That Benefit From Temporal

### Owner Disbursements

Payment Received
→ Hold Period
→ Create Disbursement
→ Generate Statement
→ Notify Owner

Benefits:

- Automatic retries
- Audit trail
- No scheduler tables
- No polling jobs

### Prospect-to-Renter

Prospect Created
→ Application
→ Screening
→ Lease Signing
→ Lease Creation

Benefits:

- Weeks-long workflows
- Reminder support
- Approval steps
- Full visibility

### Maintenance

Request Created
→ Assign Contractor
→ Await Acceptance
→ Track Progress
→ Completion Review

Benefits:

- SLA monitoring
- Escalations
- Human interaction support

### Move-Outs

Lease End
→ Inspection
→ Damage Assessment
→ Deposit Calculation
→ Refund

Benefits:

- Durable multi-step process
- Regulatory auditability

## Production Deployment

### Temporal

Avoid the deprecated auto-setup image in production.

Use:

- Temporal Server
- Temporal UI
- Temporal Admin Tools
- Explicit schema management
- PostgreSQL backend

### Traefik

Public:

- app.company.com
- api.company.com
- temporal.company.com

Internal only:

- temporal:7233

Temporal gRPC should never be exposed publicly.

## Scaling Strategy

Initial:

- Single worker service
- payments queue
- leasing queue
- maintenance queue

Future:

- worker-payments
- worker-leasing
- worker-maintenance
- worker-notifications

## Strategic Benefits for a PMS

### NATS JetStream

Provides reliable event delivery and replay for:

- Rent collection
- Owner disbursements
- Lease lifecycle events
- Maintenance workflows

### Temporal

Eliminates:

- Scheduler tables
- Retry tables
- Polling services
- Workflow state tables

Provides:

- Durable workflows
- Human approvals
- Delays and timers
- Operational visibility

### Combined Result

DDD provides business boundaries.

JetStream provides reliable event distribution.

Temporal provides workflow orchestration.

Together they support a scalable, cost-effective property management platform running entirely on a self-hosted two-server Hetzner footprint.
