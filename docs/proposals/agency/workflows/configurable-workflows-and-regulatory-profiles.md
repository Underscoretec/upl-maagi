# Configurable Workflows & Regulatory Profiles

**Date:** 2026-03-20
**Status:** Shipped (backend) — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Authors:** Architecture Team
**Relates to:** [Prospect Onboarding Workflow (Revised)](../portal/prospect-to-renter/prospect-onboarding-workflow-revised.md)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal"). Evidence: `shared/domain/workflow.go` + `workflow_config_service.go` + `workflow_routes.go` + seed migrations `20260321000001…`. Tracked in docs/BACKLOG.md §C. |
| 2026-11-09 | Tenant-admin **Workflows** configuration screen redesigned (frontend) to distinguish mandatory milestones from optional steps, surface exception/terminal states (not a single linear sequence), and remove financial-policy toggles. Two backend follow-ups **deferred** — see [Deferred follow-ups](#deferred-follow-ups-2026-11-09). |

---

## Table of Contents

1. [Problem Statement](#problem-statement)
2. [Design Principles](#design-principles)
3. [Solution: Optional Stage Pipeline + Regulatory Profiles](#solution-optional-stage-pipeline--regulatory-profiles)
4. [Workflow Configuration Model](#workflow-configuration-model)
5. [Regulatory Profiles](#regulatory-profiles)
6. [Applying the Pattern Across Modules](#applying-the-pattern-across-modules)
7. [Domain Layer Changes](#domain-layer-changes)
8. [Frontend Adaptation](#frontend-adaptation)
9. [Agency Settings UI](#agency-settings-ui)
10. [Internationalization (i18n)](#internationalization-i18n)
11. [Database & Schema Changes](#database--schema-changes)
12. [Platform Admin: Regulatory Profile Management](#platform-admin-regulatory-profile-management)
13. [Migration Strategy](#migration-strategy)
14. [Runtime Workflow Changes: Impact on In-Flight Entities](#runtime-workflow-changes-impact-on-in-flight-entities)
15. [Comparison with Workflow Engine Proposal](#comparison-with-workflow-engine-proposal)
16. [Pros and Cons: Moving to Configurable Workflows](#pros-and-cons-moving-to-configurable-workflows)
17. [What We Explicitly Avoid](#what-we-explicitly-avoid)
18. [Decision Log](#decision-log)

---

## Problem Statement

MAAGI is a multi-tenant SaaS serving real estate agencies across different countries and regulatory environments. Two axes of variation are emerging:

### Axis 1: Workflow Variation

Different agencies operate differently even within the same country:

- Some agencies skip formal property visits (e.g., corporate relocations, returning clients)
- Some approve prospects directly without a structured vetting phase
- Some handle lease creation and payment collection outside the system
- Some markets require formal pre-delivery inspections (etat des lieux); others don't
- Some agencies merge the delivery and key handover steps

The prospect-to-renter workflow alone has grown to 11+ states. Hardcoding a single path forces agencies into a process that doesn't match their operations.

### Axis 2: Regulatory Variation

Different countries impose different rules:

| Area | Cote d'Ivoire | France | Morocco | Senegal |
|------|---------------|--------|---------|---------|
| **Lease legalization** | Tax authority registration or official stamp | Not required | Notary required for >3yr | Tax authority registration |
| **Payment methods** | Mobile money, bank transfer, cash | Bank transfer, direct debit | Bank transfer, cash, check | Mobile money, bank transfer |
| **Required documents (employee)** | ID, employment letter, 3 pay stubs, 3 landlord statements | ID, employment contract, 3 pay stubs, tax notice | ID, employment attestation, 3 pay stubs | ID, employment letter, 3 pay stubs |
| **Required documents (entrepreneur)** | ID, Commercial Register (RCCM), Tax Reporting | ID, KBIS extract, 2yr tax notice | ID, RC, Patente | ID, RCCM, Tax Reporting |
| **Tax on rent** | No VAT on residential | No VAT on residential | 10% withholding tax | No VAT on residential |
| **Stamp duty** | Yes (timbre fiscal) | No | Yes | Yes |
| **Deposit limits** | No statutory limit (market: 2-6 months) | Max 1 month (unfurnished) | Negotiable (market: 2-3 months) | No statutory limit |

Hardcoding any single country's rules makes the platform unusable elsewhere. Building per-country codepaths creates maintenance burden and makes testing combinatorially expensive.

### The Trap to Avoid

The classic response to this problem is to build a generic workflow engine (BPMN, drag-and-drop editor, custom scripting). This introduces:

- Massive implementation cost
- Debugging complexity (what workflow is this tenant running?)
- Testing combinatorial explosion
- Support burden (agencies misconfigure their workflows)
- Performance overhead (interpreting workflow definitions at runtime)

We need a simpler approach.

---

## Design Principles

1. **Fixed superset, configurable subset.** The application defines all possible stages and rules. Tenants choose which ones apply to them. No tenant-defined custom stages or rules.

2. **Profiles for 90%, overrides for 10%.** Most agencies pick a country profile and use it as-is. A small number need to toggle a few stages. Nobody should configure from scratch.

3. **Same code path, different config.** There are no per-tenant code branches. The same handler, service, and domain logic runs for every tenant. The configuration determines which stages are active and which rules apply.

4. **Required stages are non-negotiable.** Every workflow has mandatory stages that cannot be disabled. These represent the minimum viable process (e.g., every prospect must become an applicant before becoming a renter).

5. **Skip, don't branch.** Disabled stages are skipped in sequence. Agencies cannot reorder stages or create parallel paths. The progression is always linear with optional stages removed.

6. **Fail closed.** If configuration is missing or invalid, the system falls back to the full workflow (all stages enabled). This prevents agencies from accidentally creating incomplete processes.

---

## Solution: Optional Stage Pipeline + Regulatory Profiles

### How It Works

```
┌─────────────────────────────────────────────────────────┐
│                    MAAGI Platform                         │
│                                                           │
│  ┌─────────────────────────────────────────────────┐     │
│  │           Regulatory Profiles (built-in)         │     │
│  │                                                   │     │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐        │     │
│  │  │ Cote     │ │ France   │ │ Morocco  │  ...    │     │
│  │  │ d'Ivoire │ │          │ │          │        │     │
│  │  └──────────┘ └──────────┘ └──────────┘        │     │
│  │                                                   │     │
│  │  Each profile provides defaults for:             │     │
│  │  - Workflow stages (on/off)                      │     │
│  │  - Document requirements                         │     │
│  │  - Payment methods                               │     │
│  │  - Tax rules                                     │     │
│  │  - Lease legalization rules                      │     │
│  └─────────────────────┬───────────────────────────┘     │
│                         │                                 │
│                         │ Agency picks profile            │
│                         │ at onboarding                   │
│                         ▼                                 │
│  ┌─────────────────────────────────────────────────┐     │
│  │        Tenant Configuration (per agency)         │     │
│  │                                                   │     │
│  │  Profile defaults + agency overrides             │     │
│  │                                                   │     │
│  │  Overrides limited to:                           │     │
│  │  - Toggle optional stages on/off                 │     │
│  │  - Toggle optional document requirements         │     │
│  │  - Select from allowed payment methods           │     │
│  │                                                   │     │
│  │  Cannot override:                                │     │
│  │  - Required stages                               │     │
│  │  - Mandatory documents (per regulation)          │     │
│  │  - Tax rules                                     │     │
│  │  - Deposit limits (if statutory)                 │     │
│  └─────────────────────┬───────────────────────────┘     │
│                         │                                 │
│                         │ Config read at runtime          │
│                         ▼                                 │
│  ┌─────────────────────────────────────────────────┐     │
│  │         Application Logic (single code path)     │     │
│  │                                                   │     │
│  │  Domain layer:                                   │     │
│  │  - CanTransitionTo() reads workflow config       │     │
│  │  - NextStage() skips disabled stages             │     │
│  │  - ValidateDocuments() checks required docs      │     │
│  │                                                   │     │
│  │  Frontend:                                       │     │
│  │  - Reads workflow config to show/hide buttons    │     │
│  │  - Adapts forms based on document requirements   │     │
│  │  - Shows only enabled payment methods            │     │
│  └─────────────────────────────────────────────────┘     │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

---

## Workflow Configuration Model

### Standard Workflow Schema

Every workflow definition follows a standard schema identified by `workflow_type`. This field serves as the canonical identifier for lookup, validation, API routing, i18n key resolution, and frontend rendering.

```jsonc
// Standard workflow schema — all workflow definitions follow this structure
{
  "workflow_type": "prospect_to_renter",   // Canonical identifier (lookup key, i18n prefix, API param)
  "name": "Prospect to Renter",            // Human-readable name (used in admin UI)
  "module": "rental",                      // Owning module
  "version": 1,                            // Schema version (for future migrations)
```

### Stage Definition

Each workflow is defined as an ordered list of stages. Each stage has fixed properties defined by the platform:

```jsonc
// Platform-defined stage catalog (not editable by tenants)
{
  "workflow_type": "prospect_to_renter",
  "name": "Prospect to Renter",
  "module": "rental",
  "version": 1,
  "stages": [
      {
        "id": "prospect",
        "label": "prospects.status.prospect",
        "required": true,
        "description": "Initial contact captured"
      },
      {
        "id": "visiting",
        "label": "prospects.status.visiting",
        "required": false,
        "description": "Property visit scheduled or completed"
      },
      {
        "id": "applicant",
        "label": "prospects.status.applicant",
        "required": true,
        "description": "Application submitted with documents"
      },
      {
        "id": "in_vetting",
        "label": "prospects.status.in_vetting",
        "required": false,
        "description": "Interview conducted, report generated and shared with owner"
      },
      {
        "id": "approved",
        "label": "prospects.status.approved",
        "required": true,
        "description": "Owner/agency approved the prospect"
      },
      {
        "id": "lease_created",
        "label": "prospects.status.lease_created",
        "required": false,
        "description": "Lease and proforma invoice generated"
      },
      {
        "id": "payment_received",
        "label": "prospects.status.payment_received",
        "required": false,
        "description": "Payment confirmed, statement sent, lease legalized"
      },
      {
        "id": "pre_delivery",
        "label": "prospects.status.pre_delivery",
        "required": false,
        "description": "Pre-delivery inspection completed"
      },
      {
        "id": "delivering",
        "label": "prospects.status.delivering",
        "required": false,
        "description": "Delivery meeting with client"
      },
      {
        "id": "keys_handed_over",
        "label": "prospects.status.keys_handed_over",
        "required": false,
        "description": "Keys transmitted, property delivered"
      },
      {
        "id": "renter",
        "label": "prospects.status.renter",
        "required": true,
        "description": "Prospect converted to active renter"
      }
    ],
    // Universal transitions (available from any non-terminal state)
    "universal_transitions": ["closed", "rejected"],
    // Terminal states (no further transitions)
    "terminal_states": ["renter", "rejected"],
    // Reopenable states
    "reopenable_states": ["closed"]
  }
}
```

### Tenant Workflow Configuration

Each tenant stores overrides for **multiple workflows** in `tenant.settings.workflows`, keyed by `workflow_type`. This is a sparse override — only optional stages that deviate from the regulatory profile defaults need to be listed. Required stages are always on.

```jsonc
// Stored in tenant.settings.workflows
// Map keyed by workflow_type — supports all workflows for the tenant
{
  "prospect_to_renter": {
    "enabled_stages": {
      "visiting": true,
      "in_vetting": true,
      "lease_created": true,
      "payment_received": true,
      "pre_delivery": true,
      "delivering": true,
      "keys_handed_over": true
    }
  },
  "maintenance_request": {
    "enabled_stages": {
      "triaged": true,
      "approved": true,
      "assigned": true,
      "quote_received": false,
      "quote_approved": false,
      "verified": true
    }
  },
  "payment_collection": {
    "enabled_stages": {
      "reminder_sent": true,
      "receipt_generated": true,
      "owner_disbursement": true
    }
  }
}
```

An agency that doesn't do formal visits or pre-delivery inspections:

```jsonc
{
  "prospect_to_renter": {
    "enabled_stages": {
      "visiting": false,
      "in_vetting": true,
      "lease_created": true,
      "payment_received": true,
      "pre_delivery": false,
      "delivering": false,
      "keys_handed_over": true
    }
  }
  // Other workflow_types inherit profile defaults if not overridden
}
```

Their effective pipeline becomes:

```
prospect → applicant → in_vetting → approved → lease_created → payment_received → keys_handed_over → renter
```

### Transition Resolution

The domain computes valid transitions at runtime:

```
Given current state S and workflow config C:

1. Find S in the ordered stage list
2. Next forward transition = next stage in list where (stage.required == true OR C.enabled_stages[stage.id] == true)
3. Universal transitions (closed, rejected) are always available from non-terminal states
4. Reopenable states can transition back to their pre-closure state
```

This means:
- There is exactly **one forward transition** from any state (the next enabled stage)
- Plus **universal transitions** (close, reject)
- No branching, no parallel paths, no ambiguity

---

## Regulatory Profiles

### Profile Structure

A regulatory profile is a built-in, platform-managed bundle of defaults. It is **not editable by tenants** — it represents the regulatory reality of a jurisdiction.

```jsonc
{
  "id": "cote_divoire",
  "name": "Cote d'Ivoire",
  "region": "west_africa",
  "currency": "XOF",

  // Default workflow configuration
  "workflows": {
    "prospect_to_renter": {
      "enabled_stages": {
        "visiting": true,
        "in_vetting": true,
        "lease_created": true,
        "payment_received": true,
        "pre_delivery": true,
        "delivering": true,
        "keys_handed_over": true
      }
    }
  },

  // Document requirements by applicant type
  "documents": {
    "employee": {
      "required": [
        { "type": "national_id", "label": "CNI or Passport", "regulatory": true },
        { "type": "employment_letter", "label": "Employment status letter", "regulatory": false },
        { "type": "pay_stubs", "label": "Last 3 pay stubs", "count": 3, "regulatory": false },
        { "type": "landlord_statements", "label": "Previous landlord statements", "count": 3, "regulatory": false }
      ],
      "optional": [
        { "type": "bank_statements", "label": "Bank statements (3 months)", "count": 3 },
        { "type": "guarantor_id", "label": "Guarantor ID" },
        { "type": "guarantor_income_proof", "label": "Guarantor proof of income" }
      ]
    },
    "entrepreneur": {
      "required": [
        { "type": "national_id", "label": "CNI or Passport", "regulatory": true },
        { "type": "commercial_register", "label": "Commercial Register (RCCM)", "regulatory": true },
        { "type": "tax_reporting", "label": "Tax Reporting (Attestation Fiscale)", "regulatory": true }
      ],
      "optional": [
        { "type": "bank_statements", "label": "Company bank statements (3 months)", "count": 3 },
        { "type": "guarantor_id", "label": "Guarantor ID" },
        { "type": "guarantor_income_proof", "label": "Guarantor proof of income" }
      ]
    }
  },

  // Allowed payment methods
  "payment_methods": {
    "available": ["mobile_money", "bank_transfer", "cash"],
    "default": "mobile_money"
  },

  // Lease rules
  "lease": {
    "legalization": {
      "required": true,
      "method": "tax_authority_or_stamp",
      "options": ["tax_authority_registration", "official_stamp"]
    },
    "deposit": {
      "statutory_limit": null,
      "market_default_months": 3,
      "max_months": 6
    },
    "stamp_duty": {
      "applicable": true,
      "rate_description": "Timbre fiscal required"
    }
  },

  // Tax rules
  "tax": {
    "vat_on_residential_rent": false,
    "withholding_tax_on_rent": false,
    "stamp_duty_on_lease": true
  },

  // Notification preferences (market defaults)
  "notifications": {
    "primary_channel": "whatsapp",
    "channels_available": ["whatsapp", "sms", "email"],
    "language_default": "fr"
  }
}
```

### Profile for France (Contrasting Example)

```jsonc
{
  "id": "france",
  "name": "France",
  "region": "europe",
  "currency": "EUR",

  "workflows": {
    "prospect_to_renter": {
      "enabled_stages": {
        "visiting": true,
        "in_vetting": true,
        "lease_created": true,
        "payment_received": true,
        "pre_delivery": true,
        "delivering": false,
        "keys_handed_over": true
      }
    }
  },

  "documents": {
    "employee": {
      "required": [
        { "type": "national_id", "label": "Piece d'identite", "regulatory": true },
        { "type": "employment_contract", "label": "Contrat de travail ou attestation employeur", "regulatory": false },
        { "type": "pay_stubs", "label": "3 derniers bulletins de salaire", "count": 3, "regulatory": false },
        { "type": "tax_notice", "label": "Dernier avis d'imposition", "regulatory": true }
      ],
      "optional": [
        { "type": "bank_statements", "label": "Releves bancaires (3 mois)", "count": 3 },
        { "type": "proof_of_residence", "label": "Justificatif de domicile actuel" }
      ]
    },
    "entrepreneur": {
      "required": [
        { "type": "national_id", "label": "Piece d'identite", "regulatory": true },
        { "type": "kbis", "label": "Extrait KBIS (moins de 3 mois)", "regulatory": true },
        { "type": "tax_notice_2y", "label": "2 derniers avis d'imposition", "count": 2, "regulatory": true }
      ],
      "optional": [
        { "type": "bank_statements", "label": "Releves bancaires professionnels (3 mois)", "count": 3 }
      ]
    }
  },

  "payment_methods": {
    "available": ["bank_transfer", "direct_debit"],
    "default": "direct_debit"
  },

  "lease": {
    "legalization": {
      "required": false,
      "method": "none"
    },
    "deposit": {
      "statutory_limit": 1,
      "market_default_months": 1,
      "max_months": 1,
      "limit_note": "Loi du 6 juillet 1989: max 1 mois pour non-meuble"
    },
    "stamp_duty": {
      "applicable": false
    }
  },

  "tax": {
    "vat_on_residential_rent": false,
    "withholding_tax_on_rent": false,
    "stamp_duty_on_lease": false
  },

  "notifications": {
    "primary_channel": "email",
    "channels_available": ["email", "sms"],
    "language_default": "fr"
  }
}
```

### Profile Assignment: Transparent to Tenants

Regulatory profiles are **automatically assigned based on the tenant's country** — tenants never select, see, or manage their regulatory profile directly. The profile silently shapes their defaults, document requirements, payment options, and tax rules.

**How it works:**

1. During **tenant onboarding**, the agency's country is captured (already part of the tenant registration flow)
2. The system looks up the regulatory profile for that country: `countryToProfile["CI"] → "cote_divoire"`
3. The profile is stored as `tenant.settings.regulatory_profile = "cote_divoire"`
4. All workflow defaults, document requirements, and payment methods flow from this profile
5. The tenant never sees "Regulatory Profile: Côte d'Ivoire" in their UI — they just see the resulting configuration

**Country-to-profile mapping** (stored in `tenant.regulatory_profiles.countries` column, managed by platform admin):

```
Profile "cote_divoire" → countries: ['CI', 'BF', 'ML', 'TG', 'BJ']
Profile "france"       → countries: ['FR']
Profile "morocco"      → countries: ['MA']
Profile "senegal"      → countries: ['SN']
```

The lookup is: given a tenant's country code, find the profile where `country_code = ANY(countries)`. If no profile matches, fall back to a configurable default (initially `"cote_divoire"`). Platform admins can reassign country mappings via the admin API without a redeploy.

**What the agency admin sees:**

Instead of "Regulatory Profile: Côte d'Ivoire", the agency settings page shows the **effects** of the profile:

```
┌─────────────────────────────────────────────────────────────┐
│  Settings > Workflows > Prospect to Renter                  │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Country: Côte d'Ivoire                                     │
│  (Your country determines default regulations, required     │
│   documents, and payment methods.)                          │
│                                                             │
│  ─────────────────────────────────────────────────────────  │
│                                                             │
│  Workflow Stages:                                           │
│  ...toggles...                                              │
│                                                             │
│  Required Documents (set by regulation):                    │
│  ● CNI or Passport                    [Cannot remove]       │
│  ● Commercial Register (RCCM)         [Cannot remove]       │
│                                                             │
│  Optional Documents:                                        │
│  ☑ Last 3 pay stubs                   [Toggle: ON]          │
│  ☐ Bank statements                    [Toggle: OFF]         │
│                                                             │
│  Payment Methods:                                           │
│  ☑ Mobile Money                       [Toggle: ON]          │
│  ☑ Bank Transfer                      [Toggle: ON]          │
│  ☐ Cash                               [Toggle: OFF]         │
│                                                             │
│  [Reset to Defaults]                    [Save Changes]      │
└─────────────────────────────────────────────────────────────┘
```

The tenant sees their country's regulatory constraints as immutable facts, and their own customization options as toggles — without any awareness of the "profile" concept.

### Override Rules

| Setting | Can Agency Override? | Mechanism |
|---------|---------------------|-----------|
| Regulatory profile / Country | No | Auto-assigned at onboarding; platform admin can reassign |
| Workflow optional stages | Yes | Toggle on/off in tenant settings |
| Workflow required stages | No | Always enabled |
| Optional document requirements | Yes | Toggle on/off |
| Regulatory document requirements (`regulatory: true`) | No | Always required |
| Payment methods | Yes (subset only) | Can disable available methods, cannot add unavailable ones |
| Tax rules | No | Determined by jurisdiction |
| Lease legalization | No | Determined by jurisdiction |
| Deposit statutory limits | No | Determined by jurisdiction |
| Deposit default amount (within limits) | Yes | Can adjust within statutory bounds |
| Notification channels | Yes | Can enable/disable |
| Primary language | Yes | Can change |
| Currency | No | Determined by jurisdiction |

---

## Applying the Pattern Across Modules

The same optional-stage pattern applies to other workflows in the system. Each module defines its superset of stages with required/optional markers.

### Payment Collection Workflow

```jsonc
{
  "payment_collection": {
    "stages": [
      { "id": "invoice_generated",  "required": true },
      { "id": "sent_to_renter",     "required": true },
      { "id": "reminder_sent",      "required": false },
      { "id": "payment_received",   "required": true },
      { "id": "receipt_generated",   "required": false },
      { "id": "owner_disbursement", "required": false },
      { "id": "reconciled",         "required": true }
    ]
  }
}
```

### Maintenance Request Workflow

The maintenance module **already implements** a pattern that validates the proposed architecture. Its current implementation serves as the reference model for all other modules.

#### Current Implementation (12 States)

The maintenance module (`internal/modules/maintenance/domain/maintenance_request.go`) defines 12 statuses:

```go
// Existing statuses in production
const (
    StatusReported       = "reported"
    StatusTriaged        = "triaged"
    StatusApproved       = "approved"
    StatusAssigned       = "assigned"
    StatusQuoteReceived  = "quote_received"
    StatusQuoteApproved  = "quote_approved"
    StatusInProgress     = "in_progress"
    StatusWorkCompleted  = "work_completed"
    StatusVerified       = "verified"
    StatusClosed         = "closed"
    StatusRejected       = "rejected"
    StatusOnHold         = "on_hold"
)
```

#### Existing Unified Transition API

The maintenance module already implements the **single advance endpoint** pattern proposed in this document:

```
POST /api/v1/maintenance/requests/:id/transition   → advance to a target status
GET  /api/v1/maintenance/requests/:id/transitions   → list available transitions from current status
```

The `GET /transitions` endpoint returns only valid next states based on the current status — exactly the behavior the proposed `WorkflowConfigService.ResolveWorkflow()` will provide for all modules.

#### Mapping to the Configurable Pipeline

```jsonc
{
  "workflow_type": "maintenance_request",
  "name": "Maintenance Request",
  "module": "maintenance",
  "version": 1,
  "stages": [
      { "id": "reported",        "required": true,  "note": "Entry point" },
      { "id": "triaged",         "required": false, "note": "Skip for self-service agencies" },
      { "id": "approved",        "required": false, "note": "Auto-approved for high/urgent priority" },
      { "id": "assigned",        "required": false, "note": "Skip if agency handles vendors externally" },
      { "id": "quote_received",  "required": false, "note": "Skip for pre-negotiated contracts" },
      { "id": "quote_approved",  "required": false, "note": "Skip if no quote stage" },
      { "id": "in_progress",     "required": true,  "note": "Work must be tracked" },
      { "id": "work_completed",  "required": true,  "note": "Completion must be recorded" },
      { "id": "verified",        "required": false, "note": "Skip if agency trusts vendor self-report" },
      { "id": "closed",          "required": true,  "note": "Terminal state" }
    ],
    "universal_transitions": ["rejected", "on_hold"],
    "reopenable_states": ["rejected"]
  }
}
```

#### Special Patterns to Generalize

**On-hold / Resume**: The maintenance module stores `previous_status` when a request goes on hold, then restores it on resume. This pattern needs to be part of the generic workflow engine:

```go
// Generalized in the shared workflow layer
type WorkflowDefinition struct {
    Stages               []StageConfig `json:"stages"`
    UniversalTransitions []string      `json:"universal_transitions"`  // e.g., ["rejected", "on_hold"]
    TerminalStates       []string      `json:"terminal_states"`        // e.g., ["closed"]
    ReopenableStates     []string      `json:"reopenable_states"`      // e.g., ["rejected"] → can return to "reported"
    SuspendableStates    []string      `json:"suspendable_states"`     // e.g., ["on_hold"] → stores previous_status
}
```

**Auto-approval based on context**: Currently, maintenance auto-approves high/urgent priority requests. This is **per-stage conditional logic** that coexists with the pipeline. Rather than making the pipeline engine handle conditions, each module's domain service retains its own pre-transition hooks:

```go
// Module-specific logic stays in the module, not in the generic pipeline
func (s *MaintenanceService) Advance(ctx context.Context, id string, targetStatus string) error {
    // 1. WorkflowConfigService validates the transition is allowed
    // 2. Module-specific pre-transition hook (e.g., auto-skip approval for urgent)
    // 3. Execute transition
}
```

This means the configurable pipeline handles **which stages exist and their order**, while **business rules within a stage** remain in the domain service. Clean separation.

### Lease Renewal Workflow

```jsonc
{
  "lease_renewal": {
    "stages": [
      { "id": "renewal_notice_sent",  "required": true },
      { "id": "renter_responded",     "required": false },
      { "id": "terms_negotiated",     "required": false },
      { "id": "renewal_approved",     "required": true },
      { "id": "new_lease_created",    "required": true },
      { "id": "signed",               "required": true }
    ]
  }
}
```

All workflows follow the same structural pattern: ordered stages, required/optional flags, tenant-level toggle, profile-level defaults. The maintenance module's existing unified transition API (`POST /transition` + `GET /transitions`) validates this approach in production.

---

## Domain Layer Changes

### WorkflowConfigService

A new shared service that resolves the effective workflow configuration for a tenant:

```go
// internal/shared/domain/workflow.go

type StageConfig struct {
    ID          string `json:"id"`
    Required    bool   `json:"required"`
    Label       string `json:"label"`       // i18n key, e.g. "prospects.status.approved"
    Description string `json:"description"`
}

type WorkflowDefinition struct {
    WorkflowType string        `json:"workflow_type"` // canonical ID: "prospect_to_renter", "maintenance_request", etc.
    Name         string        `json:"name"`          // human-readable: "Prospect to Renter"
    Module       string        `json:"module"`        // owning module: "rental", "maintenance", etc.
    Version      int           `json:"version"`       // schema version for future migrations
    Stages               []StageConfig `json:"stages"`
    UniversalTransitions []string      `json:"universal_transitions"`  // reachable from any non-terminal state (e.g., "rejected", "on_hold")
    TerminalStates       []string      `json:"terminal_states"`        // e.g., ["closed"]
    ReopenableStates     []string      `json:"reopenable_states"`      // can return to first stage (e.g., "rejected" → "reported")
    SuspendableStates    []string      `json:"suspendable_states"`     // stores previous_status for resume (e.g., "on_hold")
}

type TenantWorkflowOverrides struct {
    EnabledStages map[string]bool `json:"enabled_stages"`
}

type EffectiveWorkflow struct {
    WorkflowType         string        `json:"workflow_type"`
    ActiveStages         []StageConfig `json:"active_stages"`
    UniversalTransitions []string      `json:"universal_transitions"`
    TerminalStates       []string      `json:"terminal_states"`
    SuspendableStates    []string      `json:"suspendable_states"`
}
```

```go
// internal/shared/application/services/workflow_config_service.go

type WorkflowConfigService struct {
    profileRepo ProfileRepository  // reads from tenant.regulatory_profiles table
    tenantRepo  TenantRepository
}

// ResolveWorkflow returns the effective workflow for a tenant.
// Resolution order: platform defaults → regulatory profile → tenant overrides
func (s *WorkflowConfigService) ResolveWorkflow(
    ctx context.Context,
    tenantID domain.ID,
    workflowType string,           // e.g., "prospect_to_renter", "maintenance_request"
) (*EffectiveWorkflow, error) {

    // 1. Get platform-defined workflow definition (all stages)
    definition := s.getWorkflowDefinition(workflowType)

    // 2. Get tenant's regulatory profile (from DB, seeded from migrations)
    tenant, _ := s.tenantRepo.FindByID(ctx, tenantID)
    profile, _ := s.profileRepo.FindByID(ctx, tenant.Settings.RegulatoryProfile)

    // 3. Get tenant-level overrides (sparse — only stores deviations)
    overrides := tenant.Settings.Workflows[workflowType]

    // 4. Compute effective stages
    var activeStages []StageConfig
    for _, stage := range definition.Stages {
        if stage.Required {
            activeStages = append(activeStages, stage)
            continue
        }

        // Profile default, then tenant override
        enabled := profile.Workflows[workflowType].EnabledStages[stage.ID]
        if override, exists := overrides.EnabledStages[stage.ID]; exists {
            enabled = override
        }

        if enabled {
            activeStages = append(activeStages, stage)
        }
    }

    return &EffectiveWorkflow{
        ActiveStages:         activeStages,
        UniversalTransitions: definition.UniversalTransitions,
        TerminalStates:       definition.TerminalStates,
    }, nil
}
```

### Updated Prospect Domain Logic

The prospect's `CanTransitionTo` becomes config-driven:

```go
// Before (hardcoded):
func (ps ProspectStatus) CanTransitionTo(target ProspectStatus) bool {
    transitions := map[ProspectStatus][]ProspectStatus{
        ProspectStatusProspect:  {ProspectStatusApplicant, ProspectStatusRejected},
        ProspectStatusApplicant: {ProspectStatusInVetting, ProspectStatusApproved, ...},
        // ... hardcoded map
    }
    // ...
}

// After (config-driven):
func CanTransitionTo(current, target string, workflow *EffectiveWorkflow) bool {
    // Check universal transitions (closed, rejected)
    for _, ut := range workflow.UniversalTransitions {
        if target == ut {
            return true
        }
    }

    // Check if target is the next active stage
    return nextActiveStage(current, workflow) == target
}

func nextActiveStage(current string, workflow *EffectiveWorkflow) string {
    found := false
    for _, stage := range workflow.ActiveStages {
        if found {
            return stage.ID
        }
        if stage.ID == current {
            found = true
        }
    }
    return "" // current is the last stage (terminal)
}
```

---

## Frontend Adaptation

### Workflow-Aware Action Buttons

The frontend fetches the tenant's effective workflow and renders action buttons accordingly:

```typescript
// composables/useWorkflow.ts

interface WorkflowStage {
  id: string
  label: string
  required: boolean
}

interface EffectiveWorkflow {
  workflow_type: string           // e.g., "prospect_to_renter"
  active_stages: WorkflowStage[]
  universal_transitions: string[]
  terminal_states: string[]
  suspendable_states: string[]
}

export function useWorkflow(workflowType: string) {
  const workflow = ref<EffectiveWorkflow | null>(null)

  async function loadWorkflow() {
    // GET /api/v1/settings/workflows/:workflowType
    // Returns the effective workflow for the current tenant
    const response = await apiClient.get(`/settings/workflows/${workflowType}`)
    workflow.value = response.data.data
  }

  function nextStage(currentStatus: string): string | null {
    if (!workflow.value) return null
    const stages = workflow.value.active_stages
    const currentIndex = stages.findIndex(s => s.id === currentStatus)
    if (currentIndex === -1 || currentIndex === stages.length - 1) return null
    return stages[currentIndex + 1].id
  }

  function isStageEnabled(stageId: string): boolean {
    if (!workflow.value) return false
    return workflow.value.active_stages.some(s => s.id === stageId)
  }

  function canAdvance(currentStatus: string): boolean {
    return nextStage(currentStatus) !== null
  }

  function isTerminal(status: string): boolean {
    return workflow.value?.terminal_states.includes(status) ?? false
  }

  return {
    workflow,
    loadWorkflow,
    nextStage,
    isStageEnabled,
    canAdvance,
    isTerminal
  }
}
```

```vue
<!-- ProspectListView.vue (action buttons) -->
<template>
  <!-- Advance button: label and action adapt to whatever the next stage is -->
  <button
    v-if="canAdvance(prospect.status)"
    @click="advanceProspect(prospect)"
    class="p-1.5 rounded bg-green-500 text-white hover:bg-green-600"
    :title="advanceLabel(prospect.status)"
  >
    <ArrowRightIcon class="h-4 w-4" />
  </button>

  <!-- Reject: available from any non-terminal state -->
  <button
    v-if="!isTerminal(prospect.status)"
    @click="openRejectModal(prospect)"
    class="p-1.5 rounded bg-red-500 text-white hover:bg-red-600"
  >
    <XCircleIcon class="h-4 w-4" />
  </button>
</template>

<script setup>
const { nextStage, canAdvance, isTerminal, loadWorkflow } = useWorkflow('prospect_to_renter')

onMounted(() => loadWorkflow())

function advanceLabel(currentStatus: string): string {
  const next = nextStage(currentStatus)
  if (!next) return ''
  return t(`prospects.action.advance_to_${next}`, t(`prospects.status.${next}`))
}

async function advanceProspect(prospect: Prospect) {
  const next = nextStage(prospect.status)
  // Call generic advance endpoint: POST /prospects/:id/advance
  // Backend validates the transition using the same workflow config
  await prospectApi.advanceProspect(prospect.id, { target_status: next })
  fetchProspects()
}
</script>
```

### Workflow Progress Indicator

The detail view shows a step indicator reflecting only the enabled stages:

```vue
<!-- ProspectDetailView.vue -->
<div class="workflow-progress">
  <div
    v-for="(stage, index) in workflow.active_stages"
    :key="stage.id"
    class="workflow-step"
    :class="{
      'completed': isCompleted(stage.id, currentProspect.status),
      'current': stage.id === currentProspect.status,
      'upcoming': isUpcoming(stage.id, currentProspect.status)
    }"
  >
    <div class="step-marker">{{ index + 1 }}</div>
    <div class="step-label">{{ t(stage.label) }}</div>
  </div>
</div>
```

This means an agency with 7 active stages sees a 7-step indicator, while one with 5 active stages sees a 5-step indicator — same component, different config.

---

## Agency Settings UI

Agency administrators can customize their workflows through a settings page:

```
┌─────────────────────────────────────────────────────────────┐
│  Settings > Workflows > Prospect to Renter                  │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Country: Côte d'Ivoire                                     │
│  (Your country determines default regulations, required     │
│   documents, and payment methods.)                          │
│                                                             │
│  ─────────────────────────────────────────────────────────  │
│                                                             │
│  Workflow Stages:                                           │
│                                                             │
│  1. ● Prospect              [Required - cannot disable]     │
│  2. ☑ Property Visit         [Toggle: ON]                   │
│  3. ● Applicant             [Required - cannot disable]     │
│  4. ☑ Vetting & Interview    [Toggle: ON]                   │
│  5. ● Approved              [Required - cannot disable]     │
│  6. ☑ Lease & Invoice        [Toggle: ON]                   │
│  7. ☑ Payment Collection     [Toggle: ON]                   │
│  8. ☑ Pre-delivery Inspection [Toggle: ON]                  │
│  9. ☐ Delivery Meeting       [Toggle: OFF]                  │
│  10. ☑ Key Handover          [Toggle: ON]                   │
│  11. ● Renter               [Required - cannot disable]     │
│                                                             │
│  Effective pipeline:                                        │
│  Prospect → Visit → Applicant → Vetting → Approved →       │
│  Lease → Payment → Inspection → Keys → Renter              │
│                                                             │
│  [Reset to Defaults]                      [Save Changes]    │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

## Internationalization (i18n)

Workflow stages, transitions, and actions must be fully translated in both English and French. The existing i18n system uses dynamic key interpolation (`t(\`module.status.${value}\`)`) — configurable workflows follow the same pattern.

### Translation Key Convention

Every `workflow_type` generates a predictable set of i18n keys:

```
{module}.status.{stage_id}          → Stage/status display label
{module}.action.advance_to_{stage}  → Action button label ("Advance to Vetting")
{module}.timeline.{stage_id}        → Timeline/history description ("Vetting started")
{module}.workflow.{workflow_type}    → Workflow name ("Prospect to Renter")
```

The `label` field in `StageConfig` stores the i18n key (e.g., `"prospects.status.in_vetting"`), not the translated string. The frontend resolves it at render time via `t(stage.label)`.

### Required Translation Keys per Workflow

For `prospect_to_renter` (new stages added by the expanded pipeline):

```json
// src/locales/enhanced/en/prospects.json
{
  "status": {
    "prospect": "Prospect",
    "visiting": "Visiting",
    "applicant": "Applicant",
    "in_vetting": "In Vetting",
    "approved": "Approved",
    "lease_created": "Lease Created",
    "payment_received": "Payment Received",
    "pre_delivery": "Pre-Delivery Inspection",
    "delivering": "Delivery Meeting",
    "keys_handed_over": "Keys Handed Over",
    "renter": "Renter",
    "rejected": "Rejected",
    "closed": "Closed"
  },
  "action": {
    "advance_to_visiting": "Schedule Visit",
    "advance_to_applicant": "Submit Application",
    "advance_to_in_vetting": "Start Vetting",
    "advance_to_approved": "Approve",
    "advance_to_lease_created": "Create Lease",
    "advance_to_payment_received": "Record Payment",
    "advance_to_pre_delivery": "Schedule Inspection",
    "advance_to_delivering": "Start Delivery",
    "advance_to_keys_handed_over": "Hand Over Keys",
    "advance_to_renter": "Convert to Renter"
  },
  "timeline": {
    "prospect": "Prospect created",
    "visiting": "Property visit scheduled",
    "applicant": "Application submitted",
    "in_vetting": "Vetting started",
    "approved": "Prospect approved",
    "lease_created": "Lease created",
    "payment_received": "Payment received",
    "pre_delivery": "Pre-delivery inspection completed",
    "delivering": "Delivery meeting held",
    "keys_handed_over": "Keys handed over",
    "renter": "Converted to renter",
    "rejected": "Prospect rejected",
    "closed": "Prospect closed"
  }
}
```

```json
// src/locales/enhanced/fr/prospects.json
{
  "status": {
    "prospect": "Prospect",
    "visiting": "Visite",
    "applicant": "Candidat",
    "in_vetting": "En vérification",
    "approved": "Approuvé",
    "lease_created": "Bail créé",
    "payment_received": "Paiement reçu",
    "pre_delivery": "Pré-état des lieux",
    "delivering": "Remise",
    "keys_handed_over": "Clés remises",
    "renter": "Locataire",
    "rejected": "Rejeté",
    "closed": "Clôturé"
  },
  "action": {
    "advance_to_visiting": "Planifier une visite",
    "advance_to_applicant": "Soumettre la candidature",
    "advance_to_in_vetting": "Démarrer la vérification",
    "advance_to_approved": "Approuver",
    "advance_to_lease_created": "Créer le bail",
    "advance_to_payment_received": "Enregistrer le paiement",
    "advance_to_pre_delivery": "Planifier l'inspection",
    "advance_to_delivering": "Commencer la remise",
    "advance_to_keys_handed_over": "Remettre les clés",
    "advance_to_renter": "Convertir en locataire"
  },
  "timeline": {
    "prospect": "Prospect créé",
    "visiting": "Visite planifiée",
    "applicant": "Candidature soumise",
    "in_vetting": "Vérification démarrée",
    "approved": "Prospect approuvé",
    "lease_created": "Bail créé",
    "payment_received": "Paiement reçu",
    "pre_delivery": "Pré-état des lieux effectué",
    "delivering": "Réunion de remise tenue",
    "keys_handed_over": "Clés remises",
    "renter": "Converti en locataire",
    "rejected": "Prospect rejeté",
    "closed": "Prospect clôturé"
  }
}
```

### How Disabled Stages Affect i18n

When a stage is disabled in a tenant's workflow config, its translation keys still exist but are never rendered in the UI — the `useWorkflow` composable filters them out. No conditional translation loading is needed.

### Frontend Integration

The generic advance button resolves its label dynamically from `workflow_type` and the next stage:

```typescript
function advanceLabel(currentStatus: string): string {
  const next = nextStage(currentStatus)
  if (!next) return ''
  // Resolves to e.g., t('prospects.action.advance_to_in_vetting') → "Start Vetting"
  return t(`prospects.action.advance_to_${next}`)
}
```

The workflow progress indicator uses `stage.label` (which is already an i18n key):

```vue
<div v-for="stage in workflow.active_stages" :key="stage.id" class="workflow-step">
  <div class="step-label">{{ t(stage.label) }}</div>
</div>
```

The timeline/status history uses the `timeline` key family:

```vue
<div v-for="transition in statusHistory" :key="transition.id" class="timeline-item">
  <span>{{ t(`prospects.timeline.${transition.to_status}`) }}</span>
</div>
```

### Maintenance Module i18n (Existing Pattern)

The maintenance module already follows this convention with `maintenance.agency.status.*`, `maintenance.agency.actions.*`, and `maintenance.agency.timeline.*`. No structural changes are needed — just ensure new stages added to the configurable pipeline have corresponding translation keys.

---

## Database & Schema Changes

### Current State: `TenantSettings` Struct

The existing `TenantSettings` struct (in `internal/modules/auth/domain/tenant.go`) is a flat JSONB structure stored in the `tenant.organizations.settings` column:

```go
// Current production struct
type TenantSettings struct {
    AllowSelfRegistration bool              `json:"allow_self_registration"`
    DefaultUserRole       string            `json:"default_user_role"`
    SupportedLanguages    []string          `json:"supported_languages"`
    Timezone              string            `json:"timezone"`
    Currency              string            `json:"currency"`
    MaxUsers              int               `json:"max_users"`
    Features              map[string]bool   `json:"features"`
}
```

The `tenant.organizations` table stores settings as a `JSONB` column with no rigid schema, allowing additive changes without ALTER TABLE migrations.

### Proposed Changes to `TenantSettings`

Add two new fields to the struct:

```go
type TenantSettings struct {
    // Existing fields (unchanged)
    AllowSelfRegistration bool              `json:"allow_self_registration"`
    DefaultUserRole       string            `json:"default_user_role"`
    SupportedLanguages    []string          `json:"supported_languages"`
    Timezone              string            `json:"timezone"`
    Currency              string            `json:"currency"`
    MaxUsers              int               `json:"max_users"`
    Features              map[string]bool   `json:"features"`

    // NEW: Regulatory profile identifier (references tenant.regulatory_profiles table)
    RegulatoryProfile string `json:"regulatory_profile,omitempty"`

    // NEW: Per-workflow stage overrides (sparse — only stores deviations from profile defaults)
    Workflows map[string]TenantWorkflowOverrides `json:"workflows,omitempty"`
}

type TenantWorkflowOverrides struct {
    // Map of stage_id → enabled (true/false). Only stages that differ from profile defaults are stored.
    EnabledStages map[string]bool `json:"enabled_stages"`
}
```

### Table Summary

| What | Where it lives | Why |
|------|---------------|-----|
| **Workflow definitions** (full stage catalog) | Go code: `internal/shared/domain/workflow_definitions.go` | Version-controlled, tested, deterministic |
| **Regulatory profiles** (country defaults) | **New table:** `tenant.regulatory_profiles` (seeded via SQL migrations, editable by platform admin at runtime) | Same pattern as document templates — no filesystem loading |
| **Country-to-profile mapping** | `tenant.regulatory_profiles.countries` column (TEXT array per profile) | Stored alongside profile in DB; platform admin can reassign countries |
| **Tenant overrides** (agency customizations) | Existing `tenant.organizations.settings` JSONB column | No schema migration needed |
| **Transition history** | Existing per-entity `status_history` fields | Already stored on prospects, maintenance requests |

### Database Migration

A single data-only migration sets defaults for existing tenants. No `ALTER TABLE` is required because `settings` is already JSONB.

```sql
-- Migration: Set default regulatory profile for existing tenants
-- Purpose: Initialize workflow configuration for existing agencies
-- Date: 2026-XX-XX

-- Set default regulatory profile for all existing tenants that don't have one
UPDATE tenant.organizations
SET settings = settings || '{"regulatory_profile": "cote_divoire"}'::jsonb
WHERE settings IS NOT NULL
  AND NOT (settings ? 'regulatory_profile');

-- For tenants with NULL settings, initialize with defaults
UPDATE tenant.organizations
SET settings = '{
    "regulatory_profile": "cote_divoire",
    "workflows": {}
}'::jsonb
WHERE settings IS NULL;

-- Add a comment documenting the new settings keys
COMMENT ON COLUMN tenant.organizations.settings IS
    'JSONB tenant settings. Keys: allow_self_registration, default_user_role, '
    'supported_languages, timezone, currency, max_users, features, '
    'regulatory_profile (string, references compiled profile), '
    'workflows (object, sparse stage overrides per workflow)';
```

### Vault Policy Update

If `TenantSettings` is read through the API (which it is — `GET /api/v1/tenants/:id`), no Vault changes are needed. The workflow config is not a secret. The existing `maagi-api.hcl` policy already grants read access to tenant data.

### Maintenance Module: No Schema Changes

The maintenance module already has the infrastructure this proposal needs:

- **`status` column** on `maintenance_management.maintenance_requests` — stores current state
- **`previous_status` column** — stores state before on-hold (used for resume)
- **`status_history` JSONB array** — stores full transition log with timestamps and reasons
- **`priority` column** — used by domain logic for auto-approval (not part of the workflow config)

Other modules (prospects, leases) already follow the same pattern with `status` and `status_history` fields. No schema changes are needed to support configurable pipelines — the pipeline configuration only changes **which transitions are allowed**, not how transitions are stored.

### Entity-Level Workflow Tracking

For entities that progress through a pipeline, no new columns are needed. The existing `status` field tracks the current position. The `status_history` (already present on prospects and maintenance requests) tracks the path taken.

When a stage is skipped (because the tenant disabled it), it simply doesn't appear in `status_history` — the entity advances directly to the next enabled stage. This is a behavioral change, not a data model change.

### Regulatory Profile Storage (Database-Seeded)

Profiles are **seeded directly in the database via SQL migrations**, following the same pattern as document templates (see migration `20260319000004_seed_default_document_templates.sql`). They are **not loaded from the filesystem at runtime** — this avoids the cache-clearing and stale-data issues encountered with document templates.

```sql
-- Profiles are seeded in migrations (see Database Migration section below)
-- At runtime, profiles are read from tenant.regulatory_profiles table
-- Platform admin can edit via admin API
-- New profiles are added via new migrations (version-controlled, PR-reviewed)
```

**At runtime**, profiles are read from the `tenant.regulatory_profiles` table. New profiles or updates to existing profiles are delivered through database migrations — the same deploy-and-migrate flow used for everything else.

Rationale:
- SQL migrations are version-controlled and PR-reviewed (same guarantees as code)
- No filesystem loading, no cache invalidation, no stale-data bugs
- Consistent with the document templates pattern already proven in production
- Platform admin can further adjust profiles at runtime via API
- Tenants cannot see or modify profiles — they only experience their effects

### Summary of Changes by Layer

| Layer | Change | Effort |
|-------|--------|--------|
| **SQL Migration** | Create `tenant.regulatory_profiles` table + seed profiles; set `regulatory_profile` default on existing tenants | Small |
| **Go struct** | Add `RegulatoryProfile` and `Workflows` to `TenantSettings` | Small |
| **Go domain** | New `WorkflowDefinition`, `TenantWorkflowOverrides`, `EffectiveWorkflow` types | Small |
| **Go shared service** | New `WorkflowConfigService` (resolves effective workflow from DB profile + tenant overrides) | Medium |
| **Go module services** | Replace hardcoded `CanTransitionTo` with config-driven check | Medium per module |
| **REST API** | New `GET/PUT /settings/workflows/:workflowType` (tenant); new `GET/PUT /tenants/regulatory-profiles/:id` (system admin) | Small |
| **Maintenance module** | Refactor existing transition logic to use shared service | Medium (mostly wiring) |
| **Frontend - i18n** | Add `status`, `action`, `timeline` keys for all new workflow stages (en + fr) | Small |
| **Frontend - composable** | New `useWorkflow` composable | Small |
| **Frontend - agency settings** | Workflow stage toggle UI | Medium |
| **Frontend - system admin** | Regulatory profile management UI | Medium |

---

## Platform Admin: Regulatory Profile Management

### Following the Document Templates Pattern

The regulatory profile management follows the same dual-tier pattern already established by the **document templates system**:

| Aspect | Document Templates | Regulatory Profiles |
|--------|-------------------|---------------------|
| **System-level defaults** | 11 system templates seeded via migrations, `is_system_template=true` | Profiles compiled in Go code, shipped with deploys |
| **Tenant visibility** | Tenants see system templates as read-only defaults | Tenants see their country's regulations as immutable facts |
| **Tenant customization** | Clone system template → edit as tenant template | Toggle optional stages/documents within profile constraints |
| **Platform admin access** | System admin manages templates via migrations | System admin manages profiles via code + admin UI |
| **Protection** | `is_system_template` flag blocks tenant edits | Profile settings not exposed in tenant settings API |

### System Admin UI for Profile Management

Platform administrators (ADMIN_DASHBOARD, system tenant) need the ability to:

1. **View all regulatory profiles** — list profiles with country mappings and a summary of their settings
2. **Edit profile settings** — update document requirements, payment methods, workflow defaults, tax rules
3. **Map countries to profiles** — assign or reassign country-to-profile mappings
4. **Preview impact** — see which tenants are affected by a profile change and what would change for them
5. **Audit trail** — track who changed what and when (profiles are version-controlled in Git, but runtime overrides need audit logging)

```
┌─────────────────────────────────────────────────────────────┐
│  System Admin > Regulatory Profiles                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Profile: Côte d'Ivoire (cote_divoire)                      │
│  Countries: CI, BF, ML, TG, BJ (5 countries)               │
│  Tenants using this profile: 12                             │
│                                                             │
│  ─────────────────────────────────────────────────────────  │
│                                                             │
│  Workflow Defaults:                                         │
│  All stages enabled by default ☑                            │
│                                                             │
│  Required Documents (regulatory):                           │
│  ● CNI or Passport               [Cannot be made optional]  │
│  ● Commercial Register (RCCM)    [Cannot be made optional]  │
│  ● Tax Reporting (Attestation)   [Cannot be made optional]  │
│                                                             │
│  Default Documents (agency can toggle):                     │
│  ☑ Employment status letter                                 │
│  ☑ Last 3 pay stubs                                         │
│  ☑ Previous landlord statements                             │
│                                                             │
│  Payment Methods:                                           │
│  ☑ Mobile Money (default)                                   │
│  ☑ Bank Transfer                                            │
│  ☑ Cash                                                     │
│                                                             │
│  Tax & Lease:                                               │
│  VAT on residential rent: No                                │
│  Lease legalization: Required (tax authority or stamp)       │
│  Deposit limit: 6 months max (market default: 3)            │
│                                                             │
│  [View Affected Tenants]            [Save & Deploy]         │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Storage: Migration-Seeded Database Table

Profiles are seeded directly in SQL migrations — **not loaded from the filesystem at startup**. This avoids the cache-clearing and stale-data issues encountered with the document templates system. The pattern mirrors `20260319000004_seed_default_document_templates.sql`.

**Database table** (new):

```sql
-- Migration: Create regulatory profiles table and seed initial profiles
-- Purpose: System-wide regulatory configuration per country/region

CREATE TABLE IF NOT EXISTS tenant.regulatory_profiles (
    id              TEXT PRIMARY KEY,        -- e.g., "cote_divoire"
    name            TEXT NOT NULL,           -- display name
    region          TEXT NOT NULL,           -- e.g., "west_africa"
    countries       TEXT[] NOT NULL,         -- ISO 3166-1 alpha-2 codes mapped to this profile
    config          JSONB NOT NULL,          -- full profile config (workflows, documents, payments, tax, lease)
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_by      UUID                     -- system admin who last modified
);

-- RLS: only system tenant can write; all tenants can read
ALTER TABLE tenant.regulatory_profiles ENABLE ROW LEVEL SECURITY;

CREATE POLICY profiles_read_all ON tenant.regulatory_profiles
    FOR SELECT USING (true);

CREATE POLICY profiles_write_system ON tenant.regulatory_profiles
    FOR ALL USING (
        current_setting('app.current_tenant', true) = '00000000-0000-0000-0000-000000000001'
    );

-- Seed profiles directly in migration (same pattern as document templates)
INSERT INTO tenant.regulatory_profiles (id, name, region, countries, config) VALUES
(
    'cote_divoire',
    'Côte d''Ivoire',
    'west_africa',
    ARRAY['CI', 'BF', 'ML', 'TG', 'BJ'],
    '{
        "currency": "XOF",
        "workflows": {
            "prospect_to_renter": {
                "enabled_stages": {
                    "visiting": true, "in_vetting": true, "lease_created": true,
                    "payment_received": true, "pre_delivery": true,
                    "delivering": true, "keys_handed_over": true
                }
            }
        },
        "documents": { ... },
        "payment_methods": { "available": ["mobile_money", "bank_transfer", "cash"], "default": "mobile_money" },
        "lease": { "legalization": { "required": true }, "deposit": { "max_months": 6, "market_default_months": 3 } },
        "tax": { "vat_on_residential_rent": false, "stamp_duty_on_lease": true }
    }'::jsonb
),
(
    'france',
    'France',
    'europe',
    ARRAY['FR'],
    '{
        "currency": "EUR",
        "workflows": {
            "prospect_to_renter": {
                "enabled_stages": {
                    "visiting": true, "in_vetting": true, "lease_created": true,
                    "payment_received": true, "pre_delivery": true,
                    "delivering": false, "keys_handed_over": true
                }
            }
        },
        "documents": { ... },
        "payment_methods": { "available": ["bank_transfer", "direct_debit"], "default": "direct_debit" },
        "lease": { "legalization": { "required": false }, "deposit": { "statutory_limit": 1, "max_months": 1 } },
        "tax": { "vat_on_residential_rent": false, "stamp_duty_on_lease": false }
    }'::jsonb
)
ON CONFLICT (id) DO NOTHING;  -- Don't overwrite admin edits on re-migration

COMMENT ON TABLE tenant.regulatory_profiles IS
    'System-wide regulatory profiles seeded via migrations, editable at runtime by platform admin.';
```

**Adding new profiles or updating defaults**: Create a new migration. Use `ON CONFLICT (id) DO NOTHING` to preserve admin edits, or `ON CONFLICT (id) DO UPDATE` when a legal requirement change must override existing config.

### API Endpoints (System Admin Only)

```
GET    /api/v1/tenants/regulatory-profiles              List all profiles
GET    /api/v1/tenants/regulatory-profiles/:id           Get profile detail
PUT    /api/v1/tenants/regulatory-profiles/:id           Update profile config
GET    /api/v1/tenants/regulatory-profiles/:id/tenants   List tenants using this profile
POST   /api/v1/tenants/regulatory-profiles/:id/preview   Preview impact of changes
```

These endpoints are protected by `SystemAdminOnlyMiddleware()` and restricted to the `platform_administrator` role (system tenant only), following the same pattern as existing system-admin-only tenant management endpoints under `/api/v1/tenants/`.

### Updated Resolution Flow

With the database-backed profiles, the `WorkflowConfigService` resolution becomes:

```
1. Fetch tenant → get tenant.settings.regulatory_profile (e.g., "cote_divoire")
2. Fetch profile from tenant.regulatory_profiles table (cached, refreshed on change)
3. Apply tenant.settings.workflows overrides (sparse — only deviations)
4. Return effective workflow config
```

The tenant never interacts with step 2 — it's invisible infrastructure.

---

## Migration Strategy

### Phase 1: Foundation (no breaking changes)

1. Add `regulatory_profile` field to tenant settings (default: `"cote_divoire"` for existing tenants)
2. Create `WorkflowConfigService` that resolves effective workflow
3. Existing hardcoded `CanTransitionTo` delegates to the new service
4. All stages default to enabled — behavior is identical to today
5. Frontend fetches workflow config but renders the same buttons as before

### Phase 2: Backend config-driven transitions

1. Replace hardcoded transition map with config-driven logic
2. Add `GET /api/v1/settings/workflows/:id` endpoint
3. Add `PUT /api/v1/settings/workflows/:id` endpoint (agency admin only)
4. Add workflow settings page to agency admin UI

### Phase 3: Multi-profile support

1. Add France, Morocco, Senegal profiles
2. Allow profile selection during tenant onboarding
3. Profile drives document requirements and payment method lists
4. Add document requirement configuration to settings UI

### Phase 4: Cross-module workflows

1. Apply the pattern to payment collection, maintenance, lease renewal
2. Each module defines its stage catalog
3. Tenant settings expand to cover all workflows

---

## Runtime Workflow Changes: Impact on In-Flight Entities

When a tenant modifies their workflow configuration (e.g., disabling a stage), entities already in the pipeline may be affected. There are three scenarios to consider.

### Scenario 1: Entity Has Already Passed a Disabled Stage

A prospect went through `in_vetting` last week. Today the tenant disables `in_vetting`.

**No impact.** The prospect is now at `approved` (or later). The `status_history` JSONB array still records the `in_vetting` transition — it is an immutable audit log. Disabling a stage only affects future entities. Historical data is never modified.

### Scenario 2: Entity Hasn't Reached a Disabled Stage Yet

A prospect is at `prospect`. The tenant disables `visiting`.

**No impact.** When this prospect advances, `nextActiveStage("prospect", workflow)` skips `visiting` and returns `applicant`. The prospect never enters the disabled stage. This is the normal "skip" behavior the pipeline is designed for.

### Scenario 3: Entity Is Currently AT a Disabled Stage

A prospect is sitting at `in_vetting` right now. The tenant disables `in_vetting`.

**This is the real edge case.** The entity's `status` column says `in_vetting`, but that stage no longer exists in the active pipeline.

#### Resolution: Allow Forward Exit

The entity can still advance forward. `GetAvailableTransitions` looks up the entity's current position in the **full** ordered stage catalog (not just active stages), then finds the next **active** stage after it:

```go
func nextActiveStage(current string, workflow *EffectiveWorkflow) string {
    // Look up position in the FULL stage catalog (all stages, including disabled)
    definition := getFullDefinition(workflow.WorkflowType)
    foundCurrent := false
    for _, stage := range definition.Stages {
        if stage.ID == current {
            foundCurrent = true
            continue
        }
        if foundCurrent {
            // Is this stage active in the tenant's config?
            if isActive(stage, workflow) {
                return stage.ID
            }
        }
    }
    return ""
}
```

The entity at `in_vetting` can advance to `approved` (next active stage). It just means no **new** entities will enter `in_vetting`. The stage was valid when the entity entered it, and advancing forward is always safe.

#### Why Not Block the Config Change?

Blocking the change ("Cannot disable 'in_vetting' — 3 prospects are currently at this stage") is overly restrictive. A tenant with a large pipeline might always have entities at every stage, making it impossible to ever change configuration.

#### Why Not Auto-Advance Stranded Entities?

Automatically moving all entities at a disabled stage to the next active stage is dangerous. Some transitions have required data or side effects (e.g., `submit_application` requires documents, `approve` publishes an event). Auto-advancing would skip that business logic.

### Warning on Save

When the tenant saves a workflow config change, the API checks for affected entities and returns a **warning** (not an error):

```json
// PUT /api/v1/settings/workflows/prospect_to_renter
// Response:
{
  "success": true,
  "message": "Workflow updated",
  "data": {
    "warnings": [
      {
        "stage": "in_vetting",
        "action": "disabled",
        "affected_count": 3,
        "message": "3 prospects are currently at 'In Vetting'. They can still advance to the next stage but no new prospects will enter this stage."
      }
    ]
  }
}
```

The agency settings UI displays this warning before confirming:

```
┌─────────────────────────────────────────────────────────────┐
│  ⚠ Workflow Change Warning                                  │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  You are disabling the following stages:                    │
│                                                             │
│  • In Vetting — 3 prospects currently at this stage         │
│    They can still advance forward, but no new prospects     │
│    will enter this stage.                                   │
│                                                             │
│  • Delivery Meeting — 0 prospects affected                  │
│                                                             │
│                     [Cancel]    [Save Anyway]                │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Frontend: Status Badge vs. Progress Indicator

Two frontend components render status differently:

**Status badge** (`{{ t(\`prospects.status.${prospect.status}\`) }}`): Uses i18n keys directly, **not** the workflow config. Translation keys exist for all stages regardless of whether they're enabled. The badge always renders correctly — no change needed.

**Progress indicator** (workflow step bar): Shows only active stages from `workflow.active_stages`. If the entity's current status isn't in the active list, the component needs to detect this:

```typescript
function isAtLegacyStage(status: string): boolean {
  return workflow.value != null &&
         !workflow.value.active_stages.some(s => s.id === status) &&
         !workflow.value.terminal_states.includes(status)
}
```

When `isAtLegacyStage` is true, the progress indicator can either:
- Show the entity's current stage as a highlighted "extra" step between the relevant active stages
- Display a notice: "This prospect is at a stage that is no longer active in your workflow. Advance to continue."

### Affected Count Query

The warning requires counting entities at each stage. This is a lightweight query per stage being disabled:

```go
// Called when saving workflow config changes
func (s *WorkflowConfigService) CheckAffectedEntities(
    ctx context.Context, tenantID domain.ID, workflowType string,
    disabledStages []string,
) []StageWarning {
    var warnings []StageWarning
    for _, stageID := range disabledStages {
        count := s.countEntitiesAtStage(ctx, tenantID, workflowType, stageID)
        if count > 0 {
            warnings = append(warnings, StageWarning{
                Stage:         stageID,
                AffectedCount: count,
            })
        }
    }
    return warnings
}
```

The entity table to query depends on `workflowType`:
- `"prospect_to_renter"` → `rental.prospects WHERE tenant_id = $1 AND status = $2`
- `"maintenance_request"` → `maintenance_management.maintenance_requests WHERE tenant_id = $1 AND status = $2`

This mapping is registered per module during bootstrap.

---

## Comparison with Workflow Engine Proposal

A separate proposal exists at `docs/proposals/agency/workflows/workflow_engine_architecture_go_postgres_rls_apis.md` that takes a more engine-oriented approach. This section documents what we absorb from it, what we defer, and what we reject.

### What We Absorb

| Concept | From Engine Proposal | How We Incorporate |
|---------|---------------------|-------------------|
| **`workflow_type` as standard schema field** | `workflow_type` field on workflow configs for identification and routing | Adopted as a first-class field on `WorkflowDefinition` — used for lookup, i18n key resolution, API routing, and tenant override keys |
| **RLS for tenant isolation** | RLS on `agency_workflows` table with `app.current_agency` session var | Apply RLS to `tenant.regulatory_profiles` table; tenant workflow overrides are already in RLS-protected `tenant.organizations` |
| **Unified transition endpoint** | `POST /workflow-instances/{id}/next` | Adopted as `POST /{module}/{entity}/:id/transition`. See [Endpoint Clarification](#endpoint-clarification-transition-vs-workflow-instances) below. |
| **Available transitions query** | `GET /workflow-instances/{id}` returns current state | Adopted as `GET /{module}/{entity}/:id/transitions` — returns available actions for the entity's current status based on the tenant's workflow config |
| **NATS event subjects for transitions** | `workflow.events.payment.received` etc. | Adopt subject convention: `workflow.{module}.{entity_id}.{event}` for transition events published to NATS JetStream |
| **Idempotent event processing** | Store processed event IDs, dedup on consume | Already built into NATS JetStream via message deduplication; apply to workflow transition events |

### What We Defer (Potentially Useful Later)

| Concept | From Engine Proposal | Why Defer |
|---------|---------------------|-----------|
| **Workflow instances table** | Separate `workflow_instances` table tracking `current_step`, `context` JSONB | Not needed now — entities already track their own `status` and `status_history`. If we later need cross-entity orchestration (e.g., a "move-in" workflow spanning lease + payment + inspection entities), a workflow instance table would coordinate them. |
| **Workflow versioning** | `version` field on workflow configs | Currently unnecessary — all stages enabled by default means config changes are additive (toggle off). If we add breaking config changes later, versioning prevents in-flight entities from being affected. |
| **Async worker separation** | Dedicated `worker` container consuming NATS events | Currently transitions are synchronous API calls. As we add more post-transition side effects (email, SMS, document generation), a dedicated worker becomes valuable. |

### What We Reject

| Concept | From Engine Proposal | Why Reject |
|---------|---------------------|-----------|
| **Step handlers (per-step Execute interface)** | `StepHandler.Execute()` for each step type (task, form, payment) | Over-abstraction for our use case. Our modules already have domain services with business logic. Adding a handler layer creates indirection without benefit. |
| **Rules engine (if/then conditions)** | JSON-based rules with operators: `eq`, `neq`, `gt`, `lt`, `in` | Turns configuration into a programming language. Our approach: module domain services handle conditional logic (e.g., auto-approval for urgent maintenance). Pipeline engine stays simple. |
| **Reorderable steps** | Steps have `order` field, can be rearranged | Creates invalid business logic. Our stages have a fixed domain-driven sequence; agencies toggle optional stages on/off but cannot reorder. |
| **Per-agency workflow definitions stored in DB** | `agency_workflows` table with full JSONB config per tenant | Over-flexible. Our approach: compiled stage catalog + sparse tenant overrides. Prevents tenants from creating invalid workflows. |

### Endpoint Clarification: `/transition` vs. `/workflow-instances/{id}/next`

The engine proposal introduces a generic `POST /workflow-instances/{id}/next` endpoint that operates on a separate `workflow_instances` table. Our approach does **not** use that endpoint or that table. Instead, each module has its own transition endpoint on the entity resource:

| Engine Proposal | This Proposal | Why Different |
|----------------|---------------|---------------|
| `POST /workflow-instances/{id}/next` | `POST /maintenance/requests/:id/transition` | No separate instance table — the entity IS the instance |
| `GET /workflow-instances/{id}` | `GET /maintenance/requests/:id/transitions` | Returns available actions, not instance metadata |
| Generic across all modules | Module-specific URLs | Each module has its own entity type, route prefix, and action-specific parameters |
| Operates on `workflow_instances.current_step` | Operates on `entity.status` column | No indirection — status lives on the business entity |

The endpoints serve the same **purpose** (advance an entity through a workflow) but differ in **abstraction level**. The engine proposal abstracts workflows away from entities; our approach keeps workflows tightly coupled to their entities.

There is also **no overlap** between `GET /:id/transitions` (returns available actions for a specific entity based on its current status) and `GET /settings/workflows/:workflowType` (returns the full effective pipeline config for the tenant). They serve different consumers:

| Endpoint | Consumer | Returns |
|----------|----------|---------|
| `GET /settings/workflows/:workflowType` | Settings UI, progress indicator | Full pipeline: all active stages, their labels, order |
| `GET /{entity}/:id/transitions` | Action buttons on list/detail views | Available actions for this specific entity right now |

The settings endpoint answers "what does this tenant's pipeline look like?" The transitions endpoint answers "what can I do with this specific prospect/request right now?"

### Summary

The engine proposal is well-designed for a system where workflows are **fundamentally different per tenant** — different steps, different order, different conditions. Our system has **the same fundamental workflow per module** with **optional stages toggled per tenant**. The simpler model (this proposal) is the right fit now. The engine proposal's RLS patterns and event subject conventions are worth adopting; the execution engine and rules system are not.

---

## Pros and Cons: Moving to Configurable Workflows

This section evaluates whether the migration is worth the effort, considering what we gain, what we lose, and what risks we accept.

### What We Gain

| Benefit | Impact | Who Benefits |
|---------|--------|-------------|
| **Per-tenant workflow customization** | Agencies can disable stages that don't match their operations (e.g., skip formal vetting, skip pre-delivery inspection) | Agency admins, agency staff (less friction) |
| **Multi-country regulatory support** | Different default workflows per country without code changes — just a different profile | Product team (new market = new profile, not new code) |
| **Single code path for all tenants** | No if/else branching per tenant or country in the application code — the pipeline config drives behavior | Engineering (fewer bugs, easier testing) |
| **Unified transition API across modules** | Prospect module gets the same `POST /transition` + `GET /transitions` pattern maintenance already has | Frontend (consistent API), backend (consistent pattern) |
| **Frontend simplification** | Replace hardcoded `canSubmitApplication`, `canStartVetting`, `canApprove`, `canConvertToRenter` computed properties with one `useWorkflow` composable and one generic advance button | Frontend (less code, fewer places to update when workflow changes) |
| **Self-service configuration** | Agencies customize their workflow without contacting support or waiting for a deploy | Product/support (fewer support tickets), agencies (autonomy) |
| **Expanded prospect pipeline** | New stages (visiting, lease creation, payment, inspection, delivery, key handover) capture the full business process instead of stopping at "approved" | Agencies (full process visibility), reporting (pipeline analytics) |
| **i18n consistency** | All stage labels, action buttons, and timeline descriptions follow a predictable key convention, making translation maintenance systematic | Translators, frontend devs |

### What We Lose or Pay

| Cost | Impact | Severity |
|------|--------|----------|
| **Migration effort** | Maintenance: medium (replace switch, wire service). Prospect: larger (new endpoint, new stages, new columns, frontend rewrite of action buttons) | **Medium** — spread across two modules, can be phased |
| **Runtime complexity** | Every transition now requires a `WorkflowConfigService.ResolveWorkflow()` call (fetch tenant → fetch profile → merge overrides → compute active stages) instead of a direct method call | **Low** — cacheable; profile rarely changes; comparable to a permission check |
| **New shared service dependency** | All modules that adopt configurable workflows depend on `WorkflowConfigService` — a new shared service that doesn't exist yet | **Low** — it's a thin resolver with clear inputs/outputs; no complex state |
| **Config-driven debugging** | When a transition fails, developers must check the tenant's workflow config in addition to the code — "is this stage enabled for this tenant?" | **Low** — `GET /settings/workflows/:type` makes this inspectable; logging can include effective config |
| **Stranded entity edge case** | Entities at a disabled stage need forward-exit logic (addressed in section 14) | **Low** — handled by design; warning on save |
| **Frontend migration** | Existing hardcoded action buttons in `ProspectListView` and `ProspectDetailView` must be replaced with `useWorkflow`-driven rendering | **Medium** — but results in less code overall |
| **New database table** | `tenant.regulatory_profiles` — new table with RLS | **Low** — simple schema, seeded via migration |
| **Testing surface** | Must test workflows with different stage configurations (all enabled, some disabled, edge cases) | **Medium** — but fewer code paths than hardcoded per-status logic |

### What Stays the Same (Zero Cost)

| Aspect | Why No Cost |
|--------|------------|
| Domain methods (`Approve`, `Reject`, `Assign`, etc.) | Business logic stays in the domain — the pipeline only controls which transitions are offered, not how they execute |
| Domain events | Same events published on the same transitions |
| Database schema (existing columns) | `status`, `status_history`, lifecycle timestamps — all unchanged |
| Legacy per-action endpoints | Kept for backward compatibility — no breaking change |
| On-hold/resume logic | Module-specific, not touched by the pipeline engine |
| Repository layer | No changes to how entities are persisted |

### Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Tenant disables a required business step (e.g., payment) | Medium | High — could create incomplete processes | Required stages cannot be disabled; only optional stages are toggleable |
| Config cache becomes stale | Low | Medium — wrong transitions offered | Cache invalidation on `PUT /settings/workflows/:type`; fail-closed (all stages enabled if config missing) |
| Workflow config adds latency to transitions | Low | Low — one extra DB read | Cache resolved workflow per tenant; profile changes are rare |
| Migration breaks existing functionality | Low | High | Phased rollout: all stages enabled by default = identical behavior; toggle feature behind feature flag |
| Support burden from confused agency admins | Medium | Low | Clear UI with "Required — cannot disable" labels; reset-to-defaults button; warning on save |

### Decision: Is It Worth It?

**Yes, but phase it.**

The value is strongest for the **prospect module**, where the current 7-state pipeline doesn't capture the full business process (lease, payment, inspection, delivery are all handled outside the system). Expanding to 11 states and making optional stages toggleable fills a real product gap.

For the **maintenance module**, the value is lower in the short term — the current 12-state pipeline works. The main benefit is consistency (same pattern everywhere) and future flexibility (agencies that handle vendor management externally can skip `assigned` and `quote_received`).

**Recommended phasing:**

| Phase | Scope | Value | Effort |
|-------|-------|-------|--------|
| **Phase 1** | `WorkflowConfigService` + `regulatory_profiles` table + prospect pipeline expansion | High — fills the product gap, enables multi-country | Medium |
| **Phase 2** | Maintenance module migration | Medium — consistency, future flexibility | Medium |
| **Phase 3** | Payment collection + lease renewal workflows | Medium — completes the pattern | Small per module |
| **Phase 4** | Agency settings UI for workflow toggles | High — unlocks self-service | Medium (frontend) |

Phases 1 and 4 deliver the most user-facing value. Phase 2 is an engineering consistency win. Phase 3 can wait until those modules need customization.

---

## What We Explicitly Avoid

| Temptation | Why We Avoid It |
|------------|-----------------|
| **Generic workflow engine (BPMN)** | Massive implementation cost, debugging nightmare, most agencies will never use it |
| **Visual drag-and-drop workflow editor** | Same as above; the toggle UI covers 99% of needs |
| **Custom stages defined by tenants** | Testing combinatorial explosion; support burden; data model complexity |
| **Reorderable stages** | Creates invalid business logic; the sequence is domain-driven |
| **Conditional branching (if/else in workflows)** | Turns a configuration into a programming language; skip-logic is sufficient |
| **Per-stage custom fields** | Better handled by the document/form system, not the workflow engine |
| **Workflow versioning per tenant** | A single effective config is sufficient; changes take effect immediately |
| **Marketplace for workflow templates** | Premature; profiles cover this need |

---

## Decision Log

| # | Decision | Rationale | Date |
|---|----------|-----------|------|
| 1 | Fixed superset of stages, not custom | Keeps testing manageable, prevents invalid states | 2026-03-20 |
| 2 | Profiles compiled in code, not DB | Legal requirements need PR review, not admin UI edits | 2026-03-20 |
| 3 | Skip disabled stages, don't branch | Linear progression is simpler to reason about and debug | 2026-03-20 |
| 4 | Tenant overrides stored in existing `tenant.settings` JSONB | No schema migration needed; consistent with existing pattern | 2026-03-20 |
| 5 | Single `advance` endpoint instead of per-transition endpoints | Reduces API surface; backend validates using workflow config | 2026-03-20 |
| 6 | Fail closed (all stages enabled if config missing) | Prevents agencies from accidentally creating incomplete processes | 2026-03-20 |
| 7 | No new tables — workflow config in existing JSONB column | Consistent with current `TenantSettings` pattern; zero-downtime migration | 2026-03-20 |
| 8 | Maintenance module's unified transition API as reference implementation | Already proven in production; validates single-endpoint approach | 2026-03-20 |
| 9 | On-hold/resume with `previous_status` generalized to all workflows | Maintenance module proved this pattern; avoids per-module reinvention | 2026-03-20 |
| 10 | Per-stage business rules stay in module domain services, not in pipeline engine | Keeps the pipeline simple (order + enablement); modules own their conditional logic | 2026-03-20 |
| 11 | Regulatory profiles transparent to tenants — auto-assigned by country | Tenants shouldn't manage legal compliance; reduces cognitive load | 2026-03-20 |
| 12 | Platform admin manages profiles following document templates pattern | Proven dual-tier pattern (system-level defaults + tenant customization) already in codebase | 2026-03-20 |
| 13 | Hybrid profile storage: seeded from code, editable in DB by platform admin | Version-controlled defaults (code) + runtime adjustments (DB) without redeploy | 2026-03-20 |
| 14 | Absorb RLS, `workflow_type`, and event conventions from workflow engine proposal; reject rules engine and step handlers | Right level of complexity; avoid over-engineering while adopting proven patterns | 2026-03-20 |
| 15 | `workflow_type` is a first-class field on all workflow definitions | Standard schema identity for lookup, i18n, API routing, and multi-workflow tenant overrides | 2026-03-20 |
| 16 | Profiles seeded via SQL migrations, not loaded from filesystem | Avoids cache/stale-data issues seen with document templates; consistent deploy-and-migrate flow | 2026-03-20 |
| 17 | System admin API under `/api/v1/tenants/regulatory-profiles/` not `/admin/` | Consistent with existing system admin endpoints which use `/tenants/` + `SystemAdminOnlyMiddleware()` | 2026-03-20 |
| 18 | Stranded entities at disabled stages can advance forward (not blocked, not auto-advanced) | Blocking is too restrictive; auto-advancing skips business logic; forward exit is always safe | 2026-03-21 |
| 19 | Warn (don't error) when disabling a stage with in-flight entities | Agency needs flexibility; warning with affected count lets them make an informed decision | 2026-03-21 |
| 20 | Status history is immutable — config changes never modify historical transitions | Audit integrity; the history records what actually happened at the time | 2026-03-21 |

---

## Deferred follow-ups (2026-11-09)

The tenant-admin Workflows screen was redesigned on the frontend to honor three
product corrections: (1) don't present fundamental lifecycle/domain states
(expired, terminated, overpaid, written-off) as on/off toggles; (2) keep
financial policy (overpayment, partial payments) out of Workflows — it lives
under Payments / Payouts; (3) protect renter conversion — lease signing and the
initial payment read as mandatory milestones. The screen now shows mandatory
milestones (read-only), optional steps (the only toggles), and an exception/
end-state row built from `terminal_states` / `universal_transitions` /
`reopenable_states` / `suspendable_states`.

Two backend changes were **deferred** (they alter seeded data / runtime and were
split out deliberately):

1. **Add a `configurable` flag to stage definitions.** The backend models only
   `required` (one axis). The step-vs-state distinction currently lives in a
   documented frontend map (`CONFIGURABLE_STEPS` / `FORCED_MILESTONES` in
   `ConfigWorkflowsPanel.vue`). The durable home is a per-stage `configurable`
   field in `configs/reference/workflow_definitions.json` → `StageConfig`
   (`internal/shared/domain/workflow.go`) → the handler DTO → the FE type.
   Reseed is non-breaking (`ON CONFLICT DO UPDATE`). Once shipped, the frontend
   map is removed.

2. **Hard-enforce the conversion gate.** `lease_created` and `payment_received`
   are `required:false` in `prospect_to_renter` (Axis-1 lets agencies handle
   those outside MAAGI). The redesigned FE *presents* them as mandatory, but only
   flipping both to `required:true` in the definition stops the engine from
   skipping approved → renter. Product-owner-directed; carries a runtime/behavior
   change for any tenant that had disabled them (self-heals — required stages are
   always appended on resolve).

Also noted: the Owner Account Payout mockup shows a "Require approval for payout"
step, but `owner_account_payout` has **no approval stage** in the definition —
surfacing one as configurable would require adding that stage to the workflow.

---

**Document Version:** 1.6
**Last Updated:** 2026-11-09
**Status:** Shipped (backend) — code-verified 2026-08-08 (see docs/BACKLOG.md §C). Frontend Workflows screen redesigned 2026-11-09; two backend follow-ups deferred (above).
