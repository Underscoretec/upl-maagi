# Legacy System Migration Guide

**Date:** 2026-05-06
**Status:** Living document

This folder contains the complete guide for migrating agencies from legacy property management systems to MAAGI. It covers data extraction, mapping, transformation, and import for all financial record types.

## Documents

| Document | Purpose |
|----------|---------|
| [Migration Overview](./migration-overview.md) | End-to-end migration process, prerequisites, import order, verification |
| [Renter Payments Import](./renter-payments-import.md) | CSV spec, lease resolution, **per-payment grain + `mntdu`/credit (2026-10, §1.4)**, examples |
| [Opening Balance Semantics](./opening-balance-semantics.md) | Pre-window balances — the **`renter_opening_balances`** import (arrears invoice / on-ledger credit), §0 |
| [Owner Disbursements Import](./owner-disbursements-import.md) | CSV spec, owner/property resolution, commission handling |
| [Expenses Import](./expenses-import.md) | CSV spec, vendor auto-creation, bearer linking |
| [Mapping Script Guide](./mapping-script-guide.md) | Generic ETL framework for transforming legacy data to MAAGI format |
| [Baseline Reconciliation — Script (Proposal B)](./baseline-reconciliation-reports-script.md) | Lighter ops-script alternative: SQL views + shell script for short-term reconciliation needs |
| [Agency Roll-Up Reports — API (Proposal A, moved)](../../reporting/agency-financial-rollup-reports.md) | Migration baseline is one consumer of the broader agency-wide reporting endpoints (now under `docs/proposals/agency/reporting/`) |

## Quick Start

```
1. Export data from legacy system (renters, owners, leases, invoices, payments, pre-window balances)
2. Create a mapping config (JSON) that maps legacy column names → MAAGI columns
3. Run the transform script to generate MAAGI-format CSVs
4. Import in order: leases → invoices → renter_opening_balances → renter_payments → expenses → owner_disbursements
   (opening balances + invoices MUST precede payments — credits must be on-ledger and arrears present before payments/statements)
5. Verify totals match the legacy system
```

## Related

- Sample import ZIPs: `test/fixtures/sample-imports/`
- Existing bulk-import proposals: `docs/proposals/agency/bulk-import/`
- Entity resolvers: `docs/proposals/agency/bulk-import/general/entity-resolvers-and-renter-code.md`
