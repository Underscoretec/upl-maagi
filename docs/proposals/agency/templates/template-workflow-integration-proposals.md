# Template-Workflow Integration — 3 Proposals

**Status:** Proposal  
**Date:** 2026-04-19  
**Author:** Engineering

---

## Revision History

| Rev | Date | Changes |
|-----|------|---------|
| 1.0 | 2026-04-19 | Initial 3 proposals (A: Profiles, B: Rules, C: Smart Defaults) with comparison matrix and recommendation |
| 1.1 | 2026-04-19 | Added template inventory (14 existing + 10 missing), usage map per proposal, and template lifecycle simplification section |
| 1.2 | 2026-04-19 | Clarified classic vs modern as design versions not variants. Added workflow stage document outputs tied to existing `GET /api/v1/admin/workflow-definitions`. Mapped data assembler availability per stage. Defined extension model for agencies. Updated recommendation to Proposal C + Workflow Document Outputs |
| 1.3 | 2026-04-19 | Clarified TemplateID semantics, owner payout statement trigger, first invoice CI-specific 2-month rule via regulatory config, scheduled documents as a 4th trigger type, template version selection |
| 1.4 | 2026-04-24 | Clarified on-demand variant selection (one or both), template upload changes vs current, and default template storage strategy |
| 1.5 | 2026-04-24 | Marked template lifecycle simplification as implemented. Clarified two-step UX: template library (manage templates) vs workflow document outputs (bind to stages). Removed UUID from template list UI. Added Q9-Q11 |
| 1.6 | 2026-04-25 | UX redesign: two alternate designs for combining workflow stage toggles with document outputs in a single unified view. Recommendation: Design A (inline expansion). Added Q12 |
| 1.7 | 2026-04-25 | In-context document presentation during workflow transitions. Documents section on prospect detail + post-transition document notification with View/Download/Send. Added Q13 |

## Problem Statement

MAAGI has a robust template system (14+ Handlebars templates) and a clean workflow engine,
but they operate independently. Three key gaps:

1. **No template variant selection** — agencies upload multiple variants (plain vs stamped
   receipt) but can't choose which to generate. Only one `is_default` template per document
   type is used.

2. **Proforma and first invoice templates are orphaned** — templates exist in the database
   but no workflow stage triggers their generation. The prospect pipeline has stages like
   `approved` and `lease_created` where these should auto-generate.

3. **No workflow-to-template binding** — event handlers hardcode the document type (e.g.,
   `TypeReceipt` for payment) but don't consider which template variant to use or allow
   agencies to configure the mapping.

### Current Architecture

**Template selection** (`getTemplate()` in `document_generation_service.go`):
1. Explicit `TemplateID` in request → use it
2. Else → `templateRepo.GetDefault(tenantID, documentType)` → tenant default, then system default

**Event-driven generation** (3 handlers in `rental_event_handlers.go`):
- `rental.payment.received` → receipt (gated by `AutoReceiptOnPayment`)
- `rental.lease.activated` → invoice (gated by `AutoInvoiceOnLeaseActivation`)
- `rental.payment.overdue` → notice (gated by `AutoOverdueNotice`)

**What exists but isn't connected:**
- `Category` field on templates (values: default, luxury, budget) — filtering is commented out
- `BrandSettings` has `StampURL`, `StampWidth`, `StampHeight` — no logic to auto-select stamped
- `TypeProposalInvoice` document type — no event triggers it
- 14 template files including proforma, premiere facture, stamped variants — uploaded but not selectable
- Prospect pipeline has 14 stages — no stage transition events published for document generation

---

## Template Inventory — Existing + Missing

### Existing Templates (14 .hbs files)

| Template | Document Type | Variant | Trigger Event | Status |
|----------|:------------:|:-------:|:-------------:|:------:|
| `rent_receipt.hbs` | receipt | classic | `payment.received` | Active |
| `rent_receipt_modern.hbs` | receipt | modern | `payment.received` | Active |
| `rent_receipt_stamped.hbs` | receipt | classic+stamp | `payment.received` | Active |
| `rent_receipt_modern_stamped.hbs` | receipt | modern+stamp | `payment.received` | Active |
| `rental_invoice.hbs` | invoice | classic | `lease.activated` / monthly batch | Active |
| `rental_invoice_modern.hbs` | invoice | modern | `lease.activated` / monthly batch | Active |
| `facture_proforma.hbs` | proposal_invoice | classic | **None** — orphaned | Unused |
| `facture_proforma_modern.hbs` | proposal_invoice | modern | **None** — orphaned | Unused |
| `facture_proforma_modern_stamped.hbs` | proposal_invoice | modern+stamp | **None** — orphaned | Unused |
| `premiere_facture.hbs` | proposal_invoice | first/classic | **None** — orphaned | Unused |
| `premiere_facture_modern.hbs` | proposal_invoice | first/modern | **None** — orphaned | Unused |
| `owner_statement.hbs` | statement | classic | monthly batch | Active |
| `owner_statement_modern.hbs` | statement | modern | monthly batch | Active |
| `owner_account_statement_modern.hbs` | statement | account | monthly batch | Active |

### Missing Templates (not yet created)

| Template Needed | Document Type | When Used | Priority |
|----------------|:------------:|-----------|:--------:|
| Lease/rental contract | `lease` | Lease activation — the signed agreement | High |
| Termination notice | `notice` | Lease termination — formal notice to renter | High |
| Owner management contract | `contract` | Owner onboarding — management agreement | High |
| Owner mandate renewal | `contract` | Annual mandate renewal | Medium |
| Move-in/move-out checklist | `inspection` | Key handover / return | Medium |
| Maintenance work order | `work_order` | Work order created for contractor | Medium |
| Tax declaration summary | `report` | Annual tax filing | Low |
| Rent increase notice | `letter` | Annual rent adjustment | Low |
| Welcome letter (renter) | `letter` | Lease activation — welcome package | Low |
| Overdue payment notice | `notice` | `payment.overdue` event | Medium |

### Template Usage Map by Proposal

#### How each template gets triggered under each proposal:

| Template | Current | A: Profiles | B: Rules | C: Smart Defaults |
|----------|---------|-------------|----------|-------------------|
| **Receipts** | | | | |
| Plain receipt | Default for `receipt` type | Selected via profile | Rule: `ON payment → receipt USING plain` | Auto: no stamp → plain |
| Stamped receipt | Uploaded but not selected | Selected via profile | Rule: `ON payment → receipt USING stamped` | Auto: stamp configured → stamped |
| Both receipts | Not possible | Not possible | Two rules for same event | Checkbox: "Generate both" |
| **Invoices** | | | | |
| Monthly invoice | `lease.activated` (if enabled) | Selected via profile | Rule: `ON lease.activated → invoice` | Auto: default invoice template |
| **Proforma** | | | | |
| Proforma invoice | Never triggered | Selected via profile (still no trigger) | Rule: `ON prospect.approved → proforma` | Auto: `auto_proforma_on_approval` flag |
| **First Invoice** | | | | |
| Premiere facture | Never triggered | Selected via profile (still no trigger) | Rule: `ON lease_created → first_invoice` | Auto: `auto_first_invoice_on_lease` flag |
| **Statements** | | | | |
| Owner statement | Monthly batch | Selected via profile | Rule: `ON month_end → statement` | Auto: default statement template |
| **Missing templates** | | | | |
| Lease contract | Manual only | Selected via profile | Rule: `ON lease.activated → lease` | Auto: on lease activation |
| Owner contract | Manual only | Selected via profile | Rule: `ON owner.onboarded → contract` | Auto: on owner creation |
| Overdue notice | `payment.overdue` (if enabled) | Selected via profile | Rule: `ON payment.overdue → notice` | Auto: default notice template |

---

## Template Lifecycle — Simplification

### Current Lifecycle (Too Complex)

The current template lifecycle has **8 steps** and 5 state transitions:

```
Upload (JSON-escaped HBS) → Create Draft → Publish Version → Set as Default → Preview → Generate → Download → Send
```

States: `draft` → `published` → `archived` (with version tracking)

Pain points (from `simplified-pdf-generation-proposals.md`):
- JSON-escaping HBS content for upload is error-prone
- Draft → Publish ceremony adds friction for simple use cases
- Setting default is a separate API call
- Version history accumulates but is rarely used
- Template + branding are configured separately

### Proposed Simplified Lifecycle — IMPLEMENTED

> **Status: Shipped.** The simplified lifecycle described below is already implemented
> and live in production. The template management UI at `/documents/templates` supports
> multipart file upload, auto-publish, version history, and rollback. No further work
> needed on this section — it's included here for reference only.

All three proposals share this simplified lifecycle:

```
Upload .hbs file (multipart) → Auto-publish → Ready to use
```

**Key simplifications (all implemented):**

1. **File upload** — `.hbs` file via `multipart/form-data`, no JSON escaping
2. **Auto-publish** — upload creates a new version and publishes it immediately.
   Previous version kept for rollback but no explicit publish step needed.
3. **Auto-default** — first template uploaded for a document type becomes the default.
   Subsequent uploads for the same type replace the active template (with rollback).
4. **Branding merged** — branding applies automatically from tenant's saved settings.
   No need to configure branding separately for each template.
5. **Version rollback replaces version management** — instead of draft/publish/archive,
   just rollback to the previous version if the new one has issues.

**Template states reduced to 2:**

| State | Meaning |
|-------|---------|
| `active` | Currently used for generation |
| `previous` | Available for rollback (auto-archived when new version uploaded) |

No more `draft` state. No explicit `publish` action. Upload = active.

**API simplified to 3 template operations:**

| Operation | Endpoint | Notes |
|-----------|----------|-------|
| Upload/replace | `POST /documents/templates` (multipart) | Auto-publishes, replaces active |
| List | `GET /documents/templates` | Shows active + previous versions |
| Rollback | `POST /documents/templates/:id/rollback` | Swaps active with previous |

This lifecycle applies identically to all three proposals (A, B, C). The proposals
differ only in how templates are **selected** for generation, not how they're managed.

---

## Proposal A: Template Profiles (Convention-Based)

### Concept

Templates are organized into **profiles** (named sets). Each agency selects a profile.
A profile maps each document type to a specific template variant.

### How It Works

1. **System provides default profiles:**
   - `standard` — plain templates for all document types
   - `professional` — stamped templates (uses agency's stamp from branding)
   - `modern` — modern design templates

2. **Each profile is a mapping:**
   ```
   Profile "professional":
     receipt          → rent_receipt_modern_stamped
     invoice          → rental_invoice_modern
     proposal_invoice → facture_proforma_modern_stamped
     statement        → owner_statement_modern
   ```

3. **Agency selects a profile** in Configuration > Documents, with the option to override
   individual template choices within the profile.

4. **Template selection updated:** `getTemplate()` checks the active profile's mapping
   first, then falls back to `is_default`.

### Data Model

```sql
CREATE TABLE documents_management.template_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,              -- NULL for system profiles
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_default BOOLEAN DEFAULT false,
    mappings JSONB NOT NULL,     -- {"receipt": "template-uuid", ...}
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### UX

Settings > Documents > Template Profile:
```
Active Profile: [Professional ▾]

Document Type       Template                    Override
─────────────────────────────────────────────────────────
Receipt             Quittance Moderne Cachetée  [Change]
Invoice             Facture Moderne             [Change]
Proforma            Proforma Moderne Cachetée   [Change]
Owner Statement     Relevé Propriétaire Moderne [Change]
```

### Pros

- Simple UX — one dropdown to choose a profile
- Easy to add new profiles (system admin creates them)
- Agencies can customize individual mappings within a profile
- No complex rule engine needed

### Cons

- Doesn't solve workflow-stage document generation (proforma at `approved` stage)
- Profile concept may be too rigid for agencies wanting different templates per context
  (e.g., stamped for cheque payments, plain for cash)
- Requires pre-building profiles — system admin overhead

---

## Proposal B: Workflow-Triggered Template Rules (Event-Based)

### Concept

Extend the automation settings with **document generation rules** that bind workflow
events to template selections. Each rule says: "when X happens, generate document Y
using template Z."

### How It Works

1. **Rules are per-tenant:**
   ```
   Rule 1: ON payment_received       → GENERATE receipt          USING "stamped_receipt"
   Rule 2: ON payment_received       → GENERATE receipt          USING "plain_receipt"
   Rule 3: ON prospect_approved      → GENERATE proposal_invoice USING "proforma_modern"
   Rule 4: ON lease_created          → GENERATE proposal_invoice USING "premiere_facture"
   Rule 5: ON lease_activated        → GENERATE invoice          USING "rental_invoice_modern"
   ```

2. **Multiple rules per event** — an agency can generate BOTH plain and stamped receipts
   when a payment is recorded.

3. **New prospect stage events published:**
   - `prospect.status.approved` → triggers proforma generation
   - `prospect.status.lease_created` → triggers first invoice generation

4. **Optional conditions on rules:**
   - `{"payment_method": "check"}` → only generate stamped receipt for cheque payments
   - `{"amount_gte": 500000}` → only generate for payments above threshold

### Data Model

```sql
CREATE TABLE documents_management.template_generation_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name VARCHAR(200),
    event_type VARCHAR(100) NOT NULL,    -- "rental.payment.received", "prospect.approved"
    document_type VARCHAR(50) NOT NULL,  -- "receipt", "proposal_invoice"
    template_id UUID NOT NULL REFERENCES documents_management.templates(id),
    enabled BOOLEAN DEFAULT true,
    priority INT DEFAULT 0,              -- execution order
    conditions JSONB,                    -- optional filters
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
```

### UX

Settings > Documents > Generation Rules:
```
[+ Add Rule]

Event                  Document Type     Template                    Conditions    Enabled
────────────────────────────────────────────────────────────────────────────────────────────
Payment Received       Receipt           Quittance Cachetée         check only     ✓
Payment Received       Receipt           Quittance Simple           all others     ✓
Prospect Approved      Proforma          Facture Proforma Moderne   —              ✓
Lease Created          First Invoice     Première Facture Moderne   —              ✓
Lease Activated        Invoice           Facture Mensuelle          —              ✓
Payment Overdue        Notice            Avis de Retard             > 3 days       ✓
```

### Pros

- Most flexible — covers both variant selection AND workflow-triggered generation
- Agencies can generate multiple documents per event (both plain + stamped)
- Conditional rules (e.g., stamped only for cheque payments, proforma for high-value prospects)
- Fully configurable per agency
- New prospect events unlock proforma/first invoice generation

### Cons

- Most complex UX — agencies need to understand events and rules
- Requires publishing new events from the prospect pipeline
- More backend work (rule evaluation engine, new event handlers)
- Risk of misconfiguration (orphaned rules, conflicting priorities)

---

## Proposal C: Smart Defaults with Overrides (Hybrid)

### Concept

The system auto-detects which template to use based on context (branding, payment method,
workflow stage) with sensible defaults. Agencies can override specific choices in a simple
settings page. No rules to configure — it just works.

### How It Works

1. **Smart template selection** — `getTemplate()` enhanced with context-aware logic:
   - Agency has a **stamp configured** → use stamped template variant
   - Payment method is **cheque** → use stamped variant (legal convention)
   - Document is for **prospect at approved stage** → use proforma template
   - Document is for **first lease payment** → use premiere facture template
   - Otherwise → use default template

2. **Template variants registered via a `variant` field:**
   - `receipt` / `default` → plain receipt
   - `receipt` / `stamped` → stamped receipt
   - `proposal_invoice` / `proforma` → proforma
   - `proposal_invoice` / `first` → premiere facture

3. **Simple override settings per tenant:**
   ```
   Receipt:     [Auto ▾]  or  [Plain ▾]  or  [Stamped ▾]  or  [Both ▾]
   Invoice:     [Auto ▾]  or  [Modern ▾]  or  [Classic ▾]
   Proforma:    [Auto ▾]  or  [Modern ▾]  or  [Stamped ▾]
   ```
   "Auto" applies the smart logic. Explicit selection overrides it. "Both" generates both variants.

4. **Workflow integration via existing event infrastructure:**
   - Add `ProspectApprovedHandler` → auto-generate proforma (new automation flag)
   - Extend `LeaseActivatedHandler` → check if first lease for prospect → generate premiere facture
   - No new data model for rules — just extend automation settings

### Data Model

Extend existing tables (minimal changes):

```sql
-- Add variant field to templates for smart selection
ALTER TABLE documents_management.templates
ADD COLUMN variant VARCHAR(50) DEFAULT 'default';
-- Values: "default", "stamped", "modern", "classic", "first", "proforma"

-- Extend automation settings with template preferences + new triggers
ALTER TABLE documents_management.document_automation_settings
ADD COLUMN template_preferences JSONB DEFAULT '{}',
ADD COLUMN auto_proforma_on_approval BOOLEAN DEFAULT false,
ADD COLUMN auto_first_invoice_on_lease BOOLEAN DEFAULT false;
-- template_preferences example: {"receipt": "auto", "receipt_generate_both": false}
```

### Smart Selection Logic

```go
func (s *Service) getTemplate(ctx, req) (*Template, error) {
    // 1. Explicit template ID → use it
    if req.TemplateID != nil {
        return s.templateRepo.FindByID(ctx, *req.TemplateID, req.TenantID)
    }
    
    // 2. Check tenant preference override
    pref := s.getPreference(ctx, req.TenantID, req.DocumentType)
    if pref != "" && pref != "auto" {
        return s.templateRepo.FindByID(ctx, pref, req.TenantID)
    }
    
    // 3. Smart auto-detection
    variant := "default"
    if req.DocumentType == "receipt" && s.tenantHasStamp(ctx, req.TenantID) {
        variant = "stamped"
    }
    if req.DocumentType == "proposal_invoice" && req.Metadata["context"] == "first_lease" {
        variant = "first"
    }
    
    if tmpl, err := s.templateRepo.GetByVariant(ctx, req.TenantID, req.DocumentType, variant); err == nil {
        return tmpl, nil
    }
    
    // 4. Fall back to default
    return s.templateRepo.GetDefault(ctx, req.TenantID, req.DocumentType)
}
```

### UX

Settings > Documents > Template Preferences:
```
Document Type       Active Template              Selection
─────────────────────────────────────────────────────────────
Receipt             Quittance Moderne Cachetée   [Auto-detect ▾]
                    ℹ Using stamped — stamp image configured
Invoice             Facture Mensuelle Moderne    [Auto-detect ▾]
Proforma            Facture Proforma Moderne     [Auto-detect ▾]
First Invoice       Première Facture Moderne     [Auto-detect ▾]
Owner Statement     Relevé Propriétaire Moderne  [Auto-detect ▾]

□ Generate both plain and stamped receipts
□ Auto-generate proforma when prospect is approved
□ Auto-generate first invoice when lease is created
```

### Pros

- Simplest UX — works out of the box with smart defaults, 90% of agencies need zero config
- Approachable for non-technical agency admins
- Covers both variant selection and workflow-triggered generation
- Minimal data model changes (extends existing tables, no new tables)
- "Generate both" option solves the dual-receipt requirement
- Can be enhanced with Proposal B's rules later for power users

### Cons

- Less flexible than rule-based approach (no conditional per-payment-method templates)
- Smart logic may not cover all edge cases
- "Auto-detect" behavior needs clear documentation so agencies understand what it does

---

## Comparison Matrix

| Capability | A: Profiles | B: Rules | C: Smart Defaults |
|-----------|:-----------:|:--------:|:-----------------:|
| **Template Selection** | | | |
| Plain/stamped variant selection | Yes | Yes | Yes |
| Generate BOTH variants | No | Yes | Yes |
| Conditional per payment method | No | Yes | Partial (auto-detect) |
| **Workflow Triggers** | | | |
| Proforma on prospect approval | No | Yes | Yes |
| First invoice on lease creation | No | Yes | Yes |
| Lease contract on activation | Via profile (manual) | Yes (rule) | Yes (auto) |
| Owner contract on onboarding | Via profile (manual) | Yes (rule) | Yes (auto) |
| **Lifecycle** | | | |
| Simplified upload (no JSON escape) | Yes | Yes | Yes |
| Auto-publish on upload | Yes | Yes | Yes |
| Version rollback | Yes | Yes | Yes |
| **UX & Complexity** | | | |
| UX simplicity | Simple | Complex | Simplest |
| Backend complexity | Medium | High | Low |
| Data model changes | New table | New table | Extend existing |
| Power-user flexibility | Low | High | Medium |
| Works out of the box | No (must pick profile) | No (must create rules) | Yes |
| Covers missing templates | Yes (once added) | Yes (once added + rules) | Yes (auto-triggered) |

---

## Template Versioning — Classic vs Modern Clarification

The "classic" vs "modern" distinction is **not a variant** — it's a design evolution.
One agency provided their templates (classic), then we modernized the look (modern).
An agency uses one or the other, never both simultaneously.

| Concept | What it means | Example |
|---------|--------------|---------|
| **Design version** | A visual evolution of the same template | `rent_receipt.hbs` → `rent_receipt_modern.hbs` |
| **Variant** | A functional difference for the same document type | plain receipt vs stamped receipt |
| **Document type** | A distinct business document | receipt vs proforma vs lease contract |

The `variant` field handles functional differences (plain vs stamped).
Upload-replaces-active handles design evolution (agency uploads their preferred design).
No "classic" and "modern" coexisting — agencies pick one design, that's their template.

---

## Tying Templates to Workflow Definitions

### Current Workflows (`GET /api/v1/admin/workflow-definitions`)

**1. Prospect to Renter** (11 stages):
`prospect → visiting → applicant → in_vetting → approved → lease_created → payment_received → pre_delivery → delivering → keys_handed_over → renter`

**2. Lease Lifecycle** (6 stages):
`draft → pending → active → expired → terminated → renewed`

**3. Maintenance Request** (9 stages):
`submitted → reviewing → assessing → approved → assigned → scheduled → in_progress → completed → closed`

### Proposed: Document Outputs on Workflow Stages

Each stage can define **document outputs** — documents auto-generated when an entity
enters that stage. Configured per-tenant (agencies customize which stages trigger which documents).

**New field on `StageConfig`:**

```go
type DocumentOutput struct {
    DocumentType string `json:"document_type"`
    TemplateID   string `json:"template_id,omitempty"` // empty = auto-select
    Enabled      bool   `json:"enabled"`
    AutoSend     bool   `json:"auto_send,omitempty"`
}
```

**Default document outputs per stage:**

| Workflow | Stage | Document | Data Context |
|----------|-------|----------|-------------|
| **Prospect** | `approved` | Proforma invoice | Prospect + property + rent terms |
| | `lease_created` | First invoice + Lease contract | Lease + renter + property + owner |
| | `payment_received` | Receipt | Payment + lease + renter |
| | `keys_handed_over` | Move-in checklist | Property + unit + renter |
| **Lease** | `active` | Monthly invoice | Lease + renter + property |
| | `terminated` | Termination notice | Lease + renter + property |
| **Maintenance** | `assigned` | Work order | Request + property + contractor |
| | `completed` | Completion report | Request + costs |

### Agency Customization UI

```
Configuration > Workflows > Document Outputs

Prospect to Renter Workflow
───────────────────────────────────────────────────────────
Stage              Document              Template       Auto
───────────────────────────────────────────────────────────
Approved           □ Proforma            [Auto ▾]       □ Send
Lease Created      ✓ First Invoice       [Custom ▾]     □ Send
                   ✓ Lease Contract      [Custom ▾]     ✓ Send
Payment Received   ✓ Receipt             [Auto ▾]       ✓ Send
                   □ Receipt (stamped)   [—]            □ Send
Keys Handed Over   □ Move-in Checklist   [—]            □ Send
```

Agencies check/uncheck outputs, pick templates, toggle auto-send.

### Data Assemblers

**Existing (4):** Invoice, LeaseReceipt, RentalInvoice, OwnerStatement

**New needed (3):** ProformaAssembler, TerminationNoticeAssembler, WorkOrderAssembler

### Extension Model

| What agencies CAN do | What requires backend code |
|---------------------|---------------------------|
| Upload custom templates | New document types |
| Toggle outputs per stage | New data assemblers |
| Pick templates per stage | New workflow definitions |
| Add custom workflow stages (admin API) | — |
| Override via regulatory profiles | — |

---

## Design Clarifications (Rev 1.3)

### Q1: What is `TemplateID` in `DocumentOutput`?

It's the **tenant's chosen template** for that specific stage + document type combination.

- **Empty / omitted** → auto-select. The system picks the tenant's active template for
  that document type, applying variant logic (stamped if stamp configured, etc.)
- **Set to a UUID** → use that exact template, bypassing auto-selection. This is the
  agency's explicit override ("for receipts at payment_received, always use this template").

The ID references `documents_management.templates.id`. Since templates use upload-replaces-active
lifecycle, the ID always points to the **current active version** of that template — there's
no separate version selection. If the agency uploads a new design, it replaces the active one
and the `TemplateID` reference automatically uses the new version.

### Q2: Owner payout statement — where does it plug in?

Owner payouts happen outside the 3 current workflows. The trigger is the `OwnerPayoutService`
disbursement flow (existing in `owner/application/services/owner_payout_service.go`).

**Two plugging points:**

1. **Event-driven** (like receipts): When a payout is processed, publish an `owner.payout.completed`
   event. A new document handler generates a payout statement using the OwnerStatementAssembler
   (already exists). Add to automation settings:
   ```
   auto_statement_on_owner_payout: true
   ```

2. **Scheduled** (monthly batch): The existing `BatchDocumentGenerationHandler` already supports
   `monthly_owner_statements`. This generates a statement for each owner at month-end,
   covering all transactions for the period (rents collected, expenses, commissions, payout).

Both can coexist: the monthly batch gives a period summary, the event-driven one gives a
per-payout confirmation. The document type is `statement` for both — the template variant
or template selection distinguishes them if needed.

**In the workflow model:** Owner payouts don't map to a workflow stage (no "owner lifecycle"
workflow exists yet). If one is added later (e.g., `owner_management` workflow with stages
like `onboarded → active → suspended → terminated`), payout statements would attach to the
`active` stage as a recurring output.

For now, the event + scheduled triggers cover the need without requiring a new workflow.

### Q3: First invoice — CI 2-month rule without hardcoding

The first invoice in Cote d'Ivoire covers 2 months (deposit month + first month), with
regular invoicing starting from month 3. This is a **regulatory rule**, not a universal default.

**Model via regulatory profile config:**

The existing `RegulatoryProfileConfig` already supports per-workflow overrides. Extend it
with document-specific rules:

```go
type RegulatoryProfileConfig struct {
    Workflows       map[string]TenantWorkflowOverrides `json:"workflows"`
    DocumentRules   map[string]DocumentRuleConfig       `json:"document_rules,omitempty"` // NEW
}

type DocumentRuleConfig struct {
    FirstInvoiceMonths  int  `json:"first_invoice_months,omitempty"`  // CI: 2, default: 1
    FirstInvoiceLabel   string `json:"first_invoice_label,omitempty"` // "Première Facture"
}
```

**Seeded in the West Africa regulatory profile:**
```json
{
  "document_rules": {
    "first_invoice": {
      "first_invoice_months": 2,
      "first_invoice_label": "Première Facture"
    }
  }
}
```

The `PremiereFactureAssembler` reads this config at generation time:
1. Looks up the tenant's regulatory profile
2. Gets `first_invoice_months` (defaults to 1 if not set)
3. Calculates the invoice amount: `monthly_rent × first_invoice_months`
4. Sets the next regular invoice start month accordingly

**Per-tenant override:** If a specific agency in CI wants a 3-month first invoice, they
override via `TenantWorkflowOverrides.DocumentRules` — same pattern as overriding
enabled workflow stages. No hardcoding for any tenant.

### Q4: Scheduled documents — does the model need to account for them?

Yes. The model currently covers 3 trigger types:

1. **Event-driven** — `payment.received` → receipt (instant, reactive)
2. **Stage-driven** — `prospect.approved` → proforma (via workflow document outputs)
3. **Manual** — user clicks "Generate" in the UI

The 4th type is:

4. **Scheduled/batch** — monthly cron generates invoices + owner statements

The existing `BatchDocumentGenerationHandler` handles this with two schedule types:
- `monthly_rental_invoices` — generates `TypeInvoice` per active lease
- `monthly_owner_statements` — generates `TypeStatement` per owner

**How it fits the model:**

Scheduled generation already uses `getTemplate()` for template selection, so the variant
logic (auto-detect stamped, etc.) applies automatically. The batch handler doesn't need
workflow stage bindings — it's a separate trigger path.

**To make it configurable per tenant:**

Extend automation settings:
```
auto_monthly_invoices: true        // default: true
auto_monthly_owner_statements: true // default: true
monthly_invoice_template_id: null  // null = auto-select
monthly_statement_template_id: null
```

The scheduled path is the **4th column** in the trigger model:

| Trigger | When | Example | Template Selection |
|---------|------|---------|-------------------|
| Event | Domain event published | Payment recorded → receipt | Via document output config or auto-detect |
| Stage | Entity enters workflow stage | Prospect approved → proforma | Via stage document output config |
| Manual | User clicks in UI | Generate lease contract | User picks template in dialog |
| Scheduled | Cron job fires | Monthly invoice batch | Via automation settings or auto-detect |

### Q5: Which version of the template is used in workflow mapping?

**Always the current active version.** There is no version selection in the document output
configuration.

The simplified lifecycle means:

```
Agency uploads new .hbs → becomes active immediately → all future generations use it
Previous version auto-archived → available for rollback if new one has issues
```

When a `DocumentOutput` references a `TemplateID`:
- That ID points to a `templates` row
- The `templates` row has `current_version_id` → the latest published `template_versions` row
- The rendering engine uses `current_version_id` to get the HTML content

**Consequence:** if an agency uploads a new receipt design, ALL future receipts (event-driven,
stage-driven, scheduled, manual) immediately use the new design. There's no "use v1 for
stage X and v2 for stage Y" — that would be two different templates, not two versions of
the same template.

**If an agency wants different designs for different stages** (e.g., a formal receipt for
cheque payments, a simple one for cash), they upload two templates and assign them to
different document outputs via `TemplateID`. These are separate templates, not versions.

---

## Design Clarifications (Rev 1.4)

### Q6: How does an agency choose between plain, stamped, or both on demand?

The document output configuration on each workflow stage supports **multiple entries
for the same document type**. Each entry can reference a different template variant.

**Example: payment_received stage with both receipt variants:**

```json
{
  "stage": "payment_received",
  "document_outputs": [
    { "document_type": "receipt", "template_variant": "default", "enabled": true },
    { "document_type": "receipt", "template_variant": "stamped", "enabled": false }
  ]
}
```

The agency toggles each variant independently in the settings UI:

```
Payment Received stage:
  ✓ Receipt (plain)         [Quittance Moderne ▾]
  □ Receipt (stamped)       [Quittance Cachetée ▾]
```

**Three modes:**
- **Plain only** — check plain, uncheck stamped (default for agencies without a stamp)
- **Stamped only** — uncheck plain, check stamped
- **Both** — check both → two PDFs generated per payment, both stored in Documents Hub

**Smart default:** when the agency first configures branding and uploads a stamp image,
the system automatically enables the stamped variant and keeps the plain one enabled
too. The agency can then uncheck whichever they don't want.

**On-demand override:** even if the default is "plain only", an agent can generate
a stamped receipt manually via the Documents UI by selecting the stamped template
from the template picker. The automation settings control what happens *automatically*;
manual generation always allows picking any template.

### Q7: What changes for template upload vs current implementation?

> **Note:** This comparison is now historical. The simplified flow described below
> as "proposed" is already implemented and live. See Q11 for what's still pending.

**Old flow (before simplification):**
```
1. JSON-escape the .hbs content (jq --rawfile)
2. POST /templates with JSON body containing escaped HTML
3. POST /templates/:id/publish (explicit publish step)
4. POST /templates/:id/set-default (separate API call)
5. Preview, generate, download, send...
```

**Current flow (implemented):**
```
1. POST /documents/templates (multipart/form-data)
   - file=@receipt.hbs
   - document_type=receipt
   - variant=stamped (optional, defaults to "default")
```

**What changed:**

| Aspect | Old | Current (implemented) |
|--------|-----|----------------------|
| Upload format | JSON body with escaped HTML string | Multipart file upload (`.hbs` file) |
| Publish step | Required: POST `/:id/publish` | Automatic: upload = published |
| Set default | Required: POST `/:id/set-default` | Automatic: first template for a type = default |
| Version management | Explicit draft → published → archived | Upload replaces active; previous version kept for rollback |
| Rollback | Re-publish an old version | POST `/:id/rollback` swaps active with previous |
| Template listing | GET `/templates` returns all versions | GET `/templates` returns active templates, grouped by type |

**What stayed the same:**
- The Handlebars rendering engine — no template syntax changes
- Branding injection via `{{branding.*}}` variables
- Entity-driven data assembly via assemblers
- Template + version storage in `documents_management.templates` and `template_versions`
- Per-tenant templates override system defaults

**The old JSON-based API still works** for backward compatibility. The multipart upload
is an additional endpoint that simplifies the flow.

### Q8: Where are default/missing templates stored?

**Default templates are embedded in the Go binary and seeded to the database on startup.**

They are NOT stored on the filesystem at runtime. The flow:

```
Source code:  docs/proposals/agency/templates/*.hbs
    ↓ (build time)
Go binary:   //go:embed or Goose migration SQL
    ↓ (startup)
Database:    documents_management.templates + template_versions
    ↓ (runtime)
Rendering:   document_generation_service reads from DB
```

**Current approach (Goose migration):** The existing default templates are seeded via
migration `20260319000004_seed_default_document_templates.sql` which INSERTs the HTML
content directly into the `template_versions` table. This runs once on first startup.

**For the new/missing templates (lease contract, owner contract, termination notice,
work order, etc.):**

1. Create the `.hbs` file in `docs/proposals/agency/templates/` (design reference)
2. Create a Goose migration that INSERTs the template into `documents_management.templates`
   and `documents_management.template_versions` with:
   - `tenant_id = NULL` (system template)
   - `is_system_template = true`
   - `is_default = true`
   - `document_type` matching the template's purpose
   - `variant = 'default'`
3. On next startup, migration runs → template is available in the database
4. Agencies see it in their template list and can override with their own version

**Agency customization:** when an agency uploads their own template for a document type,
it creates a tenant-specific template (`tenant_id = <agency UUID>`) that takes precedence
over the system default. The system template remains as a fallback.

**No filesystem dependency at runtime** — the Go binary + database are the complete
system. The `.hbs` files in `docs/proposals/agency/templates/` are design-time
references, not runtime files.

## Design Clarifications (Rev 1.5)

### Q9: Template UUID shown in the list — how to handle it?

The full UUID (e.g., `8fbb1c01-4121-4561-89a6-c8f812343cf`) sprawled across each
template card is not user-friendly for agency users. However, the ID is still needed
for support and API queries.

**Change:** Show a **truncated short ID** (first 8 characters) with a copy-to-clipboard
button. Clicking copies the full UUID. This keeps the ID accessible for power users
and support without cluttering the card for regular users.

The template list card now shows:
```
┌──────────────────────────────────────────────────────────────────┐
│ Default Contract Template    [Contract]                         │
│ System default service contract template                       │
│ Mar 19, 2026   📋 8fbb1c01         Active  Default  System  [actions] │
└──────────────────────────────────────────────────────────────────┘
```

Instead of:
```
┌──────────────────────────────────────────────────────────────────┐
│ Default Contract Template    [Contract]                         │
│ System default service contract template                       │
│ 8fbb1c01-4121-4561-89a6-c8f812343cf  Mar 19, 2026  Active  ...│
└──────────────────────────────────────────────────────────────────┘
```

### Q10: Two-step UX — template library vs workflow binding?

**Yes — these are two separate pages for two separate concerns.**

| Step | Page | Purpose | Who uses it |
|------|------|---------|-------------|
| **1. Template Library** | `/documents/templates` | Upload, preview, rollback, manage templates | Admin / document manager |
| **2. Workflow Document Outputs** | `/settings/workflows` or `/configuration/workflows` | Bind templates to workflow stages, toggle auto-generation | Admin / agency manager |

**Why separate:**
- An agency can upload templates without configuring automation (manual generation only)
- An agency can configure workflow outputs without uploading custom templates (uses system defaults)
- Mixing both on one page overloads the UI — template management is about the *library*,
  workflow binding is about *when things happen automatically*

**Template Library page (`/documents/templates`)** — already implemented:
- Upload `.hbs` files
- Preview rendered output
- Version history and rollback
- Clone, activate/deactivate, delete
- Filter by document type, category, status

**Workflow Document Outputs page** — new, under Configuration:
- List workflow stages with their document outputs
- Toggle outputs on/off per stage
- Pick which template to use (dropdown of active templates for that document type)
- Toggle auto-send (email to tenant/owner)
- Configure variant selection (plain, stamped, or both)

The workflow page references templates from the library by name (not UUID). The dropdown
shows template names filtered by the relevant document type.

### Q11: What's left to implement?

With the template lifecycle simplification already shipped, the remaining work is:

| Item | Status | Description |
|------|--------|-------------|
| Template lifecycle (upload, rollback, versioning) | **Done** | Shipped and live |
| Template list UI cleanup (remove UUID) | **Pending** | Remove raw UUID from card display |
| `variant` field on templates | **Pending** | Add to domain model + migration |
| Smart template selection (`getTemplate` enhancement) | **Pending** | Auto-detect stamped vs plain based on branding |
| `DocumentOutput` on `StageConfig` | **Pending** | Extend workflow stage model |
| Workflow Document Outputs UI | **Pending** | New settings page |
| Prospect stage event handlers | **Pending** | Proforma on approval, first invoice on lease creation |
| New data assemblers (proforma, termination, work order) | **Pending** | 3 new assemblers |
| New templates (10 missing document types) | **Pending** | HBS design + Goose migration seeding |

## Design Clarifications (Rev 1.6)

### Q12: How to combine workflow stage toggles and document outputs in a single view?

The current implementation has two separate pages:
- `/configuration/workflows` — stage toggles (enable/disable stages)
- `/documents/workflow-outputs` — document outputs (enable/disable auto-generation per stage)

This separation is confusing — users configure the same workflow in two places. The document
outputs should be visible in context alongside the stage they belong to.

**UX issues identified:**
- Checkbox for auto-send should use toggle switches (matching existing workflow stage toggles)
- Text alignment is inconsistent in the document output rows
- Two separate pages for related configuration feels disconnected

**Two alternate designs proposed:**

#### Design A: Inline Expansion (Stage-Focused) — Recommended

Merge document outputs directly into the existing Workflow Settings view (`/configuration/workflows`).
Each stage row that has document outputs shows them in an indented sub-section below the stage toggle.

```
┌─────────────────────────────────────────────────────────────────────┐
│ Prospect to Renter   rental     5/11 stages actives   [Enregistrer]│
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
│  Prospect        Requis                                        🔵   │
│                                                                     │
│  Visite                                                        🔵   │
│                                                                     │
│  Candidat        Requis                                        🔵   │
│                                                                     │
│  En vérification                                               🔵   │
│                                                                     │
│  Approuvé        Requis                                        🔵   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │  📄 Facture proforma     Envoi auto 🔘    [Auto-sélection ▾] │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  Bail créé                                                     🔵   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │  📄 Facture proforma     Envoi auto 🔘    [Auto-sélection ▾] │   │
│  │  📄 Facture              Envoi auto 🔘    [Auto-sélection ▾] │   │
│  │  📄 Contrat de bail      Envoi auto 🔘    [Auto-sélection ▾] │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  Paiement reçu                                                 🔵   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │  📄 Quittance      ✓    Envoi auto 🔘    [Auto-sélection ▾] │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  Inspection pré-livraison                                      ⚪   │
│                                                                     │
│  Remise des clés                                               ⚪   │
│                                                                     │
│  Locataire       Requis                                        🔵   │
└─────────────────────────────────────────────────────────────────────┘
```

**How it works:**
- The stage toggle row stays exactly as-is (name + required badge + toggle switch)
- Below each stage that has document outputs, an indented sub-section shows the output rows
- Each output row: enabled toggle + document type label + auto-send toggle + template dropdown
- The document output section is always visible (not collapsible) — if a stage has outputs, they show
- When a stage is toggled OFF, its document outputs grey out (can't generate docs for a disabled stage)
- Single "Enregistrer" button saves both stage toggles AND document output changes
- All toggles use the same slide switch pattern as stage toggles (no checkboxes)

**Pros:**
- Everything in one place — single page, single save button
- Stage context is clear — you see the output directly under its trigger stage
- Matches the existing visual pattern of the workflow settings page
- Less code — extends existing `WorkflowSettingsView.vue` rather than a parallel page

**Cons:**
- Longer page for workflows with many configured outputs
- Slightly more complex state management (stage toggles + document outputs in one save)

---

#### Design B: Tabbed Sections (Settings-Focused)

Keep the workflow card but add a tab bar inside each card: "Étapes" | "Documents". The
Stages tab is the current view. The Documents tab shows only stages that have document
outputs, with richer controls.

```
┌─────────────────────────────────────────────────────────────────────┐
│ Prospect to Renter   rental     5/11 stages actives   [Enregistrer]│
├─────────────────────────────────────────────────────────────────────┤
│  [ Étapes ]   [ Documents ]                                        │
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
│  APPROUVÉ                                                           │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │  Facture proforma                                           │   │
│  │  Activé  🔘         Envoi auto  🔘      [Auto-sélection ▾]  │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  BAIL CRÉÉ                                                          │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │  Facture proforma                                           │   │
│  │  Activé  🔘         Envoi auto  🔘      [Auto-sélection ▾]  │   │
│  ├─────────────────────────────────────────────────────────────┤   │
│  │  Facture (première facture)                                 │   │
│  │  Activé  🔘         Envoi auto  🔘      [Auto-sélection ▾]  │   │
│  ├─────────────────────────────────────────────────────────────┤   │
│  │  Contrat de bail                                            │   │
│  │  Activé  🔘         Envoi auto  🔘      [Auto-sélection ▾]  │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  PAIEMENT REÇU                                                      │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │  Quittance                                                  │   │
│  │  Activé  🔵         Envoi auto  🔘      [Auto-sélection ▾]  │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  Gérer les modèles →                                               │
└─────────────────────────────────────────────────────────────────────┘
```

**How it works:**
- Each workflow card has two tabs: "Étapes" (current toggle view) and "Documents" (output config)
- The Documents tab only shows stages that have document outputs (hides empty stages — less noise)
- Each output gets a card with the document type as title, toggle switches for Enabled and Auto-send,
  plus the template dropdown
- All toggles use the same slide switch pattern as the stage toggles (no checkboxes)
- "Gérer les modèles" link at the bottom for quick access to the template library

**Pros:**
- Clean separation — existing stage toggle UI is untouched
- Document configuration gets more space and a clearer layout
- Only relevant stages shown in Documents tab (no "no outputs configured" noise)

**Cons:**
- Two tabs means two places to look — users might not discover the Documents tab
- More code — tab component + tab state management
- Loses the visual connection between "stage is active" and "documents generated here"

---

#### Recommendation

**Design A (Inline Expansion)** — it keeps everything visible in one scroll, avoids hidden tabs,
and naturally shows the relationship between "this stage is active" and "these documents are
generated when entering it." It also requires less code since it extends the existing
`WorkflowSettingsView.vue` rather than building a parallel tabbed UI.

The standalone `/documents/workflow-outputs` page would be retired in favor of the integrated
view at `/configuration/workflows`.

#### Document Preview for Auto-Generated Documents

Users need to preview what an auto-generated document will look like before enabling it.
For example, seeing the proforma invoice before enabling it on the "approved" stage.

**Three preview touchpoints:**

1. **Template preview from workflow settings** — a small preview icon (eye) next to the
   template dropdown in the inline document output row. Clicking opens a modal with a
   rendered preview using sample/mock data. This uses the existing `POST /api/v1/documents/templates/:id/preview`
   endpoint which renders the template with the tenant's branding and placeholder data.

2. **Document Hub after generation** — once a document is auto-generated (e.g., prospect
   approved → proforma created), it appears in the Documents Hub (`/documents-hub`) where
   the user can view, download, or re-generate it. The document record links back to the
   entity (prospect, lease, payment) for full traceability.

3. **Template management preview** — from the Template Library (`/documents/templates`),
   users can preview any template at any time using the existing preview button on each
   template card. This is the "design-time" preview for template authors.

**Preview data flow:**
```
Template Preview (workflow settings)
  → POST /api/v1/documents/templates/:id/preview
  → Renders with tenant branding + sample data
  → Returns HTML preview in modal

Auto-Generated Document (runtime)
  → Event triggers generation
  → Full data assembled from entity (prospect, lease, payment)
  → PDF generated and stored in S3
  → Document record created in Documents Hub
  → User views/downloads from Documents Hub
```

**Sample data for preview:** The preview API already supports rendering templates with
placeholder data. For the workflow settings preview, the system generates contextual
sample data based on the document type:
- Proforma: sample prospect name, property address, proposed rent
- Receipt: sample payment amount, tenant name, period
- Invoice: sample lease details, billing period, rent amount

This is purely visual — no document is created or stored during preview.

## Design Clarifications (Rev 1.7)

### Q13: How does a user see auto-generated documents during the actual workflow?

**Problem:** When an agent approves a prospect and a proforma is auto-generated, the agent
has no idea it happened. The prospect detail page has no documents section (unlike the lease
detail page which has a full Documents tab). Requiring the agent to navigate to the Documents
Hub to find the generated document is a bad UX — it breaks the workflow flow.

**Solution — two complementary pieces:**

#### Piece 1: Documents section on Prospect Detail

Add a Documents section to the prospect detail page using the existing `EntityDocumentBrowser`
component (already used on the lease detail page). This gives persistent access to all
documents generated for a prospect as they progress through the workflow.

**Current state:**
- Prospect detail page: no documents section, no tabs — single-page layout with basic info,
  application data, and status history timeline
- Lease detail page: full tab structure with a Documents tab showing invoices, receipts,
  other documents, with generate/preview/download/delete capabilities

**Change:** Add a "Documents" section to the prospect detail page (below the existing content
or as a tab if/when tabs are added). This section uses `EntityDocumentBrowser` filtered by
`entity_type: "prospect"` and the prospect's ID.

#### Piece 2: Post-transition document notification

After a status transition that triggers document generation, instead of silently refreshing,
show the generated document inline in the confirmation modal's **success state**.

**UX flow for prospect approval:**

1. Agent clicks "Approve" → confirmation modal appears
2. Agent confirms → API call to approve the prospect
3. Backend: prospect approved → event published → proforma generated (synchronous, ~2-3s)
4. The approve API response includes generated document info
5. Modal transitions to success state showing the generated document:

```
┌─────────────────────────────────────────────────────────────────┐
│ ✓ Prospect approuvé                                             │
│                                                                   │
│ 📄 Facture proforma générée                                      │
│ ┌───────────────────────────────────────────────────────────┐   │
│ │  PF-2026-A3B8C2  •  Prospect: Kouassi Yves               │   │
│ │  Bien: Résidence Les Palmiers - T3                        │   │
│ │                                                           │   │
│ │  [Voir le PDF]    [Télécharger]    [Envoyer au prospect]  │   │
│ └───────────────────────────────────────────────────────────┘   │
│                                                       [Fermer]  │
└─────────────────────────────────────────────────────────────────┘
```

6. Agent can preview the PDF inline, download it, or send it to the prospect
7. Agent clicks "Fermer" → modal closes, page refreshes with updated status + documents section

**This pattern applies to all workflow transitions with document outputs:**

| Workflow | Stage | Document shown in modal |
|----------|-------|------------------------|
| Prospect to Renter | `approved` | Proforma invoice |
| Prospect to Renter | `lease_created` | First invoice + lease contract |
| Prospect to Renter | `payment_received` | Receipt (already works via RecordPaymentModal) |
| Lease Lifecycle | `active` | Monthly invoice |
| Lease Lifecycle | `terminated` | Termination notice |
| Maintenance | `assigned` | Work order |

**Synchronous generation:** The document generation blocks the modal (shows a spinner) until
the PDF is ready (~2-3 seconds). This uses the same synchronous adapter pattern as the existing
receipt generation on payment (`ReceiptGeneratorAdapter`). The agent expects to wait a moment
after a significant action like approval.

**Technical approach:**

1. **Backend:** Extend the approve/transition API response to include generated document info.
   After the transition event triggers document generation, the response includes:
   ```json
   {
     "success": true,
     "data": {
       "prospect": { ... },
       "generated_documents": [
         { "id": "doc-uuid", "type": "proposal_invoice", "number": "PF-2026-A3B8C2",
           "presigned_url": "https://...", "file_name": "proforma_kouassi.pdf" }
       ]
     }
   }
   ```

2. **Frontend:** The confirmation modal checks for `generated_documents` in the response.
   If present, it transitions to a success state showing each document with action buttons
   (view, download, send) instead of just closing.

3. **Reusable component:** Create a `GeneratedDocumentCard` component used by all workflow
   modals (approval, lease creation, payment recording, etc.) to display generated documents
   consistently.

#### Implementation phases

| Phase | Description | Scope |
|-------|-------------|-------|
| **A** | Documents section on prospect detail | Frontend only — add EntityDocumentBrowser |
| **B** | Post-transition document notification | Backend: extend transition responses. Frontend: modal success state with GeneratedDocumentCard |
| **C** | Apply to other workflow transitions | Extend lease creation, payment recording, etc. |

Phase A is straightforward (reuse existing component). Phase B requires backend changes to
return generated document info in transition responses. Phase C extends the pattern.

---

## Updated Recommendation

**Proposal C + Workflow Document Outputs:**

1. **Simplified lifecycle** — upload = active, rollback for safety
2. **Variant field** — `stamped` auto-selected when stamp configured
3. **Document outputs on stages** — the core integration. Replaces hardcoded event
   handlers with configurable stage → document mappings using existing workflow system
4. **Smart defaults** — sensible outputs pre-configured. Agencies toggle and customize
5. **3 new assemblers** — proforma, termination, work order

This reuses the existing workflow definitions (no new tables), extends `StageConfig`
with one field, and extends `TenantWorkflowOverrides` for agency customization.

---

## Key Files

| File | Role |
|------|------|
| `internal/shared/domain/workflow.go` | Add `DocumentOutput` to `StageConfig` |
| `internal/modules/documents/application/services/document_generation_service.go` | Enhanced `getTemplate()` with variant |
| `internal/modules/documents/domain/template.go` | Add `Variant` field |
| `internal/modules/documents/infrastructure/events/rental_event_handlers.go` | Read document outputs from workflow config |
| `internal/modules/documents/application/services/assemblers/proforma_assembler.go` | New |
| `internal/modules/documents/application/services/assemblers/termination_assembler.go` | New |
| `internal/modules/documents/application/services/assemblers/work_order_assembler.go` | New |
| `frontend/.../settings/WorkflowDocumentSettings.vue` | Per-stage output config UI |

## Verification

1. Payment with stamp → stamped receipt. Without stamp → plain receipt
2. Both generated when agency enables both on `payment_received` stage
3. Prospect `approved` → proforma auto-generated (if enabled)
4. Lease created → first invoice + contract auto-generated (if enabled)
5. Agency disables output → not generated
6. Agency picks specific template → used instead of auto-detect
7. Template uploaded → auto-published, rollback available
8. New workflow stage added → document outputs configurable on it
