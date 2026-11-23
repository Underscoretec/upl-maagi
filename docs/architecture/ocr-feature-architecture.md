# OCR Feature — Architecture & User Guide

## Version 1.0 — April 2026

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Architecture Overview](#2-architecture-overview)
3. [Sidecar Container Design](#3-sidecar-container-design)
4. [Go Service Layer](#4-go-service-layer)
5. [Provider Abstraction](#5-provider-abstraction)
6. [Document Types & Extraction Profiles](#6-document-types--extraction-profiles)
7. [Database Schema](#7-database-schema)
8. [API Endpoints](#8-api-endpoints)
9. [Frontend Integration](#9-frontend-integration)
10. [UI Workflows — How Users Interact with OCR](#10-ui-workflows--how-users-interact-with-ocr)
11. [Currency & Locale Handling](#11-currency--locale-handling)
12. [Deployment & Resource Budget](#12-deployment--resource-budget)
13. [Feature Flag & Per-Tenant Control](#13-feature-flag--per-tenant-control)
14. [Monitoring & Observability](#14-monitoring--observability)
15. [Future: AI Module Integration](#15-future-ai-module-integration)
16. [File Reference](#16-file-reference)

---

## 1. Executive Summary

The OCR feature provides **automatic text extraction from scanned documents** — vendor receipts, rent cheques, maintenance estimates, contractor invoices, and signed forms. It is designed as a **shared infrastructure capability** consumed by multiple business modules, not an expense-only feature.

### Business Value

Property managers in the field photograph paper bills, hand-written cheques, and contractor quotes using their phone. Without OCR, they must manually transcribe every amount, date, vendor name, and reference number into MAAGI — a slow, error-prone process. With OCR:

- **Expense recording drops from ~3 minutes to ~30 seconds**: snap the receipt, OCR pre-fills vendor name, amount, date, and currency. The user confirms and submits.
- **Cheque processing becomes safer**: the system cross-validates the numeric amount against the amount written in words, catching a common forgery pattern.
- **Maintenance cost tracking becomes instant**: a contractor's printed estimate or final invoice is scanned, and the estimated/actual cost fields on the work order are auto-populated.

### Key Design Decisions

| Decision | Rationale |
|---|---|
| **Self-hosted PaddleOCR** (not a cloud API) | Zero per-page cost, data stays on-premises, works offline |
| **Sidecar container** (not embedded in the Go binary) | PaddleOCR is Python-native; keeps the Go API lean; independent release cadence |
| **Infrastructure layer** (not app layer) | Model-loading is slow (~30s); the container persists across app deploys |
| **Provider-agnostic interface** | Swap to Google Vision, AWS Textract, or a future LLM-based extractor without changing callers |
| **Async by default, sync optional** | OCR takes 1–10s; async avoids blocking the UI; sync mode capped at 10s for small docs |
| **Mock sidecar for ARM dev machines** | PaddleOCR x86 libs don't work under Podman ARM emulation; the mock returns realistic test data |

---

## 2. Architecture Overview

```
┌────────────────────────────────────────────────────────────────────────┐
│                         FRONTEND (Vue 3)                              │
│                                                                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐                │
│  │ RecordExpense │  │ RecordPayment│  │ WorkOrder    │                │
│  │   View.vue    │  │   View.vue   │  │ Detail.vue   │                │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘                │
│         │                  │                  │                        │
│         └─────────┬────────┴─────────┬────────┘                       │
│                   ▼                  ▼                                 │
│           ┌──────────────────────────────┐                            │
│           │     OCRUploader.vue          │   Shared component         │
│           │  (drag-drop, camera, status) │   Props: documentType,     │
│           │  Emits: extracted, corrected │         language            │
│           └──────────────┬───────────────┘                            │
│                          │  POST /api/v1/ocr/extract (sync)           │
│                          │  or POST /api/v1/ocr/jobs (async)          │
└──────────────────────────┼────────────────────────────────────────────┘
                           │
┌──────────────────────────┼────────────────────────────────────────────┐
│                    GO API SERVER                                       │
│                                                                        │
│  ┌───────────────────────────────────────────┐                        │
│  │  OCR Handler (internal/shared/infra/ocr/) │                        │
│  │  - POST /ocr/jobs      (async submit)     │                        │
│  │  - GET  /ocr/jobs/:id  (poll status)      │                        │
│  │  - POST /ocr/extract   (sync, ≤10s)       │                        │
│  │  - GET  /ocr/cache     (hash lookup)       │                        │
│  └───────────────┬───────────────────────────┘                        │
│                  │                                                      │
│  ┌───────────────▼───────────────────────────┐                        │
│  │  OCR Service                               │                        │
│  │  - Semaphore (max 2 concurrent)            │                        │
│  │  - Cache check (SHA-256 + doc type)        │                        │
│  │  - Provider dispatch                       │                        │
│  │  - Extractor post-processing               │                        │
│  └───────────────┬───────────────────────────┘                        │
│                  │  HTTP POST multipart/form-data                       │
│                  │  to http://maagi-ocr:8000/extract                    │
└──────────────────┼────────────────────────────────────────────────────┘
                   │
┌──────────────────▼────────────────────────────────────────────────────┐
│              MAAGI-OCR SIDECAR (Python, FastAPI)                       │
│              Container: maagi-ocr (prod) / maagi-ocr-dev (dev)        │
│                                                                        │
│  ┌────────────────────────────────────────────┐                       │
│  │  PaddleOCR Engine                           │                       │
│  │  - French + English language models         │                       │
│  │  - Layout-aware bounding boxes              │                       │
│  │  - Confidence scores per line               │                       │
│  └────────────────────────────────────────────┘                       │
│                                                                        │
│  Endpoints:                                                            │
│    GET  /health    → {"status":"healthy"}                              │
│    POST /extract   → { raw_text, fields, confidence, pages }          │
│    GET  /metrics   → Prometheus counters + histograms                  │
│                                                                        │
│  Resources: 1.5 CPU / 1.5 GB RAM (production budget)                  │
│  Model cache: /models volume (persists across restarts)                │
└───────────────────────────────────────────────────────────────────────┘

┌───────────────────────────────────────────────────────────────────────┐
│  DATABASE (PostgreSQL)                                                 │
│                                                                        │
│  ocr.ocr_jobs    — tracks every extraction request (status, result)   │
│  ocr.ocr_cache   — SHA-256 hash → cached result (365-day TTL)        │
│  Both tables: RLS enabled, tenant_isolation policy                     │
└───────────────────────────────────────────────────────────────────────┘
```

---

## 3. Sidecar Container Design

### Production (`docker-compose.production-infra.yml`)

```yaml
maagi-ocr:
  image: ghcr.io/ethoscloud/maagi/ocr:latest
  container_name: maagi-ocr
  restart: unless-stopped
  networks: [maagi-network]
  volumes:
    - maagi_ocr_models:/models     # ~500 MB model cache
    - maagi_ocr_tmp:/tmp/ocr
  environment:
    PADDLE_OCR_LANG: "fr,en"
    PADDLE_OCR_USE_GPU: "false"
    MODEL_CACHE_DIR: "/models"
    MAX_CONCURRENT_REQUESTS: "2"
    TROCR_ENABLED: "false"         # disabled by default — saves 1.5 GB RAM
  deploy:
    resources:
      limits:   { cpus: "1.5", memory: "1.5G" }
      reservations: { cpus: "0.5", memory: "768M" }
```

### Dev — Mock sidecar for ARM machines

PaddleOCR's x86 native library does not work under Podman's ARM emulation (macOS M-series). A lightweight mock sidecar returns realistic test data:

```bash
make ocr-mock-build    # Builds python:3.11-slim + fastapi (no PaddleOCR)
make ocr-mock-up       # Starts maagi-ocr-dev on port 9100
```

The mock responds to the same `/health` and `/extract` endpoints with hardcoded French receipt/cheque data at 0.85–0.97 confidence, enabling full end-to-end UI testing on ARM.

### CI/CD

`.github/workflows/build-ocr-image.yml` builds and pushes the production image on every change to `docker/ocr/**`. Manual dispatch option to build the multi-arch mock image.

---

## 4. Go Service Layer

**Package**: `internal/shared/infrastructure/ocr/`

```go
type OCRService interface {
    // Async: persists job, returns immediately, background goroutine processes
    Submit(ctx context.Context, req SubmitRequest) (*OCRJob, error)

    // Sync: blocks until result (max 10s timeout)
    ExtractSync(ctx context.Context, req SubmitRequest) (*OCRResult, error)

    // Status check for async jobs
    GetJob(ctx context.Context, jobID sharedDomain.ID) (*OCRJob, error)

    // Cache lookup: returns cached result if the same file was processed before
    LookupCached(ctx context.Context, fileID sharedDomain.ID, docType DocumentType) (*OCRResult, bool, error)
}
```

### Concurrency control

A semaphore limits concurrent OCR requests to `MaxConcurrentRequests` (default: 2). Excess requests queue and are processed in FIFO order. This prevents memory spikes on the sidecar — each PaddleOCR inference uses ~800 MB peak.

### Caching

Results are cached by `SHA-256(file_content) + document_type` in `ocr.ocr_cache`. TTL: 365 days. Re-opening an expense form with the same receipt attachment returns the cached result instantly without calling the sidecar.

---

## 5. Provider Abstraction

```go
type OCRProvider interface {
    Name() string
    Extract(ctx context.Context, req ExtractRequest) (*ExtractResponse, error)
    HealthCheck(ctx context.Context) error
}
```

### Implemented providers

| Provider | Status | Use case |
|---|---|---|
| `SelfHostedHTTPProvider` | **Primary** | Calls the maagi-ocr sidecar via HTTP. URL from `OCR_SIDECAR_URL` env. |
| `TesseractFallbackProvider` | Stub | Returns "sidecar required" error. Placeholder for a native Go Tesseract binding. |

### Adding a new provider (e.g., Google Vision)

1. Implement `OCRProvider` in `providers/google_vision.go`
2. Add config in `configs/features/feature_flags.json` under `ocr.providers.google_vision`
3. Update `OCRModule.Startup` to select provider based on config
4. No changes to the service, handler, or frontend

---

## 6. Document Types & Extraction Profiles

Each document type has a dedicated extractor that post-processes the raw OCR text into typed fields.

### Receipt (`document_type: "receipt"`)

**Use case**: vendor invoices, utility bills, contractor quotes

| Extracted Field | Type | Example | Confidence |
|---|---|---|---|
| `vendor_name` | string | "Plomberie Express" | 0.95 |
| `invoice_number` | string | "2026-04-001" | 0.92 |
| `total_amount` | int64 (minor units) | 25000 | 0.88 |
| `tax_amount` | int64 | 0 | 0.85 |
| `currency` | string | "XOF" | 0.97 |
| `date` | string (ISO) | "2026-04-11" | 0.90 |
| `line_items[]` | array | [{description, amount, quantity}] | varies |

**Post-processing** (`extractors/receipt_extractor.go`):
- French locale decimal parsing (`1.250,00` → 125000 centimes or 1250 XOF)
- FCFA suffix stripping ("25 000 FCFA" → 25000)
- Multi-format date parsing (DD/MM/YYYY, YYYY-MM-DD, "11 avril 2026")
- Currency detection from text ("FCFA", "XOF", "€", "EUR")

### Cheque (`document_type: "cheque"`)

**Use case**: rent payment cheques from renters

| Extracted Field | Type | Example |
|---|---|---|
| `bank_name` | string | "Banque de l'Afrique de l'Ouest" |
| `account_number` | string (masked) | "****1234" |
| `cheque_number` | string | "0045678" |
| `amount_numeric` | int64 | 150000 |
| `amount_words` | string | "cent cinquante mille" |
| `currency` | string | "XOF" |
| `payer_name` | string | "Amadou Diop" |
| `payee_name` | string | "MAAGI Gestion Immobilière" |
| `date` | string | "2026-04-11" |
| `memo` | string | "Loyer avril 2026" |

**Safety check**: the system cross-validates `amount_numeric` vs `amount_words`. If they diverge, both values are flagged red in the UI and the user must confirm before proceeding. This catches the classic "850,000 in digits but eight hundred and fifty in words" forgery.

### Maintenance Estimate (`document_type: "maintenance_estimate"`)

**Use case**: vendor quote for a work order

| Extracted Field | Type | Example |
|---|---|---|
| `vendor_name` | string | "Abidjan Plumbing Co." |
| `scope_description` | string | "Replace kitchen faucet..." |
| `labor_cost` | int64 | 15000 |
| `materials_cost` | int64 | 8000 |
| `total_estimate` | int64 | 23000 |
| `validity_period` | string | "30 days" |
| `date` | string | "2026-04-10" |

### Maintenance Invoice (`document_type: "maintenance_invoice"`)

**Use case**: final invoice after work completion

Same fields as estimate + `work_order_reference` (links back to the MAAGI work order).

### Additional types (stubs for future phases)

| Type | Future use case |
|---|---|
| `signed_form` | Owner advance request forms, lease amendments |
| `id_document` | Renter/owner identity verification (CNI, passport) |
| `bank_statement` | Reconciliation |

---

## 7. Database Schema

### `ocr.ocr_jobs`

Tracks every extraction request with full lifecycle.

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | Job identifier |
| `tenant_id` | UUID NOT NULL | Tenant isolation (RLS) |
| `file_id` | UUID FK → documents.files | The uploaded file being processed |
| `document_type` | VARCHAR(50) | receipt, cheque, maintenance_estimate, etc. |
| `status` | VARCHAR(20) | pending → processing → completed / failed |
| `provider` | VARCHAR(50) | Which provider processed it |
| `language` | VARCHAR(10) | fr, en |
| `latency_ms` | INTEGER | Processing time |
| `cost_credits` | NUMERIC(10,4) | 0 for self-hosted |
| `result_json` | JSONB | Full OCRResult |
| `error` | TEXT | Error message if failed |
| `metadata` | JSONB | Caller context (expense_id, work_order_id) |

### `ocr.ocr_cache`

Hash-based deduplication cache.

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | |
| `tenant_id` | UUID NOT NULL | RLS |
| `file_hash` | VARCHAR(64) | SHA-256 of file content |
| `document_type` | VARCHAR(50) | Same file → different doc type = different cache entry |
| `result_json` | JSONB | Cached OCRResult |
| UNIQUE | `(tenant_id, file_hash, document_type)` | Prevents duplicate cache entries |

Both tables have `ENABLE ROW LEVEL SECURITY` + `FORCE ROW LEVEL SECURITY` with `tenant_isolation` policy.

---

## 8. API Endpoints

All endpoints require authentication. Gated by `ocr_enabled` feature flag.

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/ocr/jobs` | Submit a file for async extraction. Returns job ID immediately. |
| `GET` | `/api/v1/ocr/jobs/:id` | Get job status + result (poll until `status=completed`). |
| `POST` | `/api/v1/ocr/extract` | Synchronous extraction (blocks ≤10s). For small, single-page docs. |
| `GET` | `/api/v1/ocr/cache` | Check if a file was already processed. Query: `?file_id=X&type=receipt`. |

---

## 10. UI Workflows — How Users Interact with OCR

### Workflow A — Expense receipt scan (most common)

This is the primary OCR use case. A property manager photographs a vendor bill in the field.

**Step-by-step**:

1. **Navigate** to Finances → Dépenses → "Enregistrer une dépense"
2. **Step 1**: Pick category (e.g., "Maintenance") → bearer auto-set to "Propriétaire"
3. **Step 2**: Search and select the owner
4. **Step 3**: Fill in details — but BEFORE typing, **scroll to the receipt upload area**
5. **Drop or photograph the receipt** into the `OCRUploader` component
6. The component shows:
   - "Téléchargement..." (uploading the file to the document hub)
   - "Lecture du reçu..." (calling `/api/v1/ocr/extract` with `document_type=receipt`)
7. **Results appear** in 2-5 seconds with confidence badges:
   - 🟢 Vendor: "Plomberie Express" (95% confidence)
   - 🟢 Amount: 25 000 XOF (88%)
   - 🟡 Date: 11/04/2026 (75% — amber, please verify)
   - 🟢 Reference: FAC-2026-041 (92%)
8. User clicks **"Apply to form"** → the details step auto-fills:
   - Vendor autocomplete pre-selects "Plomberie Express" (if it exists in the vendor list)
   - Amount field: 25000
   - Currency: XOF
   - Date: 2026-04-11
9. User **reviews**, corrects any amber/red fields, and clicks "Créer la dépense"

**If OCR fails or the sidecar is down**: the uploader shows "Impossible de lire le document, veuillez remplir manuellement" and the form stays fully manual. OCR is never a blocker.

### Workflow B — Cheque capture for rent payment

1. Finance manager navigates to Payment Center → record a cheque payment
2. They photograph the cheque
3. OCR extracts: bank name, cheque number, amount (numeric), amount (words), payer name, date
4. **Safety cross-check**: if numeric amount (150,000) doesn't match the words ("cent cinquante mille"), both are shown in RED with a "Amounts don't match — please verify" warning
5. The payment form auto-fills: amount, payer, date, reference (cheque number)
6. Finance manager confirms and records the payment

### Workflow C — Maintenance estimate attachment

1. Property manager opens a work order → "Attach estimate" section
2. They upload the contractor's printed quote (PDF or photo)
3. OCR extracts: vendor name, total estimate, labor/materials breakdown, scope description
4. The work order's "Estimated Cost" field auto-fills
5. When the work is later completed and the contractor sends a final invoice, the same flow populates "Actual Cost"

### Visual states of the OCRUploader component

```
┌─────────────────────────────────────┐
│  EMPTY STATE                        │
│                                      │
│   ↑ Drag & drop or click to browse  │
│     JPEG, PNG, PDF — max 10 files   │
│                                      │
└─────────────────────────────────────┘
         │ user drops a file
         ▼
┌─────────────────────────────────────┐
│  UPLOADING                           │
│   ████████░░░░ 65%                   │
│   Uploading receipt...               │
└─────────────────────────────────────┘
         │ upload complete
         ▼
┌─────────────────────────────────────┐
│  EXTRACTING                          │
│   ⟳ Reading receipt...              │
│   (shimmer skeleton animation)       │
└─────────────────────────────────────┘
         │ OCR complete
         ▼
┌─────────────────────────────────────┐
│  RESULTS                             │
│                                      │
│  🟢 Vendor: Plomberie Express  0.95 │
│  🟢 Amount: 25 000 XOF        0.88 │
│  🟡 Date: 11/04/2026          0.75 │
│  🟢 Reference: FAC-2026-041   0.92 │
│                                      │
│  [ Apply to form ]                   │
└─────────────────────────────────────┘

     OR if OCR fails:

┌─────────────────────────────────────┐
│  FAILED (quiet fallback)             │
│                                      │
│  Couldn't read the document.         │
│  Please fill in manually.            │
└─────────────────────────────────────┘
```

### Confidence thresholds

| Range | Badge | UI behavior |
|---|---|---|
| ≥ 0.85 | 🟢 Green | Pre-filled, no action needed |
| 0.60–0.84 | 🟡 Amber | Pre-filled with "Please verify" hint |
| < 0.60 | 🔴 Red | NOT pre-filled — left blank for manual entry |

---

## 11. Currency & Locale Handling

The receipt extractor handles West African formatting:

| Input text | Parsed value | Currency |
|---|---|---|
| "25 000 FCFA" | 25000 | XOF |
| "25.000 FCFA" | 25000 | XOF (French dot = thousands separator) |
| "1.250,00 €" | 125000 (cents) | EUR |
| "€250.50" | 25050 | EUR |
| "CFA 150 000" | 150000 | XOF |

All parsed amounts go through `sharedDomain.NewMoney(amount, currency)` which applies the correct ISO 4217 exponent. No hardcoded ×100.

---

## 12. Deployment & Resource Budget

**Production VPS**: 4 vCPU / 8 GB RAM total (shared with Postgres, NATS, Redis, Vault, observability, API).

| Resource | OCR allocation | Rationale |
|---|---|---|
| CPU limit | 1.5 | Leaves 2.5 for Postgres + API + observability |
| CPU reservation | 0.5 | Guaranteed minimum during contention |
| Memory limit | 1.5 GB | PaddleOCR model: ~1.2 GB; peak inference: ~1.5 GB |
| Memory reservation | 768 MB | Keeps model resident without OOM-kill risk |
| Concurrency | 2 requests | Queue excess — prevents memory spikes |
| TrOCR (handwriting) | **Disabled** | Would add ~1.5 GB; per-tenant opt-in only |

**Throughput**: ~15-20 typed receipts/minute on CPU. Cheques with handwriting fall back to Tesseract unless TrOCR is opted-in by the operator.

---

## 13. Feature Flag & Per-Tenant Control

`configs/features/feature_flags.json`:
```json
{
  "ocr_enabled": false
}
```

When `false`, all `/api/v1/ocr/*` endpoints return `404 {"error":"feature_disabled"}` and the `OCRUploader.vue` component does not render the extraction interface (just the file upload).

When `true`, OCR is active for all tenants. Per-tenant granularity (via a tenant-settings table) is a future enhancement.

---

## 14. Monitoring & Observability

The sidecar exposes `GET /metrics` in Prometheus format:

| Metric | Type | Description |
|---|---|---|
| `ocr_requests_total` | Counter | Total extraction requests by document_type |
| `ocr_request_duration_seconds` | Histogram | Processing latency by document_type |
| `ocr_confidence_score` | Histogram | Distribution of per-field confidence scores |
| `ocr_errors_total` | Counter | Failed extractions by error type |

These are scraped by the existing Prometheus instance (via the otel-collector) and visualized in Grafana alongside the existing API metrics.

The Go service logs every job submission, completion, and failure with structured fields (`tenant_id`, `document_type`, `provider`, `latency_ms`, `cache_hit`).

---

## 15. Future: AI Module Integration

The OCR service is shaped to merge into a future **inference gateway** when the AI module lands:

| Current (Phase 10) | Future (AI module) |
|---|---|
| `ocr.ocr_jobs` table | Renamed to `inference.inference_jobs` |
| `ocr.ocr_cache` table | Renamed to `inference.inference_cache` |
| `OCRProvider` interface | Becomes one provider type alongside `LLMProvider`, `EmbeddingProvider` |
| PaddleOCR sidecar | Joined by an Ollama/vLLM sidecar for LLM inference |
| Rule-based extractors | Replaced/augmented by LLM-based field extraction |
| Budget controller (cost_credits) | Extended to cover LLM token spend + embedding generation |

The refactoring is a schema rename + interface widening — no business logic changes. This was intentional: the OCR package at `internal/shared/infrastructure/ocr/` was designed with the future gateway in mind.

---

## 16. File Reference

### Go backend

| File | Purpose |
|---|---|
| `internal/shared/infrastructure/ocr/service.go` | OCRService interface + concrete Service |
| `internal/shared/infrastructure/ocr/types.go` | DocumentType, JobStatus, typed result structs |
| `internal/shared/infrastructure/ocr/cache.go` | GORMCache implementation |
| `internal/shared/infrastructure/ocr/job_store.go` | GORMJobStore implementation |
| `internal/shared/infrastructure/ocr/providers/provider.go` | OCRProvider interface |
| `internal/shared/infrastructure/ocr/providers/selfhosted_http.go` | HTTP client → sidecar |
| `internal/shared/infrastructure/ocr/extractors/receipt_extractor.go` | Receipt post-processor |
| `internal/shared/infrastructure/ocr/http/handler.go` | HTTP handler (4 endpoints) |
| `internal/shared/infrastructure/ocr/routes/ocr_routes.go` | Route registration |
| `cmd/api/bootstrap/modules/ocr.go` | Module bootstrap |

### Sidecar

| File | Purpose |
|---|---|
| `docker/ocr/Dockerfile` | Production image (PaddleOCR) |
| `docker/ocr/Dockerfile.dev-mock` | Dev mock image (no ML deps) |
| `docker/ocr/app/main.py` | FastAPI app with /health, /extract, /metrics |
| `docker/ocr/app/mock_main.py` | Mock responses for dev |
| `docker/ocr/requirements.txt` | Python dependencies |
| `docker/ocr/docker-compose.ocr.yml` | Dev compose entry |

### Frontend

| File | Purpose |
|---|---|
| `frontend/maagi-ui/src/shared/components/ocr/OCRUploader.vue` | Shared upload + extract component |
| `frontend/maagi-ui/src/locales/enhanced/en/ocr.json` | English i18n |
| `frontend/maagi-ui/src/locales/enhanced/fr/ocr.json` | French i18n |

### Migrations

| File | Purpose |
|---|---|
| `20260411000101_create_ocr_schema.sql` | `ocr` schema + GRANT |
| `20260411000102_create_ocr_jobs_table.sql` | `ocr.ocr_jobs` + RLS |
| `20260411000103_create_ocr_cache_table.sql` | `ocr.ocr_cache` + RLS |

### CI/CD

| File | Purpose |
|---|---|
| `.github/workflows/build-ocr-image.yml` | Builds + pushes the sidecar image to GHCR |

### Configuration

| File | Purpose |
|---|---|
| `configs/features/feature_flags.json` | `ocr_enabled` flag |
| `docker-compose.production-infra.yml` | `maagi-ocr` service definition |
