# `import` Module — Responsibilities, Interactions & Drift Analysis

Supporting analysis for the **WS F** decision on the `import` module's cross-module coupling
(the largest remaining cluster in [`cross_module_baseline.txt`](../../../../../internal/architecture/cross_module_baseline.txt)).
**No decision is made here** — this document captures the current state so a decision (route writes
through owning-module services vs. sanction `import` as an ETL edge vs. hybrid) can be made from evidence.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Initial analysis. Three-part code read of all 31 baselined `import` files across 7 foreign domains. |

---

## TL;DR

- `import`'s **own domain layer** describes a **thin, event-driven ETL orchestrator that delegates entity
  creation** to per-entity processors. It owns exactly one aggregate (`ImportJob`) and one repository.
- The **implementation has drifted on two independent axes**:
  - **Axis A (cross-module):** some processors construct and persist *other modules' aggregates directly*
    via their repositories, bypassing the owning module's application service. This is what the coupling
    ratchet counts.
  - **Axis B (intra-import):** the bulk `owners_properties_handler_v2_*` HTTP endpoints **bypass import's
    own orchestrator/registry/event pipeline**, and owning-module business policy has migrated into
    import. **The ratchet does not see Axis B** — but it is arguably the higher-value correctness issue.
- Most importers are **already clean** (service-routed). The write-side drift is concentrated in the
  **legacy renter-payment**, **owner-disbursement**, and **legacy-combo** processors. The **invoice-native
  renter-payment processor already demonstrates the correct target shape.**

---

## 1. Intended architecture (from `import/domain/`)

| Element | What it says about intent |
|---|---|
| `ImportJob` aggregate (`import_job.go`) | The **only** aggregate import owns — counters, status lifecycle (`pending→validating→processing→completed/failed`), domain events. Table `import_management.import_jobs`. |
| `ImportProcessor` interface (`import_processor.go`) | Central contract: `ProcessRecord(row map[string]string, tenantID, userID, opts) → ProcessResult`. Each entity type is a black-box processor keyed by `EntityType`. Entity creation is meant to live **behind** this boundary. |
| `ImportProcessorRegistry` + `ImportOrchestrator` | Run path: job → NATS event → registry lookup → `ProcessRecord`. No switch; pure registry dispatch. |
| `resolvers/` + `EntityResolverRegistry` | Read-only lookup adapters (email/code/UUID → foreign UUID). They **never write**. |
| `domain/repositories.go` | Exposes only `ImportJobRepository`. **No repository for any foreign entity is defined.** |

**Conclusion:** the intended shape is *parse → validate row shape → delegate creation to a processor →
record counts/events*, with foreign-entity creation delegated to the owning modules.

---

## 2. Interactions by foreign module (current implementation)

| Module | How `import` touches it | Verdict |
|---|---|---|
| **property** | `PropertyService.CreateProperty`, `UnitService.CreateUnit` | ✅ clean (service-routed) |
| **tax** | `PropertyTaxAccountService`, `ConsolidatedTaxService` | ✅ clean |
| **files** | `FileService.SaveUploadedFileWithEntity` | ✅ clean |
| **owner** | `OwnerService.CreateOwner` (writes); **direct `OwnerRepository` reads** for dedup | ⚠️ read-side leak only |
| **engagement** | `EngagementService` (writes); **direct `EngagementRepository.FindByOwnerID` reads** | ⚠️ read-side leak only |
| **financial** | invoices / payments / expenses / **ledger** via services (`LegacyInvoiceImportService`, `TransactionService`, `LedgerService`, `ExpenseService`); **but** `Disbursement` + `HistoricalCommissionRate` written directly via repos; commission-resolution policy embedded in import | ⚠️ mostly clean; 2 direct aggregate writes |
| **rental** | lease/renter/unit **creation** via `LeaseService`/`RenterProfileService` (clean); **but** legacy rent-payment path constructs `rentalDomain.NewRentPayment` + writes via `RentPaymentRepository.Create/Update`, writes `RentPaymentEvent` directly, changes renter status via `ChangeStatus`+save, and does **raw `*gorm.DB` UPDATEs into `rental.leases`/`rental.renters` metadata** | ❌ real write-side drift |

---

## 3. File-level breakdown (31 baselined files)

### 3.1 Clean — service-routed writes / read-only

| File | Responsibility | Interaction |
|---|---|---|
| `lease_import_processor.go` | `LeaseImportProcessor` struct/template/fee-parsers | holds `*rentalServices.LeaseService` etc.; builds `RentalFee` DTOs (DOMAIN-TYPE) |
| `lease_import_processing.go` | validate + create a lease | `leaseService.CreateLease`, `renterService.*`, `propertyService.*`, `unitService.*` (SERVICE-CALL) |
| `lease_onboarding_import_processor.go` | find-or-create renter + create lease | same service-routed pattern |
| `cadence_import_helpers.go` | parse 6 payment-cadence columns | builds `rentalDomain.LeaseSettings` (DOMAIN-TYPE) |
| `property_import_processing.go` | validate + create a property | `propertyService.CreateProperty`, `ownerService.GetOwnerBy*` |
| `property_with_units_import_processor.go` | multi-unit property import | `propertyService.*`, `unitService.*`, `ownerService.*` |
| `owner_import_processor.go` | import owners + optional tax account | `OwnerService.CreateOwner`, `taxAccountService.CreateAccount`; **direct `OwnerRepository` reads** for dedup |
| `expense_import_processor.go` | bulk expense import | `expenseService.Create/Submit/Approve/MarkPaid`, `vendorService.*` |
| `invoice_import_processor.go` | legacy invoice import | `LegacyInvoiceWriter.UpsertLegacyInvoice`; builds financial *DTOs* only |
| `renter_payment_invoice_import_processor.go` | invoice-native payment import (IF-11) | **holds no rental repos**; all via financial services — **the proper target shape** |
| `tax_record_import_processor.go` | tax importer wiring + name matching | services only; read-only owner name scoring |
| `tax_record_import_processing.go` | create tax accounts/declarations/installments/payments | all via tax + owner + property services |
| `document_import_processor.go` | ZIP+manifest document import | `fileService.SaveUploadedFileWithEntity` |
| `first_payment_composition_validator.go` | pure arithmetic verdict on first-payment composition | stateless; `Money` math only |
| `payment_kind_classifier.go` | classify row first-payment vs recurring | **read-only** `RentPaymentRepository.FindFirstPaymentByLease` |
| `matcher_import_hook.go` | bind a receipt to the right `rent_payments` row | reads rental repos; bootstrap write via rental service; **embeds rental matching policy** |
| `ledger_posting_service.go` | post imported payments/expenses to the ledger | **delegates** to `TransactionService.CreateTransaction` + `LedgerService.Post*` (does **not** post ledger directly); leaks commission policy + a rental `LedgerStatus` repo write |
| `renter_payment_invoice_bridge.go` | correlate a payment to its legacy invoice | financial via services (clean); one rental `paymentRepo.Update` for `MarkUnlinked` |

### 3.2 Direct foreign-aggregate writes — the decoupling blockers

| File | Foreign aggregate written directly | Call sites |
|---|---|---|
| `renter_payment_import_core.go` | `rental.RentPayment` | `rentalDomain.NewRentPayment(...)` → `paymentRepo.Create/Update`; drives `RecordPayment`/`MarkAsOverdue`/`Cancel`/`ApplyLateFee` |
| `renter_payment_import_resolve.go` | `rental.RentPayment`, `rental.RentPaymentEvent` | `paymentRepo.Update(...)`; `&rentalDomain.RentPaymentEvent{}` → `eventLog.Create`; manually recomputes authoritative status/amount columns ("we own these writes — there is no trigger") |
| `owner_disbursement_import_processor.go` | `financial.Disbursement` | `financialDomain.NewImportedDisbursement(...)` → `disbursementRepo.Create` (orphan sweep) |
| `owner_disbursement_import_processor_process.go` | `financial.Disbursement`, `financial.HistoricalCommissionRate` | `disbursementRepo.Create`, `historicalCommissionRateRepo.Create`; **but** the money-moving `Transaction` correctly routes through `TransactionService` (avoids double-applying balance) |
| `owner_disbursement_import_processor_schema.go` | — | template/validation only (DOMAIN-TYPE) |
| `legacy_combo_entities_lease.go` | `rental.leases` / `rental.renters` **metadata** | raw `*gorm.DB` `UPDATE rental.renters/leases SET metadata = metadata || ?::jsonb` — behind the rental module entirely |
| `legacy_combo_lifecycle.go` | `rental.RenterProfile` status | `profile.ChangeStatus(RenterStatusFormer,…)` → `SaveRenterProfileEntity`; `engagementRepo.FindByOwnerID` (read) |
| `legacy_combo_entities.go` | — (writes via services) | ensure-exists helpers all via owning services; `engagementRepo.FindByOwnerID` (read) |
| `legacy_combo_processing.go` | — (writes via services) | `renterAccountService.*`; read-after-write coupling via shared GORM tx (`BillingModeHint`) |
| `legacy_combo_import_processor.go` | — (declares the mechanisms) | holds `engagementDomain.EngagementRepository` + raw `*gorm.DB` ("for writing metadata that bypasses service-layer DTOs") |

### 3.3 Orchestrator-bypass HTTP handlers (Axis B)

| File | Issue |
|---|---|
| `owners_properties_handler_v2_migration.go` | `ImportMigration` hand-instantiates processors and re-implements multi-entity ordering + FK threading inline; **bypasses `ImportOrchestrator`/registry/events** → no `ImportJob` row, no events, no unified counters. Property creation itself delegates to `PropertyService`. |
| `owners_properties_handler_v2_properties.go` | `ImportOwnersAndProperties` — same orchestrator bypass; carries fragile ETL heuristics (name splitting, placeholder-email synthesis) in the HTTP layer; entity creation delegates to owner/property services. |

---

## 4. Was the original intent deviated? — Yes, on two axes

**Axis A — cross-module (visible to the ratchet).** `import` grew from "delegate creation" into a
**bulk writer of some neighbors' aggregates**, concentrated in the legacy renter-payment,
owner-disbursement, and legacy-combo processors (§3.2). The invoice-native renter-payment processor
(`renter_payment_invoice_import_processor.go`) proves the correct target: it holds no foreign
repositories and writes only through financial application services.

**Axis B — intra-import (invisible to the ratchet).** The bulk `owners_properties_handler_v2_*`
endpoints bypass import's *own* orchestrator/registry/event pipeline, and owning-module business policy
(rental payment-matching in `matcher_import_hook.go`; financial/owner commission-resolution in
`ledger_posting_service.go`) has migrated into import. These deviate from import's own design and reduce
correctness (bulk runs get no `ImportJob`/events), yet do not appear in the coupling baseline.

**Suspicion checked and disproven:** `ledger_posting_service.go` does **not** post ledger entries
directly — it was refactored onto `TransactionService.CreateTransaction` (→ projector) + `LedgerService`.

---

## 5. Implications for the (deferred) decision

The findings split the work into **three separable tracks**, which need not be decided together:

1. **Read-side coupling** (owner/engagement/lease/renter/property reads) → cheap consumer-owned
   **read-ports**; can proceed opportunistically regardless of the larger decision.
2. **Write-side drift** (`rental.RentPayment`/`RentPaymentEvent`, `financial.Disbursement`/
   `HistoricalCommissionRate`, raw rental metadata, rental renter-status) → the genuine "route through
   owning-module services / write-ports" work. Rental already has a **proven target** (the invoice-native
   processor).
3. **Intra-import re-alignment** (v2 handlers → orchestrator; relocate business policy back to owning
   modules) → independent of cross-module coupling; likely the **highest correctness value** (restores
   `ImportJob`/events on bulk runs).

**Decision options remain open** (not decided here):
- **Route through services** — do tracks 1–3; import becomes a true thin ETL front-end. Largest effort;
  behavior-touching on the write paths (events now fire, validations now apply).
- **Sanction `import` as an ETL edge** — add the processor paths to the ratchet's allowed set with a
  written rationale; stops counting Axis A. Does **not** address Axis B.
- **Hybrid** — sanction the genuinely-bulk write paths, but still fix Axis B (orchestrator bypass) and do
  the cheap read-ports. Likely the best value/effort trade.

Recommended sequencing when a decision is taken: track 1 first (cheap, safe), then track 3 (correctness),
then track 2 (largest, behavior-touching) per-processor using the invoice-native processor as the template.
