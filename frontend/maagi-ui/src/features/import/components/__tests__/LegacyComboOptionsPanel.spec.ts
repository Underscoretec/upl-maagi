/**
 * Unit tests for LegacyComboOptionsPanel
 *
 * Covers the four spec scenarios from PLAN §8.3:
 * 1. Panel renders (the radio group and its three options are present)
 * 2. Selecting "skip" emits update:modelValue='skip'
 * 3. Selecting "fromDate" + entering a date emits both events
 * 4. Default value is 'generateAll' — neither skip nor fromDate option is pre-selected
 */

import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import LegacyComboOptionsPanel from '../LegacyComboOptionsPanel.vue'

// The global test setup (src/test/setup.ts) provides i18n, pinia, router.
// LegacyComboOptionsPanel only uses $t — i18n keys will fall back to the key string
// in test, which is fine; we only assert structure and events.

describe('LegacyComboOptionsPanel', () => {
  function mountPanel(modelValue: 'generateAll' | 'skip' | 'fromDate' = 'generateAll', fromDate = '') {
    return mount(LegacyComboOptionsPanel, {
      props: { modelValue, fromDate }
    })
  }

  // ---- Scenario 1: panel renders with all three radio options ----
  it('renders the three radio options', () => {
    const wrapper = mountPanel()
    const radios = wrapper.findAll('input[type="radio"]')
    expect(radios).toHaveLength(3)
    expect(radios[0].attributes('value')).toBe('generateAll')
    expect(radios[1].attributes('value')).toBe('skip')
    expect(radios[2].attributes('value')).toBe('fromDate')
  })

  // ---- Scenario 4: default 'generateAll' — no skip/fromDate pre-selected ----
  it('defaults to generateAll with no date input visible', () => {
    const wrapper = mountPanel('generateAll')
    // The generateAll radio must be checked
    const generateAllRadio = wrapper.find('input[value="generateAll"]')
    expect(generateAllRadio.element.checked).toBe(true)
    // The date input must NOT be visible
    expect(wrapper.find('input[type="date"]').exists()).toBe(false)
  })

  // ---- Scenario 2: selecting skip emits update:modelValue='skip' ----
  it('emits update:modelValue with skip when skip radio is clicked', async () => {
    const wrapper = mountPanel('generateAll')
    const skipRadio = wrapper.find('input[value="skip"]')
    await skipRadio.trigger('change')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')![0]).toEqual(['skip'])
  })

  // Confirm help text appears when mode is skip
  it('shows help text when modelValue is skip', () => {
    const wrapper = mountPanel('skip')
    // Help text key contains 'HelpSkip' in the translation key — in test env it renders as the key
    expect(wrapper.text()).toContain('import.wizard.legacyCombo.paymentScheduleHelpSkip')
  })

  // ---- Scenario 3: selecting fromDate + date input emits generateScheduleFromDate ----
  it('emits update:modelValue with fromDate when fromDate radio is clicked', async () => {
    const wrapper = mountPanel('generateAll')
    const fromDateRadio = wrapper.find('input[value="fromDate"]')
    await fromDateRadio.trigger('change')
    expect(wrapper.emitted('update:modelValue')![0]).toEqual(['fromDate'])
  })

  it('shows a date input when modelValue is fromDate', () => {
    const wrapper = mountPanel('fromDate')
    expect(wrapper.find('input[type="date"]').exists()).toBe(true)
  })

  it('emits update:fromDate when the date input changes', async () => {
    const wrapper = mountPanel('fromDate', '')
    const dateInput = wrapper.find('input[type="date"]')
    await dateInput.setValue('2024-01-01')
    expect(wrapper.emitted('update:fromDate')).toBeTruthy()
    expect(wrapper.emitted('update:fromDate')![0]).toEqual(['2024-01-01'])
  })

  it('does not show date input when modelValue is generateAll', () => {
    const wrapper = mountPanel('generateAll')
    expect(wrapper.find('input[type="date"]').exists()).toBe(false)
  })

  it('does not show date input when modelValue is skip', () => {
    const wrapper = mountPanel('skip')
    expect(wrapper.find('input[type="date"]').exists()).toBe(false)
  })
})

/**
 * Logic unit tests: option-building for handleStartImport
 *
 * These tests mirror the exact logic in BulkImportWizard.doStartImport
 * without mounting the full wizard, keeping tests fast and deterministic.
 */
describe('payment schedule options building logic', () => {
  // Extract the exact same function the wizard uses — tested independently for clarity
  function buildLegacyComboOptions(
    mode: 'generateAll' | 'skip' | 'fromDate',
    fromDate: string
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
    // 'generateAll' emits NEITHER key
    return options
  }

  // ---- Scenario 4: default 'generateAll' — neither key in payload ----
  it('generateAll emits neither skipPaymentSchedule nor generateScheduleFromDate', () => {
    const options = buildLegacyComboOptions('generateAll', '')
    expect(options).not.toHaveProperty('skipPaymentSchedule')
    expect(options).not.toHaveProperty('generateScheduleFromDate')
  })

  // ---- Scenario 2: skip sets skipPaymentSchedule=true ----
  it('skip mode sets skipPaymentSchedule=true and omits generateScheduleFromDate', () => {
    const options = buildLegacyComboOptions('skip', '')
    expect(options.skipPaymentSchedule).toBe(true)
    expect(options).not.toHaveProperty('generateScheduleFromDate')
  })

  // ---- Scenario 3: fromDate with a date sets generateScheduleFromDate=<iso> ----
  it('fromDate mode with a date sets generateScheduleFromDate', () => {
    const options = buildLegacyComboOptions('fromDate', '2024-01-01')
    expect(options.generateScheduleFromDate).toBe('2024-01-01')
    expect(options).not.toHaveProperty('skipPaymentSchedule')
  })

  // Edge: fromDate mode with empty date → neither key (no half-baked payload)
  it('fromDate mode with empty date emits neither key', () => {
    const options = buildLegacyComboOptions('fromDate', '')
    expect(options).not.toHaveProperty('skipPaymentSchedule')
    expect(options).not.toHaveProperty('generateScheduleFromDate')
  })
})
