import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

// Mock vue-i18n: t() returns the key (assertions target structure, not copy).
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))

// Mock the config API.
vi.mock('@/services/configApi', () => ({
  configApi: { previewCountryFirstInvoice: vi.fn() },
}))

import CountryFirstInvoiceSimulator from '../CountryFirstInvoiceSimulator.vue'
import { configApi } from '@/services/configApi'

const preview = configApi.previewCountryFirstInvoice as unknown as ReturnType<typeof vi.fn>

function rulesOnlyResult() {
  return {
    billingRole: 'first', scope: 'country', leaseType: 'residential', rulesOnly: true,
    monthlyRentMinor: 0, currency: 'XOF', depositMonths: 2, prepaidMonths: 0,
    profileRules: [{ name: 'due_day', value: 5, level: 'country' }],
    feeRules: [{ code: 'agency_fee', kind: 'fixed', amount: '50000', level: 'country', inFeeCodes: true, applied: false }],
    lines: [], totalMinor: 0,
  }
}

function computedResult() {
  return {
    ...rulesOnlyResult(),
    rulesOnly: false,
    feeRules: [{ code: 'agency_fee', kind: 'fixed', amount: '50000', level: 'country', inFeeCodes: true, applied: true, computedMinor: 50000 }],
    lines: [{ code: 'deposit', description: 'Deposit', kind: 'deposit', quantity: 2, unitPriceMinor: 150000, totalMinor: 300000 }],
    totalMinor: 350000,
  }
}

describe('CountryFirstInvoiceSimulator', () => {
  beforeEach(() => vi.clearAllMocks())

  it('auto-runs a rules-only simulation for the country on mount', async () => {
    preview.mockResolvedValue(rulesOnlyResult())
    const w = mount(CountryFirstInvoiceSimulator, { props: { code: 'CI', currency: 'XOF' } })
    await flushPromises()

    expect(preview).toHaveBeenCalledWith('CI', expect.objectContaining({ rent: undefined }))
    expect(w.find('[data-testid="sim-result"]').exists()).toBe(true)
    expect(w.text()).toContain('due_day')
    expect(w.text()).toContain('agency_fee')
  })

  it('runs a computed simulation with the entered rent and renders the total', async () => {
    preview.mockResolvedValueOnce(rulesOnlyResult()) // mount auto-run
    const w = mount(CountryFirstInvoiceSimulator, { props: { code: 'CI', currency: 'XOF' } })
    await flushPromises()

    preview.mockResolvedValueOnce(computedResult())
    await w.find('[data-testid="sim-rent"]').setValue('150000')
    await w.find('[data-testid="sim-run"]').trigger('click')
    await flushPromises()

    const [, opts] = preview.mock.calls[preview.mock.calls.length - 1]
    expect(opts).toMatchObject({ rent: 150000 })
    expect(w.find('[data-testid="sim-total"]').exists()).toBe(true)
  })

  it('surfaces an error without rendering a result', async () => {
    preview.mockRejectedValue(new Error('boom'))
    const w = mount(CountryFirstInvoiceSimulator, { props: { code: 'CI' } })
    await flushPromises()
    expect(w.find('[data-testid="sim-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="sim-result"]').exists()).toBe(false)
  })
})
