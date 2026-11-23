# Agency Reporting Proposals

**Date:** 2026-05-08
**Status:** Living folder

Proposals related to agency-facing reporting, analytics, and aggregation endpoints. The shared concern: agencies need cross-cutting roll-ups (per-owner, per-renter, per-bearer × year) that today's per-entity endpoints don't provide.

## Documents

| Document | Purpose |
|----------|---------|
| [Reporting Endpoint Inventory](./reporting-endpoint-inventory.md) | Catalogue of every reporting/analytics/aggregation HTTP endpoint across the codebase. Reference document — search this before adding a new "give me totals for X" endpoint. |
| [Agency Financial Roll-Up Reports](./agency-financial-rollup-reports.md) | Three new endpoints under `/api/v1/analytics/agency/*` that produce per-renter / per-owner / per-bearer totals broken down by year. Serves migration reconciliation, year-end reviews, owner statements, audits, and tax filing input from one shape. |
| [CSV Export Consistency](./csv-export-consistency.md) | Refines the agency roll-up reports proposal: unifies the server-side `format=csv` output with the client-side **Export CSV** button on the JSON view. Per-report column specs, locale-aware headers, lease-grain coverage, single source of truth. |

## Related

- [Migration baseline — script alternative](../bulk-import/legacy-migration/baseline-reconciliation-reports-script.md) — the lighter SQL-views + shell-script approach for short-term reconciliation needs.
- [Migration overview](../bulk-import/legacy-migration/migration-overview.md) — verification checklist that consumes these reports.
