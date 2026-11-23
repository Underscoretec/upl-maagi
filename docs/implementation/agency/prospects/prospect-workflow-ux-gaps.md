# Prospect Workflow UX Gaps

**Date:** 2026-04-25
**Status:** Open — identified during template-workflow integration testing

## Issues

### 1. Validation errors in English only
- The email validation message ("A part followed by '@' should not contain the symbol ' '") is from the browser's native `input[type=email]` validation, not i18n-controlled
- **Fix:** Use custom validation with i18n error messages instead of relying on browser defaults

### 2. Missing i18n key for "Schedule Visit" action
- The prospect detail view shows raw i18n key: `prospects.action.advance_to_schedule_visit`
- The `newStageActions` computed renders config-driven actions that don't have i18n mappings
- **Fix:** Add action label translations for all workflow stage transitions

### 3. No property selection during prospect creation or application
- The create prospect form has no property selector
- The proforma invoice requires a property to calculate rent, but `InterestedProperties` is empty for manually created prospects
- **Proposed UX:**
  - **Create prospect:** Add a rich property selector modal (similar to the properties list view)
    showing property name, address, type, and available units. Multi-select up to 3 properties.
    Each property row expands to show available units with rent amounts.
  - **Schedule visit:** Show the selected properties + units, allow picking visit date/time
    via an **agency-wide calendar** showing all scheduled visits, maintenance appointments,
    and other events — so the agent can find available slots.
  - **Submit application:** Pick one property+unit from the interested list to apply for.
  - **Proforma generation:** Use the selected property+unit's rent for the invoice.
- **Calendar requirement:** An agency-wide calendar view is needed for visit scheduling.
  This would show all scheduled items (visits, maintenance, key handovers) across all
  properties and agents. This is a cross-cutting feature that benefits multiple workflows.
- **Impact:** This is the root cause of proforma generation showing empty data — no property linked

### 4. No inline approval from prospect detail view when in "in_vetting" status
- The "Approve" button only appears when the workflow transitions API returns "approve" as an available action
- From the detail view in "in_vetting" status, only "Reject", "View Vetting Status", and "Close" are shown
- The approval is only available from the prospects list view action buttons
- **Fix:** Ensure the transitions API returns "approve" for "in_vetting" status, and add the approve button to the detail view

### 5. "Retour" text should be a back chevron icon
- The "Retour" / "Back" text at the top of the detail view should be replaced with a `<` chevron icon (consistent with other detail views like Configuration)
- **Fix:** Replace text with `ChevronLeftIcon` from Heroicons

### 6. Too many action buttons in the prospect list view
- The actions column shows 4-5 colored icon buttons per row, breaking the layout
- Some actions bypass the expected workflow (e.g., direct approval from list without going through vetting)
- **Proposed:** Follow the lease list view pattern — show a kebab menu (three dots) with contextual actions based on the prospect's current status

### 7. Approval modal is a standalone action without follow-up steps
- When approving from the list view, the modal just confirms "Are you sure?" with no context
- After approval, the user is back on the list with no indication of what to do next
- No generated document preview, no link to create a lease, no follow-up guidance
- **Proposed:** After approval, show a success state with:
  - Generated proforma (if document output is enabled)
  - "Create Lease" action button (next workflow step)
  - Link to prospect detail for more actions

### 8. Hardcoded English in UI
- Status history reasons ("prospect created", "application submitted") are raw English strings from the backend
- Action button labels for config-driven transitions show raw i18n keys
- **Fix:** Add i18n translations for all status transition reasons and action labels

## Priority

Items 3 (property selection) and 4 (inline approval) are the most impactful for the proforma generation feature. Without a property linked to the prospect, the proforma assembler has no rent data to populate the invoice.

## Relationship to Template-Workflow Integration

The proforma auto-generation pipeline is technically working (event published → handler processes → RLS context set up → document generation attempted) but produces empty/incomplete documents because:
1. No `InterestedProperties` on the prospect → assembler has no property data
2. The approval flow doesn't surface the generated document to the user
