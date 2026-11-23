# Invoice Preview UI — Design Proposal

**Date:** 2026-05-05
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft — awaiting feedback"). Evidence: InvoicePreviewSection.vue + preview endpoints, commit 42053746. Tracked in docs/BACKLOG.md §B. |

## Problem

Agencies currently have no way to preview an invoice before it's generated as a PDF. The only flow is:

```
Click "Generate" → PDF created immediately → View PDF → If wrong, void and recreate
```

This is wasteful (generates unnecessary documents) and risky (agents may not notice errors until the invoice is sent to the renter). The backend already has an invoice preview endpoint (`GET /leases/:id/invoice-preview?month=YYYY-MM`) that returns itemized line items, arrears, and penalties — but no frontend UI consumes it.

### What agents need

1. **See what the invoice will contain** before committing — rent, fees, arrears, penalties, totals
2. **Override or adjust** line items — add a one-time charge, waive a late fee, adjust an amount
3. **Confirm and generate** — only then does the system create the PDF and invoice record

### Existing HTML preview capability

The system already supports HTML template previewing — `GenerateDocumentModal.vue` uses `<iframe :srcdoc="previewHtml">` to render the Handlebars template as HTML before PDF generation. The `DocumentGenerationService.GenerateDocument()` returns `HTMLPreview` in its response. **This will be reused, not built from scratch.**

---

## Current Flow

```
Payments Tab → "Enregistrer le Paiement" → RecordPaymentModal
                                            (shows flat amount, no breakdown)
```

The `GenerateInvoiceModal` (in `maagi-ui-final`) is a separate, more complex form that creates invoices via `POST /invoices`. It's not integrated into the lease detail payments tab.

---

## Alternative A: Collapsible Preview Section Above Payment Table (Recommended)

### Concept

Add a **"Créer Facture"** button next to the existing "Enregistrer le Paiement" button. Clicking it expands a **preview section** between the summary card and the payment table — the table stays visible below. The preview shows editable line items with a month picker. No modal, no new tab, minimal layout disruption.

### Visual — based on the current Payments tab layout

```
┌─────────────────────────────────────────────────────────────────────┐
│  📊 Résumé des paiements          Période: ☐ 01/2025 → ☐ 11/2026  │
│                                                                     │
│  TOTAL RESTANT DÛ         Arriérés: 1 800 000 F CFA                │
│  1 800 000 F CFA          Mois en cours: 400 000 F CFA             │
│  5 paiements en retard    Pénalités: 0 F CFA                       │
│                                                                     │
│  [===========================]  Taux de recouvrement        62.5%   │
│                                                                     │
│    8 / 12           0              3 000 000 F CFA                  │
│    Paiements reçus  Paiements en retard   Collecté                  │
│                                                                     │
│  Total mensuel: 400 000 F CFA                                       │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│  📋 Aperçu de la Facture                              [▲ Replier]  │
│                                                                     │
│  Mois de facturation: [Juin 2025 ▼]                                │
│                                                                     │
│  ┌──────────────────────────────────┬───────────┬──────────┐       │
│  │ DESCRIPTION                      │ MONTANT   │          │       │
│  ├──────────────────────────────────┼───────────┼──────────┤       │
│  │ ⚠ Impayés Jan 2025 - Mai 2025   │ 1 800 000 │          │       │
│  │ Loyer Juin 2025                  │ [ 675 000]│   ✏️     │       │
│  │ Maintenance                      │ [  15 000]│   ✏️ 🗑️  │       │
│  │ Pénalités de retard              │ [  45 000]│   ✏️ 🗑️  │       │
│  ├──────────────────────────────────┼───────────┼──────────┤       │
│  │                          Total:  │ 2 535 000 │ F CFA    │       │
│  └──────────────────────────────────┴───────────┴──────────┘       │
│                                                                     │
│  [+ Ajouter une ligne]                                             │
│                                                                     │
│  Notes: [________________________________]                          │
│                                                                     │
│      [Annuler]     [Aperçu PDF]     [Générer la Facture PDF]       │
└─────────────────────────────────────────────────────────────────────┘

  Tous les Statuts ▼                         [Enregistrer le Paiement]
                                              [Créer Facture ▲]
  ┌───────────────────────────────────────────────────────────────────┐
  │ DATE       STATUT  MONTANT DÛ   MONTANT PAYÉ  MÉTHODE  PAYÉ LE  │
  ├───────────────────────────────────────────────────────────────────┤
  │ 30 nov 25  paid    400 000 CFA  400 000 CFA   VB       6 avr 26 │
  │ 31 déc 25  paid    400 000 CFA  400 000 CFA   Wave     4 avr 26 │
  │ 31 jan 26  paid    400 000 CFA  400 000 CFA   MTN      4 avr 26 │
  └───────────────────────────────────────────────────────────────────┘
```

### Key design decisions

- **"Créer Facture" button** sits next to "Enregistrer le Paiement" in the existing button area — no layout change needed
- **Preview section** slides open between the summary card and the payment table — the table scrolls down but remains visible
- **"Aperçu PDF" button** opens the existing `GenerateDocumentModal` with `<iframe :srcdoc="previewHtml">` — **reuses** the existing HTML preview infrastructure, not built from scratch
- **"Générer la Facture PDF"** commits the invoice and generates the PDF

### User Flow

1. Agent is on **Lease Detail → Payments tab** (current view)
2. Clicks **"Créer Facture"** (new button, next to "Enregistrer le Paiement")
3. The **preview section** slides open with a month picker (defaults to next due month)
4. System calls `GET /leases/:id/invoice-preview?month=YYYY-MM`
5. Agent reviews line items:
   - **Arrears** — read-only, calculated from overdue payments
   - **Rent** — editable (input field, pre-filled with base rent)
   - **Recurring fees** — editable, removable (waive for this month)
   - **Penalties** — editable, removable (waive)
   - **Custom lines** — agent can add via "+ Ajouter une ligne"
6. Optionally clicks **"Aperçu PDF"** → opens the HTML-rendered invoice in the existing `GenerateDocumentModal` (iframe preview)
7. Clicks **"Générer la Facture PDF"** → creates invoice + PDF
8. Success toast → preview section collapses → payment table refreshes

### "Aperçu PDF" — Reusing Existing HTML Preview

The "Aperçu PDF" button calls the documents API to render the invoice template with the current (possibly edited) data, then opens the existing `GenerateDocumentModal` in preview mode:

```typescript
// Reuse existing flow from GenerateDocumentModal.vue:
const result = await documentTemplatesApi.generateDocument({
  document_type: 'invoice',
  entity_ref: `lease:${leaseId}`,
  data: previewDataWithOverrides, // merged with edits
  preview_only: true, // returns html_preview without creating a document
})
previewHtml.value = result.html_preview
// → opens iframe with :srcdoc="previewHtml"
```

This requires adding a `preview_only: true` option to the document generation endpoint (returns HTML without persisting). If that's too invasive, an alternative is to call the existing `renderHTML` path directly.

### Editing Capabilities

| Line Item | Edit Amount | Remove | Add |
|-----------|:-----------:|:------:|:---:|
| Arrears | No (calculated) | No | No |
| Base rent | Yes (input field) | No | No |
| Recurring fees | Yes (input field) | Yes (waive for this month) | No |
| Late penalties | Yes (input field) | Yes (waive) | No |
| Custom charges | Yes | Yes | Yes |
| Maintenance charges | No (from work orders) | No | No |

Overridden amounts show the original as strikethrough: ~~675 000~~ → 650 000

### Technical Implementation

**Frontend:**
- New component: `InvoicePreviewSection.vue` in `features/leases/components/`
- Toggled by a `showInvoicePreview` ref in `LeaseDetailView.vue`
- Uses `leaseApi.getLeaseInvoicePreview(leaseId, month)` (already exists)
- "Aperçu PDF" opens `GenerateDocumentModal` in preview-only mode (existing component)
- "Générer" calls `POST /invoices` with the final line items
- Local state: `editedItems: Map<number, { amount?: number, removed?: boolean }>`

**Backend:**
- Invoice preview endpoint already exists and returns correct data
- Optional: add `preview_only` flag to `POST /documents/generate` to get HTML without persisting (minor — check if the existing flow supports this)
- Invoice creation uses existing `POST /invoices`

**i18n keys needed:**
```
leases.invoice.createInvoice = "Create Invoice" / "Créer Facture"
leases.invoice.previewTitle = "Invoice Preview" / "Aperçu de la Facture"
leases.invoice.billingMonth = "Billing Month" / "Mois de facturation"
leases.invoice.arrears = "Unpaid Balance" / "Impayés"
leases.invoice.addLine = "Add a line" / "Ajouter une ligne"
leases.invoice.previewPdf = "Preview PDF" / "Aperçu PDF"
leases.invoice.generatePdf = "Generate Invoice PDF" / "Générer la Facture PDF"
leases.invoice.waive = "Waive" / "Annuler"
leases.invoice.originalAmount = "Original: {amount}" / "Original : {amount}"
leases.invoice.notes = "Notes" / "Notes"
leases.invoice.collapse = "Collapse" / "Replier"
```

### Pros
- Minimal disruption to existing layout — payment table stays visible
- Reuses existing HTML preview infrastructure (`GenerateDocumentModal` + iframe)
- Agent sees the data breakdown AND can preview the actual PDF layout
- Collapsible — doesn't permanently take space

### Cons
- Adds vertical height to the page (may push payment table below fold)
- Two-step preview (data table → PDF preview) adds a click vs. Alternative B's side-by-side

### Effort: ~8 hours

| Component | Effort |
|-----------|:------:|
| `InvoicePreviewSection.vue` (collapsible section) | 3h |
| Month picker + API integration | 1h |
| Inline editing (override amounts, add/remove lines) | 2h |
| Wire "Aperçu PDF" to existing GenerateDocumentModal | 30min |
| Confirm → create invoice + collapse | 1h |
| i18n (EN + FR) | 30min |

---

## Alternative B: Side-by-Side Modal with Live PDF Preview

### Concept

A **full-screen modal** with two panels: the left panel shows editable line items, the right panel shows a **live PDF preview** that updates as the agent makes changes. Similar to a document editor's print preview.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│  Facture — Juin 2025                                          [✕ Fermer]   │
│                                                                             │
│  ┌─────────────────────────────┐  ┌──────────────────────────────────────┐  │
│  │  Détails de la Facture      │  │  ┌────────────────────────────────┐  │  │
│  │                             │  │  │     AVIS D'ÉCHÉANCE            │  │  │
│  │  Mois: [Juin 2025 ▼]       │  │  │                                │  │  │
│  │                             │  │  │  Locataire: Ndzie C.M. Aboudi │  │  │
│  │  ┌────────────┬─────────┐  │  │  │  Code: R-ABCDE                │  │  │
│  │  │ Ligne      │ Montant │  │  │  │  Contrat: LSE-20260404-...    │  │  │
│  │  ├────────────┼─────────┤  │  │  │                                │  │  │
│  │  │ Impayés    │2 760 000│  │  │  │  ┌──────────┬───────┬───────┐ │  │  │
│  │  │ Loyer      │[675 000]│  │  │  │  │ Désign.  │ Loyer │ Total │ │  │  │
│  │  │ Maintenance│[ 15 000]│  │  │  │  ├──────────┼───────┼───────┤ │  │  │
│  │  │ Pénalités  │[ 60 000]│  │  │  │  │ Impayés  │2 760k │2 760k │ │  │  │
│  │  └────────────┴─────────┘  │  │  │  │ Juin 25  │  675k │  690k │ │  │  │
│  │                             │  │  │  │ Pénalité │       │   60k │ │  │  │
│  │  [+ Ajouter une ligne]     │  │  │  ├──────────┼───────┼───────┤ │  │  │
│  │                             │  │  │  │ TOTAL    │       │3 510k │ │  │  │
│  │  Notes:                     │  │  │  └──────────┴───────┴───────┘ │  │  │
│  │  [____________________]    │  │  │                                │  │  │
│  │                             │  │  │  Arrêté à la somme de:        │  │  │
│  │  ☐ Envoyer par email       │  │  │  Trois millions cinq cent...  │  │  │
│  │  ☐ Marquer comme envoyée   │  │  │                                │  │  │
│  │                             │  │  │  Service Comptabilité         │  │  │
│  │                             │  │  └────────────────────────────────┘  │  │
│  │  [Annuler] [Générer PDF]   │  │                                      │  │
│  └─────────────────────────────┘  └──────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

### User Flow

1. Agent clicks **"Créer Facture"** on the payments tab
2. Full-screen modal opens with month picker (defaults to current)
3. System calls the preview endpoint → populates left panel
4. **Left panel**: editable form with line items, amounts, notes, delivery options
5. **Right panel**: rendered invoice preview (HTML, not actual PDF) that updates live
6. Agent edits amounts, adds lines, adds notes — right panel reflects changes in real-time
7. Clicks **"Générer PDF"** → creates invoice + PDF
8. Optional: checkboxes for "Send by email" and "Mark as sent"

### Live Preview Rendering

The right panel renders the Handlebars invoice template directly in the browser using a lightweight client-side renderer. This gives the agent an accurate representation of the final PDF layout.

**Two approaches for the right panel:**

- **B1: Client-side Handlebars rendering** — download the template, render locally. Accurate but requires shipping the template to the frontend.
- **B2: Server-side HTML preview** — add a `GET /leases/:id/invoice-preview-html?month=YYYY-MM` endpoint that returns rendered HTML (same as PDF generation but without the PDF conversion step). The right panel is an `<iframe>` with the HTML.

**B2 is recommended** — it guarantees the preview matches the PDF exactly (same template, same server-side rendering). The endpoint already exists in spirit — `GenerateDocument` renders HTML before converting to PDF.

### Technical Implementation

**Backend (new endpoint for B2):**
```
GET /api/v1/rental/leases/:id/invoice-preview-html?month=YYYY-MM
```
Returns rendered HTML (the same HTML that gets converted to PDF). This requires:
- Calling the assembler to build template data
- Rendering the Handlebars template
- Returning the HTML string instead of generating a PDF

**Frontend:**
- New component: `InvoicePreviewModal.vue` (full-screen modal)
- Left panel: `InvoiceEditPanel.vue` (form with editable line items)
- Right panel: `<iframe :srcdoc="previewHtml">` — updates on every edit
- Debounced: re-fetches preview HTML 500ms after the last edit

**i18n:** Same keys as Alternative A, plus:
```
leases.invoice.livePreview = "Live Preview" / "Aperçu en direct"
leases.invoice.sendByEmail = "Send by email" / "Envoyer par email"
leases.invoice.markAsSent = "Mark as sent" / "Marquer comme envoyée"
```

### Pros
- Agent sees the **exact PDF layout** before generating — no surprises
- Professional feel — similar to accounting software (QuickBooks, Sage)
- Delivery options (email, mark sent) in the same flow
- Template branding (colors, logo) visible in preview

### Cons
- More complex to build (full-screen modal + iframe + debounced re-rendering)
- Requires a new backend endpoint for HTML preview (or client-side template rendering)
- Heavier on the server (re-renders HTML on every edit if using B2)
- May feel heavy for agencies that just need a quick invoice

### Effort: ~14 hours

| Component | Effort |
|-----------|:------:|
| Backend: HTML preview endpoint | 2h |
| `InvoicePreviewModal.vue` (modal shell) | 1h |
| `InvoiceEditPanel.vue` (left panel) | 3h |
| Right panel (iframe + debounced refresh) | 2h |
| Inline editing + line management | 2h |
| Confirm → create + delivery options | 2h |
| i18n (EN + FR) | 30min |
| Tests (Vitest) | 1.5h |

---

## Comparison

| Aspect | Alternative A (Collapsible Section) | Alternative B (Side-by-Side Modal) |
|--------|:---:|:---:|
| **Effort** | ~8h | ~14h |
| **PDF preview** | Yes — via "Aperçu PDF" button (reuses existing modal) | Yes — always visible side-by-side |
| **Editing** | Inline per-line in collapsible section | Form-based per-line in left panel |
| **Navigation** | Stays on page, payment table visible | Full-screen modal, hides everything |
| **Backend changes** | Minimal (optional `preview_only` flag) | New HTML preview endpoint |
| **Reuses existing code** | Yes — `GenerateDocumentModal` + `<iframe :srcdoc>` | Partially — same iframe pattern but new shell |
| **Mobile-friendly** | Yes (stacks vertically) | Poor (side-by-side doesn't fit) |
| **Layout impact** | Adds section between summary and table | None (modal overlays) |

---

## Recommendation

**Alternative A** — the collapsible section fits the current layout with minimal disruption. It reuses the existing `GenerateDocumentModal` for PDF preview (already built and tested). The agent gets both a data-oriented view (editable line items) and a PDF preview (via the "Aperçu PDF" button) without a full redesign.

Alternative B is better for agencies that generate invoices all day and want to see the PDF layout constantly — but that's a future optimization, not the first step.
