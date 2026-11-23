# Avis / invoice template update — "Credit carried forward" line (#494)

> **Manual template update reference.** The avis/invoice documents render from
> **DB-stored, per-tenant, customized Handlebars templates**
> (`documents_management.templates` + `template_versions`). These are heterogeneous
> (div-based system default vs. table-based "Modern" variants), so a single
> migration `REPLACE` cannot safely fit all shapes. The **code** change below is
> live (the assembler now emits the data); the **template HTML** must be updated
> **manually** per template using the snippets here.

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-14 | 0.4 | Dropped the "Avoir disponible" (creditBalance) line from the avis (confusing/duplicative); the "somme arrêtée" words line now reports the net balance due via new assembler key `netTotalInWords` (fully-settled → "zéro Francs CFA"). Updated `.hbs` + KCRA DB template; render-verified. |
| 2026-10-14 | 0.3 | **Corrected the target template**: the avis renders `document_type = renter_statement` (`renter_statement_modern.hbs`), not `invoice`. Added the block to `renter_statement_modern.hbs` + patched KCRA's live `Renter Statement — Modern` (`0b19a1b4`); render-verified against invoice `a9f0372c` (Net à payer 0 = invoice balance due). |
| 2026-10-14 | 0.2 | New data contract: `currentPaid`/`hasCurrentPaid` + `netTotalDue` (net of settled) + `creditBalance` informational; updated Snippet A rows (Déjà réglé / Net à payer / Avoir disponible). |
| 2026-10-13 | 0.1 | Initial. Code emits `creditBalance`/`hasCreditBalance`/`netTotalDue`; documents the Handlebars block (EN/FR), anchors, and affected templates. |

## What the code already provides

`RentalInvoiceAssembler.AssembleData` (branch `feat/invoice-schedule-reconciliation`,
commit `a4fc13733`) now adds these template variables for every avis/invoice:

| Variable | Meaning | Notes |
|---|---|---|
| `data.creditBalance` | Renter's **standing** credit balance (minor units) | 0 when none; the carried-forward overpayment |
| `data.hasCreditBalance` | `true` when `creditBalance > 0` | gate the block on this |
| `data.netTotalDue` | `data.total − data.creditBalance`, clamped ≥ 0 | "Net to pay" |

Terminology (locked): **EN** "Credit carried forward (overpayment)" / "Net to pay";
**FR** "Avoir reporté (trop-perçu)" / "Net à payer". Avoid "Paid by credit / Payé par
crédit" (reads as credit card).

> **Tax line (#499):** the avis templates already gate tax on `{{#if data.taxAmount}}`
> and the assembler never sets `taxAmount`, so **no tax line renders on the avis** —
> nothing to change there. (The web invoice-detail screen is handled in code via
> `show_tax_line`.)

## Data contract (updated)

The assembler emits, for the current period: `currentPaid`/`hasCurrentPaid`
(amount already settled on this invoice — cash + applied credit), `netTotalDue`
(= gross total − currentPaid, so the avis "to pay now" matches the invoice's
outstanding), and `netTotalInWords` (netTotalDue spelled out — the "somme arrêtée"
line reports the **balance due**, so a fully-settled period reads "zéro Francs CFA").

`creditBalance`/`hasCreditBalance` are still emitted but **no longer rendered** on the
avis: the renter's standing credit coincidentally equalled the invoice total on the
first live case and read as confusing/duplicative, so the "Avoir disponible" line was
dropped (per user). Keep the keys for any future surface that genuinely needs the
running credit balance.

## Snippet A — table-based templates ("Modern" variants, e.g. KCRA), FR

Insert **after** the "Montant Total" `</tr>` and **before** `</tbody>` in the
line-items table (5-column: label + rent + charges + penalties + total):

```handlebars
{{#if data.hasCurrentPaid}}
<tr class="total-row">
  <td colspan="4">D&eacute;j&agrave; r&eacute;gl&eacute; (esp&egrave;ces / avoir)</td>
  <td class="amount">- {{formatCurrency data.currentPaid data.currency}}</td>
</tr>
<tr class="total-row">
  <td colspan="4">Net &agrave; payer</td>
  <td class="amount">{{formatCurrency data.netTotalDue data.currency}}</td>
</tr>
{{/if}}
```

And the "somme arrêtée" words line reports the **net** due, not the gross total:

```handlebars
Net &agrave; payer arr&ecirc;t&eacute; &agrave; la somme de : <strong>{{data.netTotalInWords}}</strong>
```

Anchor (the unique point to insert the total rows before):

```handlebars
          <td class="amount">{{formatCurrency data.total data.currency}}</td>
        </tr>
      </tbody>
```

## Snippet B — div-based templates (system default, EN)

Insert **after** the `Total:` `totals-row` and **before** `{{#if data.amountPaid}}`:

```handlebars
{{#if data.hasCreditBalance}}
<div class="totals-row">
    <span>Credit carried forward (overpayment):</span>
    <span>-{{formatCurrency data.creditBalance data.currency}}</span>
</div>
<div class="totals-row total">
    <span>Net to pay:</span>
    <span>{{formatCurrency data.netTotalDue data.currency}}</span>
</div>
{{/if}}
```

## Which template actually renders the avis (important)

The avis preview and the persisted avis PDF both render **`document_type =
renter_statement`** — `InvoiceService.renderInvoiceHTML`/`generateInvoicePDF` set
`DocumentType: documentsDomain.TypeRenterStatement` (see
`internal/modules/financial/application/services/invoice_service_render.go`). So the
template that MUST carry this block is each tenant's default **renter-statement**
template (source `renter_statement_modern.hbs`), NOT the `invoice`-type template.
The `invoice`-type template only drives the (still-disabled) "Invoice document"
preview option; patching it is harmless but not what fixes the avis.

## Affected templates

Per-tenant, DB-stored. Apply Snippet A (table) or B (div) to match the template's
totals structure. Verify Handlebars stays balanced (`{{#if}}` count == `{{/if}}`
count) and update **both** the `templates` row and its latest `template_versions` row.

| Tenant | Template (`document_type`) | Status |
|---|---|---|
| KCRA Homes (`d0cfb0c3…`) | `Renter Statement — Modern` (`0b19a1b4…`, `renter_statement`) — **the avis** | **Patched in-DB (Snippet A, FR)** — templates + version rows; render-verified live |
| KCRA Homes (`d0cfb0c3…`) | `Rental Invoice — Modern` (`02a2837f…`, `invoice`) | Patched (future "Invoice document" preview) |
| System (`00000000…001`) | default `renter_statement` + `invoice` | Pending (Snippet B, EN) |
| Other tenants | various `renter_statement` / `Modern` | Pending — apply matching snippet |

## Go-forward for NEW tenants

New tenants receive their "Modern" templates from the **tenant onboarding template
library** (`renter_statement_modern.hbs` et al.), not from the applied seed migration
(`20260319000004_seed_default_document_templates.sql` — which is already applied and
will not re-run). `renter_statement_modern.hbs` now carries the block, so new tenants
get the line automatically; re-uploading it refreshes an existing tenant's template.

## Verification

No local HTML→PDF renderer (no gotenberg container), so render-verify in an
environment that has one. Component-level: the assembler emits the data
(unit test `TestRentalInvoiceAssembler_AssembleData_CreditCarriedForward`), and the
patched template HTML contains the block with balanced conditionals.
