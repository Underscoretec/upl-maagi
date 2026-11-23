# Invoice-first billing — implementation records

Records of what actually shipped for the invoice-first billing subsystem. The **design/plans/spikes** live in [`../../../../proposals/agency/financial/invoice/`](../../../../proposals/agency/financial/invoice/) (see its README for the index + lineage back to `customizations/`).

| Doc | What |
|---|---|
| `00-implementation-plan.md` | The `invoice`-module retirement / render-decoupling plan — Phases 1–2 shipped, later phases superseded by the target model |
| `01-progress-update.md` | Progress log for the module retirement (Phase 5b done) |
| [`invoice-first-reimport-runbook.md`](./invoice-first-reimport-runbook.md) | **Operational runbook** — clear → flag ON → import (entities → invoices → payments) → verify, for landing a tenant invoice-native |
| [`reimport-invoice-first-behavior.md`](./reimport-invoice-first-behavior.md) | The **why** behind the runbook: flag OFF / ON / IF-10 behavior and the charge-leg-on-issue posting |
| [`reimport-live-smoke-checklist.md`](./reimport-live-smoke-checklist.md) | Post-import **live smoke** of every invoice-native read surface (IF-11 G2–G9 + Financial Overview KPI) |
| [`go-forward-readiness.md`](./go-forward-readiness.md) | Go-forward auto-generation readiness + the 5 gaps the live smoke found |

**Current phase status** for the go-forward billing is tracked in the design docs' headers + `docs/BACKLOG.md` §A (invoice-first close-out **IF-1..IF-14**) — trust the code/commit evidence over any header. What has shipped: first invoice on activation (G1), settlement / allocations / renter credit (G2), the **renter-AR charge leg on invoice issue (G4/IF-4)** — under the Alt-B ledger it posts via `TransactionService` + `LedgerProjector`, folding into `renter_accounts.balance` (not a `source_type='invoice'` ledger row) — the **IF-11 invoice-native read surfaces** (G2–G9), and the **invoice-first re-import** (standalone Invoices + `renter_payments_invoice` importers; `reimport.sh --invoice-first`). Go-forward auto-enablement (recurring generation IF-5, the IF-10 cutover) remains the gated frontier — see BACKLOG §A for the code-verified per-item state.

As pieces ship, add their reference docs (schema, projector, allocations, runbooks) here.

**On the flag:** `invoice_generation_enabled` is **not** globally on for go-forward auto-generation, but it is deliberately turned **ON for an invoice-first re-import** (the re-import path requires it — leases must be stamped `billing_mode='invoice'` at creation). See [`go-forward-readiness.md`](./go-forward-readiness.md) for the auto-generation gate and the runbook for the re-import flag procedure.
