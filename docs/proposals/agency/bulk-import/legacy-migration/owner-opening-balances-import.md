# Owner Opening Balances Import (`owner_opening_balances`)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-30 | Initial design (resolved, build-ready). A dedicated import type to seed each owner's pre-window balance from the A2 "solde propriétaires" file, mirroring `renter_opening_balances`. Deferred-build (design captured before implementation). |
| 0.2 | 2026-10-31 | **Built.** `EntityTypeOwnerOpeningBalances` + `ownerOpeningBalanceStrategy` on the generic `OpeningBalanceImportProcessor` (owner resolved server-side via `legacy_owner_id`, else `owner_code`/`owner_email`); `OwnerOpeningBalanceSeeder` posting via `OwnerAccountService.PostCredit`/`PostDebit` (category `opening_balance`, source_type `owner_opening_balance`); bootstrap wiring + registration; `transform.py --type owner_opening_balances` (choices + output schema; `scale:-1` sign inversion, generic/no special handler); `reimport.sh --with-owner-balances` (after disbursements); `mapping-template.json` block. Strategy unit test (sign routing + zero-skip + owner resolution) + transform smoke (A2 sign inversion/zero-skip/date) green. Idempotency via the re-import wipe. |

## Problem

The re-import seeds renter pre-window balances (`A1` → `renter_opening_balances`) but has **no path for owner pre-window balances** (the `A2` "solde propriétaires" file). Today an owner's opening balance is only *derived* from disbursements (mapping-script-guide §4). We want to import the authoritative A2 `solde` directly, so each owner's go-forward balance starts correct.

## Source — A2 (`A2-solde-proprietaires.csv`)

Header (after `--skip-rows 2`):
`idpro, Propriétaire, Montant recouvré, Dépenses propriétaire, Commission, Net propriétaire, Montant reversé, Mode de reversement, Date, solde`

`solde = Net propriétaire − Montant reversé` = **what the agency still owes the owner** (undisbursed net). In the KCRA dry-run, most rows are `0` (fully disbursed); e.g. `ASQUET` has `solde=810000` (undisbursed). A negative solde would mean the owner owes the agency.

## Design

### 1. A new strategy on the existing generic processor

`owner_opening_balances` is a new `PartyOpeningBalanceStrategy` (`ownerOpeningBalanceStrategy`) on the **existing** `OpeningBalanceImportProcessor` — not a new processor — exactly as the renter strategy is. It implements:

- `EntityType()` → `EntityTypeOwnerOpeningBalances` (new constant `"owner_opening_balances"`).
- `PartyFields()` → `owner_code` / `owner_email` / `legacy_owner_id` (at least one required).
- `ResolveParty()` → resolves the owner (by owner id/email, or `legacy_owner_id` via `owner.owners.metadata->>'legacy_owner_id'` once internal legacy-id resolution lands — see [`internal-legacy-id-resolution.md`](./internal-legacy-id-resolution.md)).
- `SeedCredit()` → agency owes owner → `OwnerAccountService.PostCredit`.
- `SeedObligation()` → owner owes agency → `OwnerAccountService.PostDebit`.

### 2. Owner-side posting (the seeder)

Post via `OwnerAccountService.PostCredit` / `PostDebit` — the **sole balance authority** (`postCreditAltB`: `manual_adjustment` category, row-locked `owner_accounts.balance` update). A thin `OwnerOpeningBalanceSeeder` port (implemented in bootstrap over `OwnerAccountService`) resolves the owner's financial account and posts:

- `category = "opening_balance"`, `source_type = "owner_opening_balance"`, `occurred_at = as_of_date`, a deterministic `source_id` from the legacy ref.
- Credit (agency owes owner) **increases** the owner balance; Debit (owner owes agency) **decreases** it.

### 3. Sign convention (settled from the A2 data)

The generic processor routes a **positive** `balance` → `SeedObligation` (party owes us) and **negative** → `SeedCredit` (we owe party). A2's `solde` is the opposite sign (positive = agency owes owner), so **the transform negates it**: `balance = −solde`. Then:

| A2 `solde` | meaning | emitted `balance` | strategy | effect |
|---|---|---|---|---|
| `> 0` | agency owes owner | `< 0` | `SeedCredit` | PostCredit → owner balance ↑ |
| `< 0` | owner owes agency | `> 0` | `SeedObligation` | PostDebit → owner balance ↓ |
| `0` | settled | `0` | skipped | no-op |

### 4. Transform type

Add `owner_opening_balances` to `transform.py --type` choices + its handler (mirror `renter_opening_balances`, resolved via the owner/property bundle — or internally once legacy-id resolution lands). Column mapping for A2: `idpro → legacy_owner_id`, `solde → balance` (**`scale: -1`**), `Date → as_of_date`, `Propriétaire → notes`/name. Config is a per-customer file under the gitignored `examples/<customer>/` (e.g. `owner-balance-mapping.json`).

### 5. Dispatch + template

- Entity-type constant in `import/domain/value_objects.go` (+ the `IsValid`/`ValidEntityTypes` switches + the value-objects test).
- Orchestrator mapping (`import_orchestrator_jobs.go` / `_events.go`) + the `ImportJobType("owner_opening_balances")` registration.
- Bootstrap: construct `ownerOpeningBalanceStrategy` + wire the seeder over `OwnerAccountService`; register the processor.
- `reimport.sh`: `--with-owner-balances` flag + `OWNERBAL_INPUT`/`OWNERBAL_CONFIG` (default A2), after disbursements.
- Template block in `mapping-template.json`.

## Idempotency

Relies on the re-import **wipe** (`clear_tenant_data.sh` clears `financial.ledger_entries` + `financial.owner_accounts`), so a full re-import starts from a clean balance — same model as the rest of the re-import. A `--skip-clean` re-run would double-post; if that becomes a need, add an existence guard keyed on `source_type='owner_opening_balance'` + the deterministic `source_id` (mirrors the renter seeder's ref-based idempotency).

## Ordering

Run **after** owner disbursements (so the period's disbursements exist) and as part of the opening-balance phase, before the go-forward statements/payouts are computed.

## Test plan

- Strategy unit test: positive solde → SeedCredit (PostCredit), negative → SeedObligation (PostDebit), zero → skipped; owner resolution by each ref.
- Transform validation against the real A2 dry-run file (sign negation, zero-skip, date parse).
- Integration: seed an owner opening balance → `owner_accounts.balance` reflects it; re-import wipe + re-seed is clean.

## Out of scope

The derived owner opening balance (from disbursements, §4 of the mapping guide) stays as the fallback for tenants without an A2 file; this import is the authoritative path when A2 is provided.
