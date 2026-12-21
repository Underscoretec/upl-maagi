# MAAGI Legacy Data Transform

Transforms legacy CSV exports into MAAGI import format using a per-customer JSON mapping configuration. No external dependencies required -- uses Python 3.8+ stdlib only.

## Quick Start

```bash
# 1. Copy the mapping template and fill in customer details
cp mapping-template.json my-customer.json
# Edit my-customer.json: set customer name, cutoff_date, entity mappings

# 2. Run the transform
python transform.py \
  --config my-customer.json \
  --input legacy-payments.csv \
  --output-dir ./output/ \
  --type renter_payments

# 3. Check the outputs
#   ./output/renter-payments.csv          MAAGI-format CSV ready to import
#   ./output/renter-payments-report.json  Validation report with warnings
```

## CLI Arguments

| Argument | Required | Default | Description |
|----------|----------|---------|-------------|
| `--config` | Conditional | -- | Path to mapping config JSON. Required unless `--bundle`/`--owner-bundle` is used (in which case the column mapping inside `--config` is still consulted). |
| `--input` | Yes | -- | Path to legacy CSV file |
| `--output-dir` | Yes | -- | Directory for output files |
| `--type` | Yes | -- | One of: `renter_payments`, `owner_disbursements`, `expenses`, `invoices` |
| `--encoding` | No | `utf-8` | Input CSV encoding (handles BOM automatically) |
| `--delimiter` | No | `,` | CSV delimiter character (ignored when `--csv-dialect` is set) |
| `--csv-dialect` | No | -- | Preset dialect (e.g. `excel-fr` for semicolon-delimited UTF-8 BOM Butler files) |
| `--skip-rows` | No | `0` | Skip N raw lines before the header (Butler `Paiement_locataire_v4.csv` needs `--skip-rows 2`) |
| `--bundle` | No | -- | Path to **lease-export bundle CSV**. Used by `--type renter_payments` **and `--type invoices`** to auto-resolve a lease via the three-strategy resolver (legacy_lease_id → legacy_lease_number → renter+property/unit+date triangulation). The bundle carries `legacy_renter_id → renter_code`, so a source that only has the legacy renter id still yields a MAAGI `renter_code`/`lease_id`. Mutually exclusive with `--owner-bundle`. |
| `--owner-bundle` | No | -- | Path to **property-export bundle CSV**. Used by `--type owner_disbursements` and `--type expenses` to auto-resolve `legacy_owner_id`/`legacy_property_id` to MAAGI `owner_code`/`property_code`. Mutually exclusive with `--bundle`. |
| `--owners-bundle` | No | -- | Path to **owners-export bundle CSV** (from `GET /api/v1/owners?format=csv`). Optional but **strongly recommended** alongside `--owner-bundle`. When set, owner resolution is driven by this dedicated file instead of being scraped from property rows. Without it, owners whose properties are all in a non-managed status (terminated / sold / inactive) silently fall out of the bundle and any disbursement targeting them lands in unresolved. |

## Bundle pipelines

Two bundle pipelines exist; they're independent and use different inputs.

### `--bundle` (lease-export bundle, for `renter_payments` and `invoices`)

The bundle CSV is exported from MAAGI's lease export endpoint and carries the legacy IDs that were preserved during legacy import (`legacy_lease_id`, `legacy_lease_number`, `legacy_renter_id`, `legacy_property_id`, `legacy_unit_id`, `legacy_owner_id`) alongside the MAAGI `renter_code`, `lease_number`, `property_code`, and `unit_number`. The resolver tries three strategies in order:
1. Direct lookup by `legacy_lease_id`.
2. Direct lookup by `legacy_lease_number`.
3. Triangulation by `(legacy_renter_id, legacy_property_id/legacy_unit_id, date)`, narrowed by `legacy_unit_id` when available.

Because the bundle carries `legacy_renter_id → renter_code`, this is the recommended way to resolve a source file that only has the legacy renter id — no hand-built `entity_map` needed. It drives both `--type renter_payments` and `--type invoices` (see the [Bundle flow for invoices](#bundle-flow-for-invoices) subsection).

Outputs (`{type}` is `renter-payments` or `invoices`; the diagnostics keep the historical `payments` suffix for `renter_payments`):
- `{type}.csv` -- resolved rows ready for import
- `unresolved-{payments|invoices}.csv` -- rows that didn't match any lease
- `ambiguous-{payments|invoices}.csv` -- rows matching multiple leases (operator must disambiguate)
- `rejected-{payments|invoices}.csv` -- resolved rows that fail backend mandatory-field validation
- `{type}-report.json`

### `--owner-bundle` (property-export bundle, for `owner_disbursements` + `expenses`)

The bundle CSV is the MAAGI `/api/v1/properties/export.csv` output. It carries `owner_code`, `property_code`, plus `legacy_owner_id` and `legacy_property_id` columns populated by the legacy combo importer.

**Always export with `?include_all_statuses=true`.** Without that flag the export hides `inactive` / `terminated` / `sold` properties (operator default), which means owners whose properties are ALL in a non-managed state vanish from the bundle entirely — their `legacy_owner_id` lookup fails and any `owner_disbursement` rows for them get rejected. The flag is harmless for the migration use case; the bundle is only consumed by the script, never displayed to end-users.

Resolution is two-strategy and per-row:
- `owner_disbursements`: `legacy_owner_id → owner_code` (written to the new `owner_code` column; `owner_email` is dropped on hit) and `legacy_property_id → property_code` (written to `property_id`).
- `expenses`: `legacy_owner_id → owner_code` (written to `bearer_identifier`, only when `bearer_type=owner`) and `legacy_property_id → property_code` (written to `property_reference`).

On a miss, the legacy value falls through (so an email-shaped legacy ID still works via the backend's email-fallback path), and the row is surfaced to `unresolved-{type}.csv` so the operator can backfill the bundle and re-run.

Outputs:
- `{type}.csv` -- resolved rows
- `unresolved-{type}.csv` -- rows where auto-link failed (still imported via fallback)
- `rejected-{type}.csv` -- rows that fail mandatory-field validation
- `{type}-report.json`

This pipeline supports the **soft transition** introduced in the backend: `owner_code` is the preferred stable identifier, but `owner_email` continues to work so existing customer pipelines aren't broken. The backend logs a `DEPRECATION:` line when an import row uses email; the script writes `owner_code` whenever the bundle has it, so customers with the bundle in place will silence those logs automatically.

### Example: owner_disbursements with --owner-bundle

```bash
# 1. Export the property bundle from MAAGI (one time per import session).
#    The `?include_all_statuses=true` flag is mandatory for migration:
#    without it the export hides terminated/inactive/sold properties, which
#    makes owners whose properties are all in those states invisible to the
#    bundle resolver and breaks legacy_owner_id lookups for them.
curl -H "Authorization: Bearer $TOKEN" \
  "https://api.maagi.local/api/v1/properties/export.csv?include_all_statuses=true" > properties_bundle.csv

# 2. Export the owners bundle from MAAGI (recommended — provides authoritative
#    legacy_owner_id → owner_code resolution independent of property graph).
#    Uses the unified `GET /owners?format=csv` endpoint — same filter params
#    as the JSON list endpoint (search / status / verification_status /
#    id_verification_status) apply to the CSV output too. Pagination is
#    handled server-side; the response is the FULL filtered set.
curl -H "Authorization: Bearer $TOKEN" \
  "https://api.maagi.local/api/v1/owners?format=csv" > owners_bundle.csv

# 3. Run the transform with both bundles
python transform.py \
  --config my-customer.json \
  --owner-bundle properties_bundle.csv \
  --owners-bundle owners_bundle.csv \
  --input legacy-disbursements.csv \
  --output-dir ./output/ \
  --type owner_disbursements
```

## Config File Format

The mapping JSON has these sections:

### `customer`

Basic info: name, legacy system, default currency, and the cutoff date for opening balance calculation.

### `entity_map`

Maps legacy IDs to MAAGI identifiers. Three sub-sections:

- **renters** -- legacy renter/tenant ID to MAAGI `renter_code` (and optionally `lease_number`, `property_code`, `unit_number`)
- **owners** -- legacy owner ID to MAAGI `owner_email` and `property_code`
- **properties** -- legacy property ID to MAAGI `property_code`

### `renter_payments` / `owner_disbursements` / `expenses`

Per-type configuration with:

- **columns** -- maps legacy column names to MAAGI column names, with optional `lookup`, `value_map`, `date_format`, and `scale` directives
- **defaults** -- values applied to every output row (e.g., `currency`, `skip_ledger`)
- **opening_balance** -- `enabled` (bool), `source` (`calculated` or `manual`)
- **commission_derivation** -- *(optional, owner\_disbursements only)* derives `commission_amount` and `commission_rate` from the disbursement balance equation when the source CSV does not carry a commission column. See below.

#### `commission_derivation` (D4 implied commission)

When the legacy CSV lacks a commission column, use this block to derive it from the five raw fields the source CSV carries. The formula is:

```
implied_commission = total_collected − expenses − deposit − net_disbursed + prior_balance
rate               = implied_commission / total_collected × 100
```

Edge guards: `total_collected = 0` → commission and rate set to 0 with no warning (zero-rent period); `implied < 0` or `rate > 100%` → commission and rate set to 0 with a fallback warning.

Example (for the KCRA `Paiement_Proprietaire_*.csv` shape):

```json
"owner_disbursements": {
  "columns": { /* ... */ },
  "defaults": { /* ... */ },
  "commission_derivation": {
    "method": "implied_from_balance_equation",
    "inputs": {
      "total_collected": "total_recouvre",
      "expenses":        "total_depense",
      "deposit":         "caution",
      "net_disbursed":   "solde_a_reverser",
      "prior_balance":   "solde_anciens_restant"
    }
  }
}
```

The five `inputs.*` values are the LEGACY column names in your CSV that play each role. When this block is present, the derived `commission_amount` / `commission_rate` OVERRIDE any value the regular `columns` block produced for those targets — so to keep the CSV clean, do not also list these source columns under `columns` with `target: commission_amount` / `commission_rate`.

When the block is omitted, behaviour is unchanged: commission flows from the source CSV via the regular `columns` mapping.

#### Inline legacy-invoice columns (`renter_payments`)

When the source carries the legacy invoice / rent-call (`appel de loyer`) that a payment settles, you can emit the inline invoice block so the renter-payment import **creates the legacy invoice AND correlates the payment against it** in one pass — no separate standalone-invoice import needed. Backend contract: the presence of a non-blank `invoice_legacy_id` on a row triggers the upsert + correlation; when it's blank the row stays payment-only. See `docs/proposals/agency/bulk-import/legacy-migration/renter-payments-import.md` §1.1.

Output columns (all optional; add them via the `columns` mapping):

| Output column | Meaning |
|---|---|
| `invoice_legacy_id` | Legacy invoice / appel number. **Correlation + idempotency key** (upsert is keyed on `(tenant, external_id)`). Blank ⇒ payment-only row. |
| `invoice_total` | Invoice total, whole units. Used when no `invoice_line_items`. |
| `invoice_line_items` | JSON array `[{code,label,kind,quantity,unit_price,amount}]`; itemised alternative to `invoice_total`. |
| `invoice_issue_date` / `invoice_due_date` | Invoice issue / due dates (`YYYY-MM-DD`). |
| `invoice_period_start` / `invoice_period_end` | Billed period. Emit a **valid** (start ≤ end) range. |
| `invoice_billing_role` | `first` \| `recurring` \| `renewal` \| `penalty` \| `adjustment` \| `ad_hoc`. Defaults to `recurring`. |

Two directives make the block easy to drive from one source date and reuse the first-payment composition:

- **Multi-target (array) mapping** — one source column can populate several output columns by giving it an array of mappings. e.g. map `montant_total_du` to both `amount_due` and `invoice_total`, or `date_appel` to `due_date` + `invoice_issue_date` + the derived period bounds.
- **`derive: month_start` / `month_end`** — replaces a date with the first/last day of its month, so a single appel date yields a clean monthly `invoice_period_start`/`invoice_period_end` (use this instead of an unreliable legacy period-end column that may pre-date the appel).
- **`line_items_assembly.also_emit_invoice_line_items: true`** — mirrors the composed first-payment `line_items` onto `invoice_line_items` so the created first invoice is itemised (deposit / prepaid rent / fees); recurring appels (no assembly) fall through to the single `invoice_total` line.

Example (KCRA `payments-mapping-v2.json`, condensed):

```json
"columns": {
  "numero_appel":     { "target": "invoice_legacy_id" },
  "montant_total_du": [ { "target": "amount_due" }, { "target": "invoice_total" } ],
  "date_appel": [
    { "target": "due_date",             "date_format": "YYYY-MM-DD" },
    { "target": "invoice_issue_date",   "date_format": "YYYY-MM-DD" },
    { "target": "invoice_period_start", "date_format": "YYYY-MM-DD", "derive": "month_start" },
    { "target": "invoice_period_end",   "date_format": "YYYY-MM-DD", "derive": "month_end" }
  ],
  "type_paiement": [
    { "target": "payment_kind",         "value_map": "payment_kinds" },
    { "target": "invoice_billing_role", "value_map": "billing_roles" }
  ]
}
```

Correlation notes:

- **Installments** — several payment rows may share one `invoice_legacy_id`. The first row creates the invoice; later rows correlate their payment against the same invoice (FIFO allocation). Keep `invoice_total` (the appel total) **identical** on every row of the group — the upsert keeps the first row's value.
- **Id mode** — whether the legacy number is preserved as the MAAGI invoice number or a fresh system number is generated (legacy id kept in `external_id`) is an **import-job option** (`legacy_invoice_id_mode`), not a mapping concern. For a re-import, `regenerate` is the safe default (avoids number collisions; correlation still runs off `external_id`).

#### `row_aggregation` (collapse N source rows into one invoice)

Some legacy exports carry **several rows per logical entity** — e.g. KCRA's V4 payment export has one row per *(rent-call, month)*, where a quarterly renter's single rent-call (`numero_appel`) spans three `periode_mois` rows. To create **one invoice per rent-call** (following the lease billing cycle) rather than one per month, add a `row_aggregation` block. It runs on the **raw rows before mapping/lease-resolution**, so all pipelines see the collapsed rows.

```json
"row_aggregation": {
  "group_key": "numero_appel",
  "ops": {
    "montant_total_du":         "max",
    "montant_total_loyer_paye": "sum",
    "datepaiement":             "max"
  },
  "emit": {
    "periode_mois_start": { "source": "periode_mois", "op": "min" },
    "periode_mois_end":   { "source": "periode_mois", "op": "max" }
  }
}
```

- `group_key` — the column that identifies one entity. Rows with a **blank** key are **not** grouped; each passes through unchanged (e.g. payments with no rent-call number → payment-only).
- `ops` — overwrite an existing column with its aggregate across the group: `sum` | `max` | `min` | `first`. Use `max(balance_due)` for the invoice total (the balance called, so real arrears survive), `sum(total_paid)` for the amount paid.
- `emit` — add **new** synthesized columns from an aggregate of a source column (typically `min`/`max` of the period date, so the invoice period spans `MIN(period)`→`MONTH_END(MAX(period))` when combined with `derive`).
- `max`/`min` compare numerically when every value parses as a number, else lexicographically (correct for ISO `YYYY-MM-DD` dates). Every non-aggregated column takes the first non-blank value in the group.

See `examples/kcra/payments-mapping-v4.json` for the full reference (one invoice per appel, `max(montant_total_du)` total, `sum(montant_total_loyer_paye)` paid, `min→max periode_mois` period).

### `invoices` (standalone Invoices import)

`--type invoices` transforms a legacy **Facture / avis d'échéance / appel de loyer** export into the standalone Invoices import file (backend `EntityTypeInvoices`). Run it **before** the payments import so payments can settle these invoices by reference. Unlike the inline block above (which rides on a payment row), this creates **one invoice per row** — including **unpaid** periods, which is how re-imported **arrears** get represented (an imported unpaid invoice carries its full `outstanding`).

Output columns: `legacy_invoice_id` (required), `lease_id` / `renter_code` (one required), `billing_role`, `issue_date` (required), `due_date`, `period_start`, `period_end`, `currency` (required), `total_amount` **or** `line_items`, `notes`.

**Composing `line_items`** — the `line_items_assembly` block with `"always": true` composes the `line_items` JSON from N amount columns on every row (no `payment_kind` gate). Components with a zero/blank amount are skipped, so a rent-only appel yields a single rent line. `kind` must be a valid financial `LineKind`: `rent` \| `deposit` \| `prepaid_rent` \| `fee` \| `discount` \| `penalty` \| `credit` \| `tax` \| `commission`. When `line_items` is present the backend itemises from it and ignores `total_amount` (kept as a fallback/report total).

**`period_end` must be the last day of the period** — in the AE Facture export `datefin` (period end) is stored as the **first of the month** (e.g. `2026-09-01`). Map it with `"derive": "month_end"` so it becomes the last day of that month (`2026-09-30`). `date_format` runs before `derive`, so `derive` always sees an ISO date. (`month_start` is the mirror directive for `period_start`.)

#### Bundle flow for invoices (default in `mapping-template.json`)

The Facture source carries only the **legacy** renter id (`iddem`), never the MAAGI `renter_code`. The recommended resolution reuses the same lease-export bundle that `renter_payments` uses — it already carries `legacy_renter_id → renter_code` (plus `legacy_unit_id`, `lease_number`, …). Map the legacy-id columns to the canonical `legacy_*` targets and pass `--bundle`. This block is present **verbatim** in `mapping-template.json`:

```json
"invoices": {
  "columns": {
    "numappel":        { "target": "legacy_invoice_id" },
    "iddem":           { "target": "legacy_renter_id" },
    "idbat":           { "target": "legacy_unit_id" },
    "id_proprietaire": { "target": "legacy_owner_id" },
    "datedb": [
      { "target": "issue_date",   "date_format": "YYYY-MM-DD" },
      { "target": "period_start", "date_format": "YYYY-MM-DD" }
    ],
    "dateappel":    { "target": "due_date",   "date_format": "YYYY-MM-DD" },
    "datefin":      { "target": "period_end", "date_format": "YYYY-MM-DD", "derive": "month_end" },
    "mnt_total_du": { "target": "total_amount" }
  },
  "defaults": { "currency": "XOF", "billing_role": "recurring" },
  "line_items_assembly": { "always": true, "components": [
    { "source": "mntloyer",  "code": "rent",    "label": "Loyer",    "kind": "rent" },
    { "source": "mntcharge", "code": "charge",  "label": "Charges",  "kind": "fee" },
    { "source": "penalite",  "code": "penalty", "label": "Penalite", "kind": "penalty" }
  ] }
}
```

> **Note:** the bundle resolver only reads columns whose `target` is a canonical `legacy_*` id (`legacy_renter_id`, `legacy_unit_id`, `legacy_owner_id`, `legacy_lease_id`, `legacy_lease_number`). Mapping `iddem → renter_code` with a `lookup` (the manual flow below) makes **every** row fail with `missing legacy_renter_id` under `--bundle`, because no `legacy_renter_id` is ever projected.

The resolver populates both `lease_id` (from the matched `lease_number`) and `renter_code` on every resolved row. `dateappel → due_date` (falling back to `issue_date`) anchors the lease-window date filter. Rows whose renter/unit can't be matched go to `unresolved-invoices.csv`; rows matching multiple leases go to `ambiguous-invoices.csv`; resolved rows missing a backend-mandatory field go to `rejected-invoices.csv`.

**What the operator supplies:** the lease-export bundle CSV (from MAAGI's `GET /api/v1/leases/export`), which carries `legacy_renter_id → renter_code`. No hand-built `entity_map` is needed.

The AE Facture export has 3 header lines (blank, English names, legacy DB names) — run with `--skip-rows 2` so the legacy names become the header. Rows with a blank renter id or non-positive total are routed to `rejected-invoices.csv`/`unresolved-invoices.csv` for the operator to fix.

```bash
# Bundle flow (default) — resolves renter_code + lease_id from the lease export
python transform.py --config mapping-template.json \
  --bundle lease_export.csv \
  --input 01-Facture_Aout23.csv --output-dir ./out --type invoices --skip-rows 2
```

**Example of the emitted `line_items` column** (the value that lands in the CSV cell):

```json
[{"code": "rent", "label": "Loyer", "quantity": 1, "unit_price": 180000, "amount": 180000, "kind": "rent"}]
```

and for a row carrying rent + charges (penalty 0 is skipped):

```json
[{"code": "rent", "label": "Loyer", "quantity": 1, "unit_price": 400000, "amount": 400000, "kind": "rent"},
 {"code": "charge", "label": "Charges", "quantity": 1, "unit_price": 10000, "amount": 10000, "kind": "fee"}]
```

#### Manual flow for invoices (small tenants, no bundle)

For a handful of renters you can skip the bundle and resolve `iddem` through a hand-built `entity_map.renters` (`legacy_id → renter_code`). Replace the `iddem` line with `{ "target": "renter_code", "lookup": "renters" }`, drop the `idbat`/`id_proprietaire` legacy-id lines, and run **without** `--bundle`:

```json
"invoices": {
  "columns": {
    "numappel":     { "target": "legacy_invoice_id" },
    "iddem":        { "target": "renter_code", "lookup": "renters" },
    "datedb": [
      { "target": "issue_date",   "date_format": "YYYY-MM-DD" },
      { "target": "period_start", "date_format": "YYYY-MM-DD" }
    ],
    "dateappel":    { "target": "due_date",   "date_format": "YYYY-MM-DD" },
    "datefin":      { "target": "period_end", "date_format": "YYYY-MM-DD", "derive": "month_end" },
    "mnt_total_du": { "target": "total_amount" }
  },
  "defaults": { "currency": "XOF", "billing_role": "recurring" },
  "line_items_assembly": { "always": true, "components": [
    { "source": "mntloyer",  "code": "rent",    "label": "Loyer",    "kind": "rent" },
    { "source": "mntcharge", "code": "charge",  "label": "Charges",  "kind": "fee" },
    { "source": "penalite",  "code": "penalty", "label": "Penalite", "kind": "penalty" }
  ] }
}
```

```bash
python transform.py --config facture-manual-mapping.json \
  --input 01-Facture_Aout23.csv --output-dir ./out --type invoices --skip-rows 2
```

### `value_maps`

Enum translation tables: `payment_status`, `payment_methods`, `payment_kinds` (legacy type → matcher kind), `billing_roles` (legacy type → invoice `BillingRole`), `disbursement_status`, `expense_categories`, `bearer_types`, `expense_status`.

## Creating Entity Mappings for a New Customer

1. Export renters and owners from MAAGI (via the API or admin UI)
2. Export the same from the legacy system
3. Match by name, email, or phone number
4. For renters with multiple leases, include `lease_number` or `property_code` + `unit_number` in the mapping
5. Add each match as an entry in `entity_map.renters.mappings` / `entity_map.owners.mappings`
6. Map legacy property references in `entity_map.properties.mappings`
7. Run the transform on a small sample first and check the report for unmapped entity warnings

## Opening Balances

When `opening_balance.source` is `calculated`, the script:

1. Groups rows by entity (renter or owner)
2. Sums amounts for rows before `cutoff_date`
3. Sets the computed balance on the first output row per entity
4. Only includes rows on or after `cutoff_date` in the output

When `opening_balance.source` is `manual`, provide balances in `opening_balance.balances` as a dict of legacy ID to amount.

## Checking the Files Before an Import

`preflight_check.py` reads each export file through its own mapping (the same reader and
date formats as `transform.py`) and reports what the import would reject or get wrong. It
looks at what a column is mapped to (`amount_paid`, `paid_date`, `legacy_owner_id`, ...),
not at the legacy column names, so it works for any agency's export. `reimport.sh` runs it
first on every file the run imports and stops on errors, before anything is changed
(`--skip-preflight` to bypass); the findings go to `examples/<tenant>/preflight-out/findings.csv`,
which can be sent to the agency to correct the export.

```bash
python3 scripts/legacy-migrate/preflight_check.py --hierarchy combo.csv \
  --file invoices invoices.csv invoices-mapping.json \
  --file renter_payments payments.csv payments-mapping.json \
  --file owner_disbursements payouts.csv disbursements-mapping.json \
  --report findings.csv            # --warn-only: exit 0 even with errors
```

| Severity | Finding |
|---|---|
| ERROR | A mapped column missing from the file (one of alternative columns is enough) |
| ERROR | An empty amount, date, reference or renter / owner id where the import needs one |
| ERROR | A date that does not parse, has an impossible year, or (paid, payout, expense dates) is after today |
| ERROR | A non-numeric amount |
| ERROR | One transaction reference on rows that differ in a mapped column (the import keeps one, the others are lost) |
| ERROR | An owner, renter, unit or property id not in the hierarchy file |
| WARN | Rows repeated with the same values in every mapped column (the import keeps one copy) |
| WARN | A month inside the file's period with far fewer rows than a typical month; rows dated outside that period |
| WARN | Negative amounts (not for opening balances, where a negative balance is a credit) |
| WARN | Hierarchy: owners with the same name under different ids; active leases with a 0% or blank commission rate |

## Payments Are Imported Against Invoices

`reimport.sh` always runs invoice-native: the combo creates invoice-mode leases with no
payment schedule, the invoices file is imported, and payments settle those invoices
(`entity_type=renter_payments_invoice`, recorded on `financial.payments`). The older
`renter_payments` import type, which wrote to `rental.rent_payments`, is retired and the table is
dropped. `--invoice-first` is still accepted and changes nothing. (The transform's
`--type renter_payments` names the file format, not the import type.)

## Validating an Import Before Go-Live

`reimport.sh` holds the agency's billing by default, so a re-import can be checked against
its files with nothing else in the database:

```bash
RECONCILE_TO=2026-09 bash scripts/legacy-migrate/reimport.sh ...                       # validation
RECONCILE_TO=2026-09 BILLING_STARTS=2027-01 bash scripts/legacy-migrate/reimport.sh ... # final, before go-live
```

- **Without `BILLING_STARTS`:** the reconciliation fills the gaps up to `RECONCILE_TO` and
  applies prepaid credit to those invoices only. Nothing is created after `RECONCILE_TO`: no
  go-live invoice, and the daily invoice run skips the agency. Credit left over stays with the
  renter.
- **With `BILLING_STARTS`:** MAAGI bills from that month (any later month). The months between
  `RECONCILE_TO` and `BILLING_STARTS` are never billed; the go-live period is issued when it
  comes due.

The choice is saved before any data loads as the agency setting `billing.go_live_month` (the
month, or `hold`), so the daily run never bills during the import. It is set only by the
import and is not shown in the agency's Settings.

**Payments that cover part of an invoice** pay the rent lines first, then the deposit, then
fees and charges, then penalties: a renter who pays 450,000 against 450,000 rent + 45,000
charges has paid the rent in full (the owner gets 405,000 at 10% commission) and still owes
the charges.

## Checking an Import Against Its Files

After `reimport.sh`, `reconcile-import.sh` compares what reached the database with the
transformed files it imported (`examples/<tenant>/*-out/*.csv`), and prints a money in /
money out summary of the tenant's ledger:

```bash
TENANT=kcra bash scripts/legacy-migrate/reconcile-import.sh            # report
TENANT=kcra bash scripts/legacy-migrate/reconcile-import.sh --strict   # exit 1 on any gap
TENANT=kcra bash scripts/legacy-migrate/reconcile-import.sh --json-out report.json
TENANT=butler TENANT_ID=<uuid> bash scripts/legacy-migrate/reconcile-import.sh --diff-csv butler-raw.csv
# Against a remote server (staging, production): the queries run there over SSH
DB_SSH=user@staging-host TENANT=butler TENANT_ID=<uuid> bash scripts/legacy-migrate/reconcile-import.sh --strict
```

With `DB_SSH`, each query runs on the remote host (`ssh` + `docker exec` into `DB_CONTAINER`,
default `maagi-postgres`), read-only, with the SQL sent on standard input; the raw files, the
report and the differences CSV stay on this machine. It needs key-based SSH. Set
`CONTAINER_CLI="sudo docker"` when the remote user needs sudo for Docker.

It reads the database through the Postgres container (`DB_CONTAINER`, default
`maagi-postgres-dev`; `CONTAINER_CLI` podman or docker) in a read-only transaction, so it
never changes data. The tenant is the one organization whose name contains `TENANT`, or
`TENANT_ID`. Import jobs are listed from the tenant's latest `legacy_combo` job
(`JOBS_SINCE` to change it).

| Section | Compares |
|---|---|
| Import jobs | Each job's counts, and its errors grouped by reason |
| Invoices | Each invoice by legacy id: present, same total |
| Renter opening balances | Owed balances with the `SOLDE-*` invoices; credits with the credit held up to the as-of date |
| Renter payments / First payments | Amount paid per invoice in the file with the payments on that invoice |
| Owner disbursements | Each paid-out row by reference with its disbursement; ledger payouts with no disbursement; implausible dates |
| Owner opening balances | Rows without an owner identity (a header not found), totals with the owner opening entries |
| Expenses | File total with the expenses in the database |
| Money in and out | Agency cash in, owner payouts, cash held, commission and fees, deposits, cash per month |
| Raw files: amounts billed | Per appel: rent × `periode`, charges × `periode` and the total of the raw invoices file (or the payments file, for an appel the invoices file misses) with the invoice's rent lines, fee lines and total |
| Raw files: amounts paid | Per appel: `montant_total_loyer_paye` summed over the payments with what was applied to the invoice plus the overpayment held as renter credit |
| Raw files: rent and charges paid | Per appel: `montantr` with the rent share the ledger posted on the allocations (owner leg + agency commission); `chargelocr` + `mntpenalite` with the agency fee revenue. An overpayment held as credit is not split, so an overpaid appel shows here too |
| Raw files: commission | Per appel: the hierarchy's `rental_commission_rate` (by renter + unit) × the rent share posted, with the commission posted |
| Raw files: opening balances | Per renter: positive `montant_reste` with the opening-balance invoices (`SOLDE-*` and `*-OB`), negative with the opening credit; per owner: the A2 `solde` (as the mapping signs it) with the owner opening entries |
| Raw files: appels missing / charges with no fee line | Appels of the raw files with no invoice; invoices whose raw row has charges but no fee line |
| Raw files: invoices not in the files | Invoices (other than opening balances) whose legacy id is in no file, or that MAAGI created: gap-filled ones up to `RECONCILE_TO` (default: the invoices file's last month) are listed, later ones are gaps; each is flagged when its period starts after the invoices file's last month |

Lines starting with `GAP` are differences to look at. A section is skipped when its file
doesn't exist; a note says when no import job used that file name.

The raw-file sections read the agency's own exports in `examples/<tenant>/` (the one file
matching `01-*`, `02-[Pp]aiements*`, `A1-*` or `02-Balance_Locataires*`, `A2-*`, `00-*`; set
`INVOICES_INPUT`, `PAYMENTS_INPUT`, `RENTER_OPENBAL_INPUT`, `OWNER_OPENBAL_INPUT`, `COMBO_INPUT`
when the name differs or several match) and take their column names from the mappings
(`*_CONFIG`, as for `reimport.sh`), falling back to the other agency's names (Butler
`monthly_rent` / `monthly_charge`, KCRA `mntloyer` / `mntcharge`). Differences are grouped by
renter, and every one is written to `examples/<tenant>/reconcile-out/raw-differences.csv`
(`--diff-csv` to change): check, legacy renter id, renter name, appel, period, item, file
amount, database amount, difference, note. `--strict` exits 1 on any of them.
The whole report, with every difference grouped by renter, is also written as Markdown to
`examples/<tenant>/reconcile-out/report.md` (`--md-out` to change).

### The agency data report

`reconcile-import.sh` also writes, next to `report.md`, a report the agency can act on:
`agency-data-report.fr.html` and `agency-data-report.en.html` (and the same as PDF when the
PDF renderer answers). `agency_data_report.py` reads the raw export files themselves and the
rows the import refused, and sorts what it finds into:

- **To correct in the export**: rows with shifted columns, invoice numbers used twice, invoices
  paid by another renter, payments for invoices missing from the export, overlapping leases,
  rows the import refused (in plain words), opening balances opposite to the first invoice's
  carry-over, empty owner balances.
- **To confirm by the agency**: opening balances that differ from the carry-over, months
  without an invoice, invoice numbers out of sequence, leases without a commission rate, one
  receipt for several payments, the same dated expense on several statements, statement lines
  the import could not place, rent paid on the owner's behalf, first payments the owner
  received directly.
- **How the import handled it**: line breaks typed inside a cell (exported as a lone carriage
  return, which would split the row in two; the conversion removes them), lines whose text
  contradicts their category (corrected by the agency's statement-line rules), invoices without
  an issue date, empty rows. Expenses are
  charged to the owner in `idpro`; an `idproprio` naming another owner is listed to confirm.

Each point names the file, the spreadsheet rows (the header and the rows above it are counted)
and what is expected. `reimport.sh --with-agency-report` writes both reports at the end of
the import, for the agency it imported into. For an import into a server other than this
machine, set `DB_SSH=<user>@<host>` so the check reads that server's database; without it
`reimport.sh` skips the check and prints its command. Every `reimport.sh` run saves the files it used to
`examples/<tenant>/reconcile-out/last-import.env`, so `TENANT=<tenant> bash
reconcile-import.sh` run later needs no other variable (any variable you set wins).
`--no-agency-report` skips the report. On its own:

```
python3 agency_data_report.py --raw-dir <export folder> --examples-dir examples/<tenant> \
  --out-dir /tmp/report --agency "Agency name" --reconcile-to 2026-09 \
  [--job-errors job_error_rows.csv] [--agency-rules statement-line-rules.json]
```

## Running Tests

```bash
cd scripts/legacy-migrate
python -m unittest test_transform -v
python -m unittest test_reconcile_import -v
python -m unittest test_preflight_check -v
```

Tests cover: column mapping, entity resolution, value mapping, date conversion, opening balance calculation, amount scaling, multi-lease renter mapping, unmapped entity warnings, full end-to-end transform, BOM handling, and CSV roundtrip.

## Statement lines (expense file) — `split_statement_lines.py`

`reimport.sh --with-expenses --statement-lines` splits the owner statement-line
file with the rules in `configs/reference/statement_line_rules/` (platform +
country) and the tenant's `statement-line-rules.json` (agency wording). Each
line becomes an expense, an owner payout, a historical loan payback, or a line
under review; agency charges are skipped. Run it on its own to see the split
before importing:

```
python3 split_statement_lines.py --input examples/kcra/03-Depenses-Proprietaires_Jan01_Aout31-v2.csv \
  --output-dir /tmp/lines --skip-rows 2 --period-start 2026-01-01 \
  --statements examples/kcra/04-Reversements_Proprietaires_Jan01-Aout31.csv \
  --agency-rules examples/kcra/statement-line-rules.json
```

It prints the count and amount per output and the review reasons. Names on
lines never become vendors.

The export's own expense category (`categorie_depense`, `--col-category`)
decides what a line is; the description only fills in the cost category, the
channel and the recipient, and decides on its own for "autre" or a blank
category. The platform mapping is in `source_categories` in
`configs/reference/statement_line_rules/platform.json`.

When an agency filed lines under the wrong category, fix it in its
`statement-line-rules.json`, not in the platform file. An entry with
`when_description` applies only to lines whose description matches, and agency
entries are checked first. For example, KCRA filed some transfers to an owner's
bank account under Provision:

```json
"source_categories": [
  {"labels": ["Provision"], "when_description": ["montant [àa] virer sur compte"], "purpose": "payout"}
]
```

Ask the agency to file such lines under Versement in future exports.
