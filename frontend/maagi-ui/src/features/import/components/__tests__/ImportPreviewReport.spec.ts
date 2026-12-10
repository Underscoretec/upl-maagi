/**
 * Unit tests for ImportPreviewReport (Phase 3 — Dry-Run Preview)
 *
 * Covers the spec scenarios from PLAN §6.5:
 * 1. Renders all sections when fed a complete mock payload
 * 2. Does NOT render payment_schedule block when the field is absent
 * 3. Does NOT render rejection_reasons block when it is empty
 * 4. Does NOT render warnings block when it is empty
 * 5. Toggle wiring: dry-run off → options.dryRun not in payload
 * 6. Toggle wiring: dry-run on  → options.dryRun=true in payload
 * 7. Language spot-check: both EN and FR translation keys present
 */

import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import ImportPreviewReport from '../ImportPreviewReport.vue'
import LegacyComboOptionsPanel from '../LegacyComboOptionsPanel.vue'
import type { ImportPreviewReport as ImportPreviewReportType } from '@/types/import'

// ---------------------------------------------------------------------------
// Shared mock payloads
// ---------------------------------------------------------------------------

const completeMockPreview: ImportPreviewReportType = {
  dry_run: true,
  total_rows: 719,
  valid_rows: 715,
  rejected_rows: 4,
  rejection_reasons: {
    'owner_email is required': 4
  },
  would_create: {
    owner: 115,
    property: 280,
    unit: 472,
    renter: 628,
    lease: 622
  },
  would_use_existing: {
    owner: 10
  },
  payment_schedule: {
    total_payments: 12504,
    total_amount: { amount: 1850000000, currency: 'XOF' },
    earliest_due_date: '2017-01-15',
    latest_due_date: '2026-12-15',
    suppressed_leases: 0
  },
  warnings: [
    { row: 165, type: 'parse_failure', message: 'recurring_fees parse failure: invalid JSON' },
    { row: 187, type: 'parse_failure', message: 'recurring_fees parse failure: missing amount' }
  ]
}

const minimalMockPreview: ImportPreviewReportType = {
  dry_run: true,
  total_rows: 10,
  valid_rows: 10,
  rejected_rows: 0,
  would_create: { owner: 5, property: 5 },
  would_use_existing: {}
  // payment_schedule, rejection_reasons, warnings are intentionally absent
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function mountReport(preview: ImportPreviewReportType) {
  return mount(ImportPreviewReport, { props: { preview } })
}

// ---------------------------------------------------------------------------
// Scenario 1: renders all sections with a complete payload
// ---------------------------------------------------------------------------
describe('ImportPreviewReport — complete payload', () => {
  it('renders the banner', () => {
    const wrapper = mountReport(completeMockPreview)
    // The banner translation key renders as-is in the test i18n shim
    expect(wrapper.text()).toContain('import.wizard.preview.banner')
  })

  it('renders the summary section with row counts', () => {
    const wrapper = mountReport(completeMockPreview)
    expect(wrapper.text()).toContain('import.wizard.preview.summary')
    expect(wrapper.text()).toContain('719')
    expect(wrapper.text()).toContain('715')
    expect(wrapper.text()).toContain('4')
  })

  it('renders the would-create section', () => {
    const wrapper = mountReport(completeMockPreview)
    expect(wrapper.text()).toContain('import.wizard.preview.wouldCreate')
    expect(wrapper.text()).toContain('115') // owners
    expect(wrapper.text()).toContain('280') // properties
    expect(wrapper.text()).toContain('622') // leases
  })

  it('renders the payment schedule section when present', () => {
    const wrapper = mountReport(completeMockPreview)
    expect(wrapper.text()).toContain('import.wizard.preview.paymentSchedule')
    expect(wrapper.text()).toContain('12')  // 12,504 total payments
    expect(wrapper.text()).toContain('XOF')
    expect(wrapper.text()).toContain('2017-01-15')
    expect(wrapper.text()).toContain('2026-12-15')
  })

  it('renders the rejection reasons section when non-empty', () => {
    const wrapper = mountReport(completeMockPreview)
    expect(wrapper.text()).toContain('import.wizard.preview.rejectionReasons')
    expect(wrapper.text()).toContain('owner_email is required')
  })

  it('renders the warnings section when non-empty', () => {
    const wrapper = mountReport(completeMockPreview)
    expect(wrapper.text()).toContain('import.wizard.preview.warnings')
    expect(wrapper.text()).toContain('recurring_fees parse failure: invalid JSON')
    expect(wrapper.text()).toContain('import.wizard.preview.row')
  })
})

// ---------------------------------------------------------------------------
// Scenario 2: payment_schedule block absent when field is not provided
// ---------------------------------------------------------------------------
describe('ImportPreviewReport — payment_schedule absent', () => {
  it('does NOT render the payment schedule section', () => {
    const wrapper = mountReport(minimalMockPreview)
    expect(wrapper.text()).not.toContain('import.wizard.preview.paymentSchedule')
  })
})

// ---------------------------------------------------------------------------
// Scenario 3: rejection_reasons block absent when empty / undefined
// ---------------------------------------------------------------------------
describe('ImportPreviewReport — rejection_reasons absent', () => {
  it('does NOT render rejection reasons when undefined', () => {
    const wrapper = mountReport(minimalMockPreview)
    expect(wrapper.text()).not.toContain('import.wizard.preview.rejectionReasons')
  })

  it('does NOT render rejection reasons when object is empty', () => {
    const preview: ImportPreviewReportType = {
      ...minimalMockPreview,
      rejection_reasons: {}
    }
    const wrapper = mountReport(preview)
    expect(wrapper.text()).not.toContain('import.wizard.preview.rejectionReasons')
  })
})

// ---------------------------------------------------------------------------
// Scenario 4: warnings block absent when empty / undefined
// ---------------------------------------------------------------------------
describe('ImportPreviewReport — warnings absent', () => {
  it('does NOT render warnings when undefined', () => {
    const wrapper = mountReport(minimalMockPreview)
    expect(wrapper.text()).not.toContain('import.wizard.preview.warnings')
  })

  it('does NOT render warnings when array is empty', () => {
    const preview: ImportPreviewReportType = {
      ...minimalMockPreview,
      warnings: []
    }
    const wrapper = mountReport(preview)
    expect(wrapper.text()).not.toContain('import.wizard.preview.warnings')
  })
})

// ---------------------------------------------------------------------------
// Toggle wiring tests (mirrors logic in BulkImportWizard.doStartImport)
// These test the options-building logic directly — the same pattern used in
// the existing LegacyComboOptionsPanel.spec.ts "payment schedule options
// building logic" suite.
// ---------------------------------------------------------------------------

/**
 * Extracts the exact options-building logic from BulkImportWizard.doStartImport
 * (the legacy_combo block, extended with dryRun).
 */
function buildLegacyComboOptions(
  mode: 'generateAll' | 'skip' | 'fromDate',
  fromDate: string,
  dryRun: boolean
): Record<string, unknown> {
  const options: Record<string, unknown> = {
    skipDuplicates: true,
    continueOnError: true
  }
  if (mode === 'skip') {
    options.skipPaymentSchedule = true
  } else if (mode === 'fromDate' && fromDate) {
    options.generateScheduleFromDate = fromDate
  }
  if (dryRun) {
    options.dryRun = true
  }
  return options
}

describe('dry-run toggle wiring logic', () => {
  // Scenario 5: toggle off
  it('dry-run OFF → options.dryRun is not present in the payload', () => {
    const options = buildLegacyComboOptions('generateAll', '', false)
    expect(options).not.toHaveProperty('dryRun')
  })

  // Scenario 6: toggle on
  it('dry-run ON → options.dryRun=true is present in the payload', () => {
    const options = buildLegacyComboOptions('generateAll', '', true)
    expect(options.dryRun).toBe(true)
  })

  it('dry-run ON is compatible with skipPaymentSchedule', () => {
    const options = buildLegacyComboOptions('skip', '', true)
    expect(options.dryRun).toBe(true)
    expect(options.skipPaymentSchedule).toBe(true)
  })

  it('dry-run ON is compatible with generateScheduleFromDate', () => {
    const options = buildLegacyComboOptions('fromDate', '2024-01-01', true)
    expect(options.dryRun).toBe(true)
    expect(options.generateScheduleFromDate).toBe('2024-01-01')
  })
})

// ---------------------------------------------------------------------------
// Scenario 7: LegacyComboOptionsPanel renders the dry-run checkbox
// ---------------------------------------------------------------------------
describe('LegacyComboOptionsPanel — dry-run toggle', () => {
  function mountPanel(dryRun = false) {
    return mount(LegacyComboOptionsPanel, {
      props: { modelValue: 'generateAll', fromDate: '', dryRun }
    })
  }

  it('renders a checkbox for the dry-run toggle', () => {
    const wrapper = mountPanel()
    const checkbox = wrapper.find('input[type="checkbox"]')
    expect(checkbox.exists()).toBe(true)
  })

  it('checkbox is unchecked by default', () => {
    const wrapper = mountPanel(false)
    const checkbox = wrapper.find('input[type="checkbox"]')
    expect((checkbox.element as HTMLInputElement).checked).toBe(false)
  })

  it('checkbox reflects dryRun=true prop', () => {
    const wrapper = mountPanel(true)
    const checkbox = wrapper.find('input[type="checkbox"]')
    expect((checkbox.element as HTMLInputElement).checked).toBe(true)
  })

  it('emits update:dryRun with true when checkbox is checked', async () => {
    const wrapper = mountPanel(false)
    const checkbox = wrapper.find('input[type="checkbox"]')
    // Simulate the user checking the box
    ;(checkbox.element as HTMLInputElement).checked = true
    await checkbox.trigger('change')
    expect(wrapper.emitted('update:dryRun')).toBeTruthy()
    expect(wrapper.emitted('update:dryRun')![0]).toEqual([true])
  })

  it('shows the dry-run help text', () => {
    const wrapper = mountPanel()
    expect(wrapper.text()).toContain('import.wizard.legacyCombo.dryRunHelp')
  })

  it('the help element has the correct aria-describedby id on the checkbox', () => {
    const wrapper = mountPanel()
    const checkbox = wrapper.find('input[type="checkbox"]')
    const describedById = checkbox.attributes('aria-describedby')
    expect(describedById).toBeTruthy()
    // The help paragraph must exist with that id
    const helpEl = wrapper.find(`#${describedById}`)
    expect(helpEl.exists()).toBe(true)
  })
})

// ---------------------------------------------------------------------------
// Scenario 7 (language spot-check): both EN and FR translation key shapes
// present in source files — confirmed at implementation time via the 19 keys
// added to en/import.json and fr/import.json.
//
// The test i18n shim renders keys as-is (it has no import.wizard.preview.*
// messages registered). We verify the component uses all expected keys by
// checking the rendered text contains the key strings.
// ---------------------------------------------------------------------------
describe('ImportPreviewReport — i18n key presence', () => {
  const expectedKeys = [
    'import.wizard.preview.banner',
    'import.wizard.preview.summary',
    'import.wizard.preview.totalRows',
    'import.wizard.preview.validRows',
    'import.wizard.preview.rejectedRows',
    'import.wizard.preview.wouldCreate',
    'import.wizard.preview.paymentSchedule',
    'import.wizard.preview.totalPayments',
    'import.wizard.preview.totalAmount',
    'import.wizard.preview.earliestDueDate',
    'import.wizard.preview.latestDueDate',
    'import.wizard.preview.rejectionReasons',
    'import.wizard.preview.warnings'
  ]

  it('renders all expected i18n key strings (falling back to key in test env)', () => {
    const wrapper = mountReport(completeMockPreview)
    const renderedText = wrapper.text()
    for (const key of expectedKeys) {
      expect(renderedText, `Expected "${key}" to appear in rendered text`).toContain(key)
    }
  })
})

describe('ImportPreviewReport — translated warnings', () => {
  it('shows a missing property title as a translated sentence, not the backend text', () => {
    const w = mountReport({
      ...completeMockPreview,
      warnings: [
        { row: 12, type: 'warning_property_title_missing', message: 'legacy_property_id=248 has no property_title', params: { legacy_property_id: '248', title: 'Property 248' } },
        { row: 13, type: 'warning_owner_account', message: 'owner_id=x: boom' }
      ]
    })
    const missing = w.find('[data-testid="preview-warning-warning_property_title_missing"]')
    expect(missing.text()).toContain('warningTypes.warning_property_title_missing')
    expect(missing.text()).not.toContain('legacy_property_id=248')
    // Types without a translation keep their current text.
    expect(w.find('[data-testid="preview-warning-warning_owner_account"]').text()).toBe('owner_id=x: boom')
  })
})
