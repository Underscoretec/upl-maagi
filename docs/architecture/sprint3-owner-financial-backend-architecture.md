# Sprint 3: Owner Financial Workflows - Backend Architecture

**Version:** 1.0
**Date:** 2025-10-20
**Status:** Planning
**Author:** Claude Code

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Strategy](#architecture-strategy)
3. [Protocol Buffer Definitions (gRPC)](#protocol-buffer-definitions-grpc)
4. [Domain Events (NATS JetStream)](#domain-events-nats-jetstream)
5. [DDD Service Layer](#ddd-service-layer)
6. [gRPC Service Bridge](#grpc-service-bridge)
7. [HTTP/REST API Layer](#httprest-api-layer)
8. [Event Subscribers](#event-subscribers)
9. [Complete Architecture Flow](#complete-architecture-flow)
10. [Implementation Plan](#implementation-plan)
11. [Technology Stack](#technology-stack)
12. [Existing Infrastructure Analysis](#existing-infrastructure-analysis)

---

## Overview

This document outlines the backend architecture for Sprint 3's Owner Financial Workflows feature, leveraging MAAGI's existing **gRPC + NATS JetStream** event-driven architecture.

### Core Features to Implement

1. **Payment Wave Scheduling** - Bi-monthly payment processing (11th & 20th)
2. **Statement Generation** - Automated monthly statement creation
3. **Transfer Order Management** - Bank transfer file generation
4. **Bulk Operations** - Process multiple owners simultaneously
5. **Event-Driven Integration** - Cross-module communication via NATS

### Architecture Goals

- **Scalability**: Handle bulk operations efficiently
- **Loose Coupling**: Event-driven design for module independence
- **Performance**: gRPC streaming for real-time progress updates
- **Flexibility**: Support both REST (frontend) and gRPC (internal) APIs
- **Observability**: Comprehensive event logging and audit trails
- **Resilience**: Async processing with retry mechanisms

---

## Architecture Strategy

### Hybrid REST + gRPC + NATS Event-Driven

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (Vue.js)                         │
│                                                               │
│  Components: OwnerListTable, PaymentWaveCalendar,           │
│             StatementGenerator, TransferOrderCreator        │
│                                                               │
│  State: Pinia Store (ownerFinancialStore)                   │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      │ HTTP/REST API
                      │ (JSON)
                      ▼
┌─────────────────────────────────────────────────────────────┐
│              Gin HTTP Handlers                               │
│  Endpoints:                                                  │
│  - GET  /api/v1/owners/payment-waves                        │
│  - POST /api/v1/payment-waves/process                       │
│  - POST /api/v1/statements/generate                         │
│  - POST /api/v1/transfer-orders/create                      │
└───────────┬──────────────────────┬──────────────────────────┘
            │                      │
            │ Option A:            │ Option B:
            │ Direct Call          │ Internal gRPC Call
            │                      │
            ▼                      ▼
┌──────────────────────┐    ┌────────────────────────────┐
│  Application         │    │  gRPC Services             │
│  Services (DDD)      │◄───│                            │
│                      │    │  - PaymentWaveService      │
│  - PaymentScheduling │    │  - StatementService        │
│  - StatementGen      │    │  - TransferOrderService    │
│  - TransferOrder     │    │                            │
└──────┬───────────────┘    └────────────────────────────┘
       │
       │ Publishes Domain Events
       │
       ▼
┌─────────────────────────────────────────────────────────────┐
│              NATS JetStream (Event Bus)                      │
│                                                               │
│  Subjects:                                                    │
│  - financial.payment-wave.scheduled                           │
│  - financial.payment-wave.processing-started                  │
│  - financial.payment-wave.completed                           │
│  - financial.statement.generated                              │
│  - financial.statement.bulk-generated                         │
│  - financial.transfer-order.created                           │
│  - financial.transfer-order.approved                          │
│  - financial.transfer-order.processed                         │
└────────┬──────────────────┬──────────────────┬───────────────┘
         │                  │                  │
         ▼                  ▼                  ▼
┌──────────────────┐ ┌──────────────┐ ┌──────────────────┐
│ Notification     │ │ Audit        │ │ Reporting        │
│ Module           │ │ Module       │ │ Module           │
│                  │ │              │ │                  │
│ - Email Owner    │ │ - Log Events │ │ - Generate Stats │
│ - WhatsApp       │ │ - Compliance │ │ - Analytics      │
│ - SMS Alerts     │ │ - Trace      │ │ - Dashboard      │
└──────────────────┘ └──────────────┘ └──────────────────┘
```

---

## Protocol Buffer Definitions (gRPC)

### File Structure

```
proto/
├── financial/
│   └── v1/
│       ├── payment_wave_service.proto
│       ├── statement_service.proto
│       ├── transfer_order_service.proto
│       └── models.proto
├── common/
│   └── v1/
│       ├── pagination.proto
│       └── money.proto
```

### payment_wave_service.proto

```protobuf
syntax = "proto3";

package financial.v1;

import "google/protobuf/timestamp.proto";
import "common/v1/pagination.proto";
import "common/v1/money.proto";

option go_package = "maagi/internal/grpc/generated/proto/financial/v1;financialv1";

// Payment Wave Service
service PaymentWaveService {
  // Get payment wave schedule for a specific month
  rpc GetPaymentWaveSchedule(GetPaymentWaveScheduleRequest)
      returns (PaymentWaveScheduleResponse);

  // Process a payment wave (streaming progress)
  rpc ProcessPaymentWave(ProcessPaymentWaveRequest)
      returns (stream PaymentWaveProgress);

  // Get status of a specific payment wave
  rpc GetWaveStatus(GetWaveStatusRequest)
      returns (WaveStatusResponse);

  // Get payment batch details
  rpc GetPaymentBatch(GetPaymentBatchRequest)
      returns (PaymentBatch);

  // List payment batches
  rpc ListPaymentBatches(ListPaymentBatchesRequest)
      returns (ListPaymentBatchesResponse);
}

// Request Messages

message GetPaymentWaveScheduleRequest {
  int32 month = 1;           // 1-12
  int32 year = 2;            // e.g., 2025
  string tenant_id = 3;      // UUID
}

message ProcessPaymentWaveRequest {
  int32 wave_number = 1;               // 1 or 2 (11th or 20th)
  int32 month = 2;
  int32 year = 3;
  string tenant_id = 4;
  repeated string owner_ids = 5;       // Optional - specific owners
  bool generate_statements = 6;        // Auto-generate statements
  bool create_transfer_orders = 7;     // Auto-create transfer orders
  string initiated_by = 8;             // User ID
}

message GetWaveStatusRequest {
  string batch_id = 1;                 // UUID
  string tenant_id = 2;
}

message GetPaymentBatchRequest {
  string batch_id = 1;
  string tenant_id = 2;
}

message ListPaymentBatchesRequest {
  string tenant_id = 1;
  int32 month = 2;                     // Optional filter
  int32 year = 3;                      // Optional filter
  common.v1.PaginationRequest pagination = 4;
}

// Response Messages

message PaymentWaveScheduleResponse {
  int32 month = 1;
  int32 year = 2;
  WaveSummary wave1 = 3;
  WaveSummary wave2 = 4;
}

message WaveSummary {
  int32 wave_number = 1;                      // 1 or 2
  google.protobuf.Timestamp scheduled_date = 2;
  int32 owner_count = 3;
  common.v1.Money total_amount = 4;           // Using Money type
  string status = 5;                          // pending, processing, completed, issues
  int32 processed_count = 6;
  int32 pending_count = 7;
  repeated OwnerPaymentSummary owners = 8;    // Owner details
}

message OwnerPaymentSummary {
  string owner_id = 1;
  string owner_name = 2;
  common.v1.Money net_payment = 3;
  int32 property_count = 4;
  string payment_status = 5;
}

message PaymentWaveProgress {
  string stage = 1;              // review, statements, transfers, approval, processing, complete
  int32 current = 2;
  int32 total = 3;
  int32 percentage = 4;
  string message = 5;
  repeated string errors = 6;
  google.protobuf.Timestamp timestamp = 7;
}

message WaveStatusResponse {
  string batch_id = 1;
  int32 wave_number = 2;
  string status = 3;
  int32 total_owners = 4;
  int32 processed_owners = 5;
  int32 failed_owners = 6;
  common.v1.Money total_amount = 7;
  google.protobuf.Timestamp scheduled_date = 8;
  google.protobuf.Timestamp started_at = 9;
  google.protobuf.Timestamp completed_at = 10;
  int64 duration_ms = 11;
}

message PaymentBatch {
  string id = 1;
  string tenant_id = 2;
  int32 wave_number = 3;
  int32 month = 4;
  int32 year = 5;
  google.protobuf.Timestamp scheduled_date = 6;
  repeated string owner_ids = 7;
  common.v1.Money total_amount = 8;
  int32 payment_count = 9;
  string status = 10;
  google.protobuf.Timestamp created_at = 11;
  string created_by = 12;
  google.protobuf.Timestamp processed_at = 13;
  string processed_by = 14;
}

message ListPaymentBatchesResponse {
  repeated PaymentBatch batches = 1;
  common.v1.PaginationResponse pagination = 2;
}
```

### statement_service.proto

```protobuf
syntax = "proto3";

package financial.v1;

import "google/protobuf/timestamp.proto";
import "common/v1/money.proto";

option go_package = "maagi/internal/grpc/generated/proto/financial/v1;financialv1";

service StatementService {
  // Generate statements for owners (streaming progress)
  rpc GenerateStatements(GenerateStatementsRequest)
      returns (stream StatementGenerationProgress);

  // Get a specific statement
  rpc GetStatement(GetStatementRequest)
      returns (Statement);

  // List statements for an owner
  rpc ListStatements(ListStatementsRequest)
      returns (ListStatementsResponse);

  // Send statement via email/WhatsApp
  rpc SendStatement(SendStatementRequest)
      returns (SendStatementResponse);
}

message GenerateStatementsRequest {
  string tenant_id = 1;
  repeated string owner_ids = 2;
  string period = 3;                           // current-month, last-month, last-3-months, custom
  google.protobuf.Timestamp start_date = 4;    // For custom period
  google.protobuf.Timestamp end_date = 5;
  string format = 6;                           // pdf, excel, csv
  repeated string includes = 7;                // payment-history, expense-breakdown, property-details
  repeated string delivery_methods = 8;        // download, email, whatsapp
  string generated_by = 9;                     // User ID
}

message StatementGenerationProgress {
  int32 current = 1;
  int32 total = 2;
  int32 percentage = 3;
  string current_owner_id = 4;
  string current_owner_name = 5;
  repeated GeneratedStatement completed = 6;
  repeated StatementError errors = 7;
  google.protobuf.Timestamp timestamp = 8;
}

message GeneratedStatement {
  string id = 1;
  string owner_id = 2;
  string owner_name = 3;
  string file_url = 4;
  string format = 5;
  int64 file_size = 6;
  google.protobuf.Timestamp generated_at = 7;
}

message StatementError {
  string owner_id = 1;
  string owner_name = 2;
  string error_message = 3;
}

message GetStatementRequest {
  string statement_id = 1;
  string tenant_id = 2;
}

message Statement {
  string id = 1;
  string owner_id = 2;
  string owner_name = 3;
  int32 month = 4;
  int32 year = 5;
  common.v1.Money rent_collected = 6;
  common.v1.Money total_expenses = 7;
  common.v1.Money commission = 8;
  common.v1.Money net_payment = 9;
  string file_url = 10;
  string format = 11;
  string status = 12;                         // generated, sent, viewed
  google.protobuf.Timestamp generated_at = 13;
  string generated_by = 14;
  google.protobuf.Timestamp sent_at = 15;
  google.protobuf.Timestamp viewed_at = 16;
}

message ListStatementsRequest {
  string tenant_id = 1;
  string owner_id = 2;
  int32 year = 3;                             // Optional filter
  string status = 4;                          // Optional filter
}

message ListStatementsResponse {
  repeated Statement statements = 1;
  int32 total_count = 2;
}

message SendStatementRequest {
  string statement_id = 1;
  string tenant_id = 2;
  repeated string delivery_methods = 3;       // email, whatsapp, sms
  string custom_message = 4;                  // Optional
}

message SendStatementResponse {
  bool success = 1;
  repeated DeliveryResult results = 2;
}

message DeliveryResult {
  string method = 1;
  bool success = 2;
  string message = 3;
  google.protobuf.Timestamp sent_at = 4;
}
```

### transfer_order_service.proto

```protobuf
syntax = "proto3";

package financial.v1;

import "google/protobuf/timestamp.proto";
import "common/v1/money.proto";

option go_package = "maagi/internal/grpc/generated/proto/financial/v1;financialv1";

service TransferOrderService {
  // Create transfer orders (streaming progress)
  rpc CreateTransferOrders(CreateTransferOrdersRequest)
      returns (stream TransferOrderProgress);

  // Get transfer order details
  rpc GetTransferOrder(GetTransferOrderRequest)
      returns (TransferOrder);

  // Approve transfer order
  rpc ApproveTransferOrder(ApproveTransferOrderRequest)
      returns (TransferOrder);

  // Process transfer order (execute bank transfers)
  rpc ProcessTransferOrder(ProcessTransferOrderRequest)
      returns (stream TransferProcessProgress);

  // List transfer orders
  rpc ListTransferOrders(ListTransferOrdersRequest)
      returns (ListTransferOrdersResponse);
}

message CreateTransferOrdersRequest {
  string tenant_id = 1;
  repeated string owner_ids = 2;
  string grouping_method = 3;                 // by-bank, single
  repeated string export_formats = 4;         // csv, pdf
  bool requires_approval = 5;
  int32 wave_number = 6;
  int32 month = 7;
  int32 year = 8;
  string created_by = 9;
}

message TransferOrderProgress {
  string stage = 1;                           // grouping, generating, complete
  int32 current = 2;
  int32 total = 3;
  int32 percentage = 4;
  repeated TransferOrder completed = 5;
  repeated string errors = 6;
}

message GetTransferOrderRequest {
  string order_id = 1;
  string tenant_id = 2;
}

message TransferOrder {
  string id = 1;
  string batch_id = 2;
  string tenant_id = 3;
  string bank_name = 4;
  string bank_code = 5;                       // Bank identifier
  repeated OwnerTransfer owner_transfers = 6;
  common.v1.Money total_amount = 7;
  int32 transfer_count = 8;
  string status = 9;                          // pending_approval, approved, processing, completed, failed
  map<string, string> file_urls = 10;         // format -> url (csv, pdf)
  google.protobuf.Timestamp created_at = 11;
  string created_by = 12;
  google.protobuf.Timestamp approved_at = 13;
  string approved_by = 14;
  google.protobuf.Timestamp processed_at = 15;
  string processed_by = 16;
}

message OwnerTransfer {
  string owner_id = 1;
  string owner_name = 2;
  string account_number = 3;
  string account_name = 4;
  common.v1.Money amount = 5;
  string reference = 6;
}

message ApproveTransferOrderRequest {
  string order_id = 1;
  string tenant_id = 2;
  string approved_by = 3;
  string approval_notes = 4;
}

message ProcessTransferOrderRequest {
  string order_id = 1;
  string tenant_id = 2;
  string processed_by = 3;
}

message TransferProcessProgress {
  int32 current = 1;
  int32 total = 2;
  int32 percentage = 3;
  int32 success_count = 4;
  int32 failed_count = 5;
  repeated TransferResult results = 6;
}

message TransferResult {
  string owner_id = 1;
  string owner_name = 2;
  bool success = 3;
  string message = 4;
  string transaction_reference = 5;
}

message ListTransferOrdersRequest {
  string tenant_id = 1;
  string batch_id = 2;                        // Optional filter
  string status = 3;                          // Optional filter
  int32 month = 4;
  int32 year = 5;
}

message ListTransferOrdersResponse {
  repeated TransferOrder orders = 1;
  int32 total_count = 2;
  common.v1.Money total_amount = 3;
}
```

---

## Domain Events (NATS JetStream)

### Event Definitions

**Location:** `internal/modules/financial/domain/events.go`

```go
package domain

import (
    "time"
    "github.com/google/uuid"
)

// ============================================================================
// Payment Wave Events
// ============================================================================

type PaymentWaveScheduledEvent struct {
    EventID       uuid.UUID `json:"event_id"`
    AggregateID   uuid.UUID `json:"aggregate_id"` // PaymentBatchID
    TenantID      uuid.UUID `json:"tenant_id"`
    WaveNumber    int       `json:"wave_number"` // 1 or 2
    ScheduledDate time.Time `json:"scheduled_date"`
    OwnerCount    int       `json:"owner_count"`
    TotalAmount   int64     `json:"total_amount"` // Minor currency units
    OccurredAt    time.Time `json:"occurred_at"`
}

func (e PaymentWaveScheduledEvent) EventType() string {
    return "PaymentWaveScheduled"
}

func (e PaymentWaveScheduledEvent) AggregateType() string {
    return "PaymentBatch"
}

type PaymentWaveProcessingStartedEvent struct {
    EventID     uuid.UUID   `json:"event_id"`
    BatchID     uuid.UUID   `json:"batch_id"`
    TenantID    uuid.UUID   `json:"tenant_id"`
    WaveNumber  int         `json:"wave_number"`
    OwnerIDs    []uuid.UUID `json:"owner_ids"`
    StartedBy   uuid.UUID   `json:"started_by"` // UserID
    OccurredAt  time.Time   `json:"occurred_at"`
}

func (e PaymentWaveProcessingStartedEvent) EventType() string {
    return "PaymentWaveProcessingStarted"
}

type PaymentWaveCompletedEvent struct {
    EventID         uuid.UUID `json:"event_id"`
    BatchID         uuid.UUID `json:"batch_id"`
    TenantID        uuid.UUID `json:"tenant_id"`
    WaveNumber      int       `json:"wave_number"`
    ProcessedCount  int       `json:"processed_count"`
    FailedCount     int       `json:"failed_count"`
    TotalAmount     int64     `json:"total_amount"`
    CompletedAt     time.Time `json:"completed_at"`
    Duration        int64     `json:"duration_ms"`
}

func (e PaymentWaveCompletedEvent) EventType() string {
    return "PaymentWaveCompleted"
}

// ============================================================================
// Statement Events
// ============================================================================

type StatementGeneratedEvent struct {
    EventID       uuid.UUID `json:"event_id"`
    StatementID   uuid.UUID `json:"statement_id"`
    OwnerID       uuid.UUID `json:"owner_id"`
    OwnerName     string    `json:"owner_name"`
    TenantID      uuid.UUID `json:"tenant_id"`
    Month         int       `json:"month"`
    Year          int       `json:"year"`
    FileURL       string    `json:"file_url"`
    Format        string    `json:"format"` // pdf, excel, csv
    FileSize      int64     `json:"file_size"`
    GeneratedBy   uuid.UUID `json:"generated_by"`
    OccurredAt    time.Time `json:"occurred_at"`
}

func (e StatementGeneratedEvent) EventType() string {
    return "StatementGenerated"
}

type StatementsGeneratedBulkEvent struct {
    EventID       uuid.UUID   `json:"event_id"`
    TenantID      uuid.UUID   `json:"tenant_id"`
    StatementIDs  []uuid.UUID `json:"statement_ids"`
    OwnerCount    int         `json:"owner_count"`
    SuccessCount  int         `json:"success_count"`
    FailedCount   int         `json:"failed_count"`
    GeneratedBy   uuid.UUID   `json:"generated_by"`
    OccurredAt    time.Time   `json:"occurred_at"`
}

func (e StatementsGeneratedBulkEvent) EventType() string {
    return "StatementsGeneratedBulk"
}

type StatementSentEvent struct {
    EventID       uuid.UUID `json:"event_id"`
    StatementID   uuid.UUID `json:"statement_id"`
    OwnerID       uuid.UUID `json:"owner_id"`
    TenantID      uuid.UUID `json:"tenant_id"`
    DeliveryMethod string   `json:"delivery_method"` // email, whatsapp, sms
    SentTo        string    `json:"sent_to"` // email address or phone number
    Success       bool      `json:"success"`
    ErrorMessage  string    `json:"error_message,omitempty"`
    OccurredAt    time.Time `json:"occurred_at"`
}

func (e StatementSentEvent) EventType() string {
    return "StatementSent"
}

// ============================================================================
// Transfer Order Events
// ============================================================================

type TransferOrderCreatedEvent struct {
    EventID       uuid.UUID   `json:"event_id"`
    OrderID       uuid.UUID   `json:"order_id"`
    BatchID       uuid.UUID   `json:"batch_id"`
    TenantID      uuid.UUID   `json:"tenant_id"`
    BankName      string      `json:"bank_name"`
    BankCode      string      `json:"bank_code"`
    OwnerIDs      []uuid.UUID `json:"owner_ids"`
    TotalAmount   int64       `json:"total_amount"`
    TransferCount int         `json:"transfer_count"`
    CreatedBy     uuid.UUID   `json:"created_by"`
    OccurredAt    time.Time   `json:"occurred_at"`
}

func (e TransferOrderCreatedEvent) EventType() string {
    return "TransferOrderCreated"
}

type TransferOrderApprovedEvent struct {
    EventID       uuid.UUID `json:"event_id"`
    OrderID       uuid.UUID `json:"order_id"`
    TenantID      uuid.UUID `json:"tenant_id"`
    ApprovedBy    uuid.UUID `json:"approved_by"`
    ApprovalNotes string    `json:"approval_notes,omitempty"`
    OccurredAt    time.Time `json:"occurred_at"`
}

func (e TransferOrderApprovedEvent) EventType() string {
    return "TransferOrderApproved"
}

type TransferOrderProcessedEvent struct {
    EventID      uuid.UUID `json:"event_id"`
    OrderID      uuid.UUID `json:"order_id"`
    TenantID     uuid.UUID `json:"tenant_id"`
    SuccessCount int       `json:"success_count"`
    FailedCount  int       `json:"failed_count"`
    TotalAmount  int64     `json:"total_amount"`
    ProcessedBy  uuid.UUID `json:"processed_by"`
    OccurredAt   time.Time `json:"occurred_at"`
}

func (e TransferOrderProcessedEvent) EventType() string {
    return "TransferOrderProcessed"
}

type TransferOrderFailedEvent struct {
    EventID      uuid.UUID `json:"event_id"`
    OrderID      uuid.UUID `json:"order_id"`
    TenantID     uuid.UUID `json:"tenant_id"`
    ErrorMessage string    `json:"error_message"`
    FailedAt     time.Time `json:"failed_at"`
}

func (e TransferOrderFailedEvent) EventType() string {
    return "TransferOrderFailed"
}
```

### NATS Subject Structure

```
financial.payment-wave.scheduled
financial.payment-wave.processing-started
financial.payment-wave.completed

financial.statement.generated
financial.statement.bulk-generated
financial.statement.sent

financial.transfer-order.created
financial.transfer-order.approved
financial.transfer-order.processed
financial.transfer-order.failed
```

### Event Publishing Configuration

**Location:** `configs/nats_streams.json`

```json
{
  "streams": [
    {
      "name": "FINANCIAL_EVENTS",
      "subjects": [
        "financial.payment-wave.*",
        "financial.statement.*",
        "financial.transfer-order.*"
      ],
      "retention": "limits",
      "max_age": 7776000000000000,
      "max_msgs": 1000000,
      "max_bytes": 1073741824,
      "storage": "file",
      "replicas": 1,
      "discard": "old"
    }
  ],
  "consumers": [
    {
      "stream_name": "FINANCIAL_EVENTS",
      "durable_name": "notification_service",
      "filter_subject": "financial.*",
      "deliver_policy": "all",
      "ack_policy": "explicit",
      "max_deliver": 3,
      "ack_wait": 30000000000
    },
    {
      "stream_name": "FINANCIAL_EVENTS",
      "durable_name": "audit_service",
      "filter_subject": "financial.*",
      "deliver_policy": "all",
      "ack_policy": "explicit"
    }
  ]
}
```

---

## DDD Service Layer

### Directory Structure

```
internal/modules/financial/
├── domain/
│   ├── payment_batch.go          # Aggregate root
│   ├── monthly_statement.go      # Aggregate root
│   ├── transfer_order.go         # Aggregate root
│   ├── events.go                 # Domain events
│   ├── repositories.go           # Repository interfaces
│   └── value_objects.go          # Money, Period, etc.
├── application/
│   └── services/
│       ├── payment_scheduling_service.go
│       ├── statement_generation_service.go
│       └── transfer_order_service.go
├── infrastructure/
│   ├── repositories/
│   │   ├── payment_batch_repository.go
│   │   ├── statement_repository.go
│   │   └── transfer_order_repository.go
│   └── external/
│       ├── pdf_generator.go      # Statement PDF generation
│       └── bank_file_generator.go # CSV generation for banks
└── interfaces/
    └── http/
        ├── payment_wave_handler.go
        ├── statement_handler.go
        └── transfer_order_handler.go
```

### PaymentSchedulingService Implementation Outline

**Location:** `internal/modules/financial/application/services/payment_scheduling_service.go`

```go
package services

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "maagi/internal/modules/financial/domain"
    "maagi/internal/shared/events"
    "maagi/pkg/logger"
)

type PaymentSchedulingService struct {
    paymentBatchRepo  domain.PaymentBatchRepository
    ownerRepo         domain.OwnerRepository
    financialSummaryRepo domain.FinancialSummaryRepository
    eventPublisher    events.Publisher
    logger            *logger.Logger
}

func NewPaymentSchedulingService(
    paymentBatchRepo domain.PaymentBatchRepository,
    ownerRepo domain.OwnerRepository,
    financialSummaryRepo domain.FinancialSummaryRepository,
    eventPublisher events.Publisher,
    logger *logger.Logger,
) *PaymentSchedulingService {
    return &PaymentSchedulingService{
        paymentBatchRepo:  paymentBatchRepo,
        ownerRepo:         ownerRepo,
        financialSummaryRepo: financialSummaryRepo,
        eventPublisher:    eventPublisher,
        logger:            logger,
    }
}

// GetPaymentWaveSchedule retrieves the bi-monthly payment schedule
func (s *PaymentSchedulingService) GetPaymentWaveSchedule(
    ctx context.Context,
    tenantID uuid.UUID,
    month, year int,
) (*domain.PaymentWaveSchedule, error) {
    // Implementation
}

// ProcessPaymentWave initiates payment wave processing
func (s *PaymentSchedulingService) ProcessPaymentWave(
    ctx context.Context,
    tenantID uuid.UUID,
    waveNumber int,
    month, year int,
    ownerIDs []uuid.UUID,
    options domain.ProcessingOptions,
) (*domain.PaymentBatch, <-chan domain.ProcessingProgress, error) {
    // Implementation with streaming progress
}

// Private helper methods
func (s *PaymentSchedulingService) calculateWaveTotal(owners []*domain.Owner) int64 {}
func (s *PaymentSchedulingService) buildWaveSummary(...) *domain.WaveSummary {}
func (s *PaymentSchedulingService) processWaveAsync(...) {}
```

---

## gRPC Service Bridge

### Directory Structure

```
internal/grpc/
├── services/
│   ├── payment_wave_grpc_service.go
│   ├── statement_grpc_service.go
│   └── transfer_order_grpc_service.go
├── bridge/
│   └── financial_bridge.go          # Converts between proto and domain
├── interceptors/
│   ├── auth_interceptor.go
│   └── logging_interceptor.go
└── server.go                         # gRPC server setup
```

### Payment Wave gRPC Service Implementation

**Location:** `internal/grpc/services/payment_wave_grpc_service.go`

```go
package services

import (
    "context"
    "io"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    "github.com/google/uuid"

    pb "maagi/internal/grpc/generated/proto/financial/v1"
    "maagi/internal/modules/financial/application/services"
    "maagi/internal/grpc/bridge"
)

type PaymentWaveGRPCService struct {
    pb.UnimplementedPaymentWaveServiceServer
    schedulingService *services.PaymentSchedulingService
    bridge            *bridge.FinancialBridge
}

func NewPaymentWaveGRPCService(
    schedulingService *services.PaymentSchedulingService,
    bridge *bridge.FinancialBridge,
) *PaymentWaveGRPCService {
    return &PaymentWaveGRPCService{
        schedulingService: schedulingService,
        bridge:            bridge,
    }
}

// GetPaymentWaveSchedule implements the gRPC method
func (s *PaymentWaveGRPCService) GetPaymentWaveSchedule(
    ctx context.Context,
    req *pb.GetPaymentWaveScheduleRequest,
) (*pb.PaymentWaveScheduleResponse, error) {
    // Validate and convert request
    tenantID, err := uuid.Parse(req.TenantId)
    if err != nil {
        return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
    }

    // Call domain service
    schedule, err := s.schedulingService.GetPaymentWaveSchedule(
        ctx,
        tenantID,
        int(req.Month),
        int(req.Year),
    )
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to get schedule: %v", err)
    }

    // Convert domain response to protobuf
    return s.bridge.ToPaymentWaveScheduleResponse(schedule), nil
}

// ProcessPaymentWave implements streaming gRPC method
func (s *PaymentWaveGRPCService) ProcessPaymentWave(
    req *pb.ProcessPaymentWaveRequest,
    stream pb.PaymentWaveService_ProcessPaymentWaveServer,
) error {
    ctx := stream.Context()

    // Convert and validate
    tenantID, err := uuid.Parse(req.TenantId)
    if err != nil {
        return status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
    }

    ownerIDs := make([]uuid.UUID, len(req.OwnerIds))
    for i, id := range req.OwnerIds {
        ownerIDs[i], err = uuid.Parse(id)
        if err != nil {
            return status.Errorf(codes.InvalidArgument, "invalid owner_id: %v", err)
        }
    }

    // Process wave
    _, progressChan, err := s.schedulingService.ProcessPaymentWave(
        ctx,
        tenantID,
        int(req.WaveNumber),
        int(req.Month),
        int(req.Year),
        ownerIDs,
        domain.ProcessingOptions{
            GenerateStatements:    req.GenerateStatements,
            CreateTransferOrders:  req.CreateTransferOrders,
        },
    )
    if err != nil {
        return status.Errorf(codes.Internal, "failed to process: %v", err)
    }

    // Stream progress updates
    for progress := range progressChan {
        pbProgress := s.bridge.ToPaymentWaveProgress(&progress)
        if err := stream.Send(pbProgress); err != nil {
            return status.Errorf(codes.Internal, "failed to send progress: %v", err)
        }
    }

    return nil
}
```

---

## HTTP/REST API Layer

### Route Registration

**Location:** `internal/api/routes/financial_routes.go`

```go
package routes

import (
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/financial/interfaces/http"
    "maagi/internal/api/middleware"
)

func RegisterFinancialRoutes(
    router *gin.RouterGroup,
    paymentWaveHandler *http.PaymentWaveHandler,
    statementHandler *http.StatementHandler,
    transferOrderHandler *http.TransferOrderHandler,
) {
    financial := router.Group("/financial")
    financial.Use(middleware.AuthRequired())
    financial.Use(middleware.TenantContext())

    // Payment Wave endpoints
    waves := financial.Group("/payment-waves")
    {
        waves.GET("/schedule", paymentWaveHandler.GetSchedule)
        waves.POST("/process", paymentWaveHandler.ProcessWave)
        waves.GET("/batches/:batchId", paymentWaveHandler.GetBatch)
        waves.GET("/batches", paymentWaveHandler.ListBatches)
    }

    // Statement endpoints
    statements := financial.Group("/statements")
    {
        statements.POST("/generate", statementHandler.GenerateStatements)
        statements.GET("/:statementId", statementHandler.GetStatement)
        statements.GET("/owner/:ownerId", statementHandler.ListForOwner)
        statements.POST("/:statementId/send", statementHandler.SendStatement)
    }

    // Transfer Order endpoints
    transfers := financial.Group("/transfer-orders")
    {
        transfers.POST("/create", transferOrderHandler.CreateOrders)
        transfers.GET("/:orderId", transferOrderHandler.GetOrder)
        transfers.POST("/:orderId/approve", transferOrderHandler.ApproveOrder)
        transfers.POST("/:orderId/process", transferOrderHandler.ProcessOrder)
        transfers.GET("", transferOrderHandler.ListOrders)
    }
}
```

### Payment Wave HTTP Handler

**Location:** `internal/modules/financial/interfaces/http/payment_wave_handler.go`

```go
package http

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "maagi/internal/modules/financial/application/services"
    pb "maagi/internal/grpc/generated/proto/financial/v1"
    "maagi/internal/grpc/client"
)

type PaymentWaveHandler struct {
    schedulingService *services.PaymentSchedulingService
    grpcClient        *client.PaymentWaveClient // Optional
}

// GET /api/v1/financial/payment-waves/schedule?month=10&year=2025
func (h *PaymentWaveHandler) GetSchedule(c *gin.Context) {
    tenantID := c.MustGet("tenant_id").(uuid.UUID)
    month, _ := strconv.Atoi(c.Query("month"))
    year, _ := strconv.Atoi(c.Query("year"))

    schedule, err := h.schedulingService.GetPaymentWaveSchedule(
        c.Request.Context(),
        tenantID,
        month,
        year,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, schedule)
}

// POST /api/v1/financial/payment-waves/process
func (h *PaymentWaveHandler) ProcessWave(c *gin.Context) {
    var req ProcessWaveRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    tenantID := c.MustGet("tenant_id").(uuid.UUID)

    // Option: Use Server-Sent Events for streaming progress
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")

    batch, progressChan, err := h.schedulingService.ProcessPaymentWave(
        c.Request.Context(),
        tenantID,
        req.WaveNumber,
        req.Month,
        req.Year,
        req.OwnerIDs,
        domain.ProcessingOptions{
            GenerateStatements:    req.GenerateStatements,
            CreateTransferOrders:  req.CreateTransferOrders,
        },
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // Send batch ID immediately
    c.SSEvent("started", gin.H{"batch_id": batch.ID})
    c.Writer.Flush()

    // Stream progress
    for progress := range progressChan {
        c.SSEvent("progress", progress)
        c.Writer.Flush()
    }

    c.SSEvent("complete", gin.H{"batch_id": batch.ID})
}

type ProcessWaveRequest struct {
    WaveNumber           int         `json:"wave_number" binding:"required,min=1,max=2"`
    Month                int         `json:"month" binding:"required,min=1,max=12"`
    Year                 int         `json:"year" binding:"required"`
    OwnerIDs             []uuid.UUID `json:"owner_ids"`
    GenerateStatements   bool        `json:"generate_statements"`
    CreateTransferOrders bool        `json:"create_transfer_orders"`
}
```

---

## Event Subscribers

### Notification Module Subscriber

**Location:** `internal/modules/notification/infrastructure/subscribers/financial_event_subscriber.go`

```go
package subscribers

import (
    "context"
    "encoding/json"

    "maagi/internal/modules/financial/domain"
    "maagi/internal/modules/notification/application/services"
    "maagi/internal/shared/events"
    "maagi/pkg/logger"
)

type FinancialEventSubscriber struct {
    notificationService *services.NotificationService
    emailService        *services.EmailService
    whatsappService     *services.WhatsAppService
    logger              *logger.Logger
}

func NewFinancialEventSubscriber(
    notificationService *services.NotificationService,
    emailService *services.EmailService,
    whatsappService *services.WhatsAppService,
    logger *logger.Logger,
) *FinancialEventSubscriber {
    return &FinancialEventSubscriber{
        notificationService: notificationService,
        emailService:        emailService,
        whatsappService:     whatsappService,
        logger:              logger,
    }
}

func (s *FinancialEventSubscriber) Subscribe(eventBus events.EventBus) {
    // Payment wave events
    eventBus.Subscribe("financial.payment-wave.completed", s.HandlePaymentWaveCompleted)

    // Statement events
    eventBus.Subscribe("financial.statement.generated", s.HandleStatementGenerated)
    eventBus.Subscribe("financial.statement.bulk-generated", s.HandleBulkStatementsGenerated)

    // Transfer order events
    eventBus.Subscribe("financial.transfer-order.created", s.HandleTransferOrderCreated)
    eventBus.Subscribe("financial.transfer-order.approved", s.HandleTransferOrderApproved)
}

func (s *FinancialEventSubscriber) HandlePaymentWaveCompleted(
    ctx context.Context,
    data []byte,
) error {
    var event domain.PaymentWaveCompletedEvent
    if err := json.Unmarshal(data, &event); err != nil {
        s.logger.Error("Failed to unmarshal event", "error", err)
        return err
    }

    // Notify finance team
    notification := &domain.Notification{
        Type:      "payment_wave_completed",
        Title:     "Payment Wave Completed",
        Message:   fmt.Sprintf("Wave %d processing completed. %d owners processed.", event.WaveNumber, event.ProcessedCount),
        TenantID:  event.TenantID,
        Priority:  "normal",
    }

    return s.notificationService.SendToFinanceTeam(ctx, notification)
}

func (s *FinancialEventSubscriber) HandleStatementGenerated(
    ctx context.Context,
    data []byte,
) error {
    var event domain.StatementGeneratedEvent
    if err := json.Unmarshal(data, &event); err != nil {
        return err
    }

    // Send statement to owner via email
    return s.emailService.SendStatementEmail(ctx, &services.StatementEmailParams{
        OwnerID:     event.OwnerID,
        OwnerName:   event.OwnerName,
        StatementID: event.StatementID,
        FileURL:     event.FileURL,
        Month:       event.Month,
        Year:        event.Year,
    })
}
```

---

## Complete Architecture Flow

### End-to-End Payment Wave Processing

```
1. Frontend Action
   ↓
   User clicks "Process Wave 1"
   ↓
   PaymentWaveCalendar.vue emits 'wave-selected' event
   ↓
   PaymentWaveProcessor.vue opens wizard modal

2. Frontend → Backend (HTTP)
   ↓
   POST /api/v1/financial/payment-waves/process
   {
     "wave_number": 1,
     "month": 10,
     "year": 2025,
     "generate_statements": true,
     "create_transfer_orders": true
   }

3. HTTP Handler
   ↓
   PaymentWaveHandler.ProcessWave()
   ↓
   Validates request, extracts tenant context
   ↓
   Calls PaymentSchedulingService.ProcessPaymentWave()

4. Domain Service Processing
   ↓
   PaymentSchedulingService:
   - Creates PaymentBatch aggregate
   - Saves to database
   - Publishes PaymentWaveScheduledEvent to NATS
   - Starts async processing goroutine
   - Returns progress channel

5. Async Processing Stages
   ↓
   Stage 1: Review Owners
   ↓
   Stage 2: Generate Statements (if enabled)
   - Calls StatementGenerationService
   - Publishes StatementGeneratedEvent for each owner
   ↓
   Stage 3: Create Transfer Orders (if enabled)
   - Groups owners by bank
   - Calls TransferOrderService
   - Publishes TransferOrderCreatedEvent
   ↓
   Stage 4: Approval (manual step)
   ↓
   Stage 5: Process Transfers
   ↓
   Stage 6: Complete
   - Updates batch status
   - Publishes PaymentWaveCompletedEvent

6. Event Propagation (NATS)
   ↓
   PaymentWaveCompletedEvent → NATS JetStream
   ↓
   Consumed by:
   - NotificationService → Emails finance team
   - AuditService → Logs compliance event
   - ReportingService → Updates analytics

7. Statement Delivery
   ↓
   StatementGeneratedEvent → NATS
   ↓
   NotificationService consumes event
   ↓
   EmailService.SendStatementEmail()
   - Generates personalized email
   - Attaches PDF statement
   - Sends via SMTP/SES
   ↓
   WhatsAppService.SendStatementWhatsApp()
   - Formats message with link
   - Sends via WhatsApp Business API

8. Frontend Update
   ↓
   Server-Sent Events stream progress
   ↓
   PaymentWaveProcessor displays:
   - Progress bars
   - Stage indicators
   - Success/error messages
   ↓
   Completion screen with statistics
```

---

## Implementation Plan

### Phase 1: Foundation (Week 1)

**Day 1-2: Protocol Buffers & Code Generation**
- [ ] Create proto files (payment_wave_service, statement_service, transfer_order_service)
- [ ] Define all message types
- [ ] Run `make proto-gen` to generate Go code
- [ ] Verify generated files compile

**Day 3-4: Domain Layer**
- [ ] Create domain aggregates (PaymentBatch, MonthlyStatement, TransferOrder)
- [ ] Define domain events
- [ ] Implement repository interfaces
- [ ] Create value objects (Money, Period, BankAccount)

**Day 5: Database Schema**
- [ ] Create migration for payment_batches table
- [ ] Create migration for monthly_statements table
- [ ] Create migration for transfer_orders table
- [ ] Add indexes and foreign keys

### Phase 2: Application Services (Week 2)

**Day 6-7: PaymentSchedulingService**
- [ ] Implement GetPaymentWaveSchedule()
- [ ] Implement ProcessPaymentWave() with async processing
- [ ] Add progress streaming logic
- [ ] Write unit tests

**Day 8-9: StatementGenerationService**
- [ ] Implement GenerateStatements() with bulk support
- [ ] Integrate PDF generator
- [ ] Add streaming progress
- [ ] Write unit tests

**Day 10: TransferOrderService**
- [ ] Implement CreateTransferOrders()
- [ ] Add bank grouping logic
- [ ] Implement CSV file generation
- [ ] Write unit tests

### Phase 3: gRPC Layer (Week 3)

**Day 11-12: gRPC Service Implementations**
- [ ] PaymentWaveGRPCService
- [ ] StatementGRPCService
- [ ] TransferOrderGRPCService
- [ ] Bridge layer for proto ↔ domain conversion

**Day 13: gRPC Server Setup**
- [ ] Configure gRPC server with interceptors
- [ ] Add authentication interceptor
- [ ] Add logging interceptor
- [ ] Integration tests

**Day 14: HTTP/REST Handlers**
- [ ] PaymentWaveHandler (with SSE support)
- [ ] StatementHandler
- [ ] TransferOrderHandler
- [ ] Route registration

### Phase 4: Event Integration (Week 4)

**Day 15-16: NATS Event Publishing**
- [ ] Configure NATS JetStream streams
- [ ] Implement event publishers in services
- [ ] Test event publishing

**Day 17-18: Event Subscribers**
- [ ] NotificationService subscriber
- [ ] AuditService subscriber
- [ ] Email delivery integration
- [ ] WhatsApp integration

**Day 19-20: End-to-End Testing**
- [ ] Integration tests (HTTP → Service → DB → NATS)
- [ ] gRPC integration tests
- [ ] Event flow tests
- [ ] Performance testing

---

## Technology Stack

### Core Technologies
- **Language**: Go 1.21+
- **HTTP Framework**: Gin
- **gRPC**: Protocol Buffers 3, grpc-go
- **Event Bus**: NATS JetStream
- **Database**: PostgreSQL 17
- **Caching**: Redis (optional for performance)

### Code Generation
- **Protocol Buffers**: `protoc` with `buf`
- **Commands**:
  ```bash
  make proto-gen    # Generate Go code from .proto files
  make buf-lint     # Lint proto files
  make buf-format   # Format proto files
  ```

### Testing
- **Unit Tests**: Go testing package
- **Integration Tests**: testcontainers-go
- **API Tests**: httptest
- **gRPC Tests**: grpc testing framework

---

## Existing Infrastructure Analysis

### Already Implemented ✅

Based on MAAGI's existing codebase:

1. **gRPC Infrastructure**
   - ✅ gRPC server setup (`internal/grpc/server.go`)
   - ✅ Auth interceptor
   - ✅ Logging interceptor
   - ✅ Metrics collection
   - ✅ Protocol buffer generation pipeline

2. **NATS JetStream**
   - ✅ NATS connection management
   - ✅ Event publisher interface
   - ✅ Event subscriber pattern
   - ✅ Stream configuration

3. **Domain-Driven Design**
   - ✅ Modular architecture
   - ✅ Repository pattern
   - ✅ Domain events framework
   - ✅ Aggregate pattern

4. **Database**
   - ✅ PostgreSQL connection pooling
   - ✅ Migration system (Goose)
   - ✅ Schema-per-module design
   - ✅ Multi-tenancy support

### Gaps to Fill 🔧

**See: Gap Analysis Document (Section 12)**

This will be detailed in the next section after analyzing the codebase.

---

## Next Steps

1. **Gap Analysis**: Analyze existing codebase to identify what needs to be built
2. **Document Gaps**: Create detailed list of missing components
3. **Prioritize Implementation**: Order tasks by dependency
4. **Begin Implementation**: Start with Phase 1 (Protocol Buffers)

---

## References

- [MAAGI Project Overview](../../CLAUDE.md)
- [Sprint 3 Frontend Plan](../implementation/agency/sprint3-owner-financial-workflows.md)
- [gRPC Best Practices](https://grpc.io/docs/guides/)
- [NATS JetStream Documentation](https://docs.nats.io/nats-concepts/jetstream)
- [Domain-Driven Design Patterns](https://martinfowler.com/tags/domain%20driven%20design.html)
