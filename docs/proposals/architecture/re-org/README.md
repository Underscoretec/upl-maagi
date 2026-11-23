# MAAGI Backend — Codebase Reorganization

This folder holds the modular-monolith reorganization discussion. It is split into two kinds of
document so there is no confusion between **the proposals** (what we recommend doing) and **the
supporting analysis** (the grounded reviews the proposals are built on).

## Proposals (this folder root)

Read in this order:

1. [`codebase-reorganization.md`](./codebase-reorganization.md) — the **original** reorg guidance
   (target module shape, ports & adapters, wiring, sub-context splits, `identity` grouping, boundary
   enforcement).
2. [`codebase-reorganization-counter-proposal.md`](./codebase-reorganization-counter-proposal.md) —
   the **counter-proposal**: agrees with the diagnosis, disagrees on strategy/sequencing (ratchet-first,
   selective ports, split files not boundaries), and adds the **ConnectRPC / transport** assessment.
3. [`reorg-implementation-plan.md`](./reorg-implementation-plan.md) — the **implementation plan**:
   workstreams 0/A–I with acceptance criteria, the expanded god-file decomposition, the
   critical-analysis/security reconciliation, and the ConnectRPC dependency chain.

## Supporting analysis ([`analysis/`](./analysis/))

Inputs/findings the proposals cite — reviews and inventories, not recommendations to schedule here:

| File | What it is |
|---|---|
| [`analysis/critical-analysis.md`](./analysis/critical-analysis.md) | Manageability / performance / security review (the C/S/P findings). |
| [`analysis/api-surface.md`](./analysis/api-surface.md) | HTTP + gRPC surface, API-plane taxonomy, `/me` scoping, pagination. |
| [`analysis/security.md`](./analysis/security.md) | System-wide security map + risk register (S1–S11). |
| [`analysis/security-definer-catalog.md`](./analysis/security-definer-catalog.md) | Authoritative inventory of the **24** `SECURITY DEFINER` functions + hardening checklist. |
| [`analysis/rls-catalog.md`](./analysis/rls-catalog.md) | RLS posture (**151 enabled / 141 forced / 319 policies**) + coverage audit. |
| [`analysis/database-schema.md`](./analysis/database-schema.md) | Schema/DDL analysis (drift, money types, seed-in-migrations, dual columns). |
| [`analysis/observability.md`](./analysis/observability.md) | Tracing / metrics / logging / health posture. |

## Related (separate, pre-existing)

- [`../bounded-contexts/bounded-contexts-review-and-applicability.md`](../bounded-contexts/bounded-contexts-review-and-applicability.md)
  — a **pre-existing, independent** review (2026-08) of an external DDD context-map. It predates this
  reorg and lives in its own folder, **not** among this reorg's inputs; the counter-proposal cites it
  only as independent corroboration.

## Convention

- **New recommendations** go in a proposal doc (root).
- **New reviews/inventories** go in `analysis/`.
- Every doc carries a Revision History table at the top.
