/**
 * LeaseActivationPanel — activation flow Phase 2.
 * The active step + CTA are derived from the lease sub_status.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enLeases from '@/locales/enhanced/en/leases.json'
import LeaseActivationPanel from '../LeaseActivationPanel.vue'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leases: enLeases } } })

function mountPanel(lease: any, activating = false) {
  return mount(LeaseActivationPanel, {
    props: { lease, activating },
    global: { plugins: [i18n] },
  })
}

describe('LeaseActivationPanel', () => {
  it('ready_for_signature → sign step active, Mark as Signed CTA', () => {
    const w = mountPanel({ subStatus: 'ready_for_signature', securityDeposit: 200000, rentAmount: 100000 })
    expect(w.find('[data-testid="activation-cta-sign"]').exists()).toBe(true)
    expect(w.find('[data-testid="activation-cta-activate"]').exists()).toBe(false)
    expect(w.find('[data-testid="activation-step-sign"]').attributes('data-state')).toBe('active')
  })

  it('awaiting_initial_payment → payment step active (sign done)', () => {
    const w = mountPanel({ subStatus: 'awaiting_initial_payment', securityDeposit: 200000, rentAmount: 100000 })
    expect(w.find('[data-testid="activation-cta-payment"]').exists()).toBe(true)
    expect(w.find('[data-testid="activation-step-sign"]').attributes('data-state')).toBe('done')
    expect(w.find('[data-testid="activation-step-payment"]').attributes('data-state')).toBe('active')
  })

  it('ready_to_activate → activate CTA; disabled while activating', async () => {
    const w = mountPanel({ subStatus: 'ready_to_activate', securityDeposit: 200000, rentAmount: 100000 }, true)
    const btn = w.find('[data-testid="activation-cta-activate"]')
    expect(btn.exists()).toBe(true)
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('emits the CTA event on click', async () => {
    const w = mountPanel({ subStatus: 'ready_to_activate' })
    await w.find('[data-testid="activation-cta-activate"]').trigger('click')
    expect(w.emitted('activate')).toBeTruthy()
  })

  it('shows the obligation total = deposit + rent (fallback, no resolved obligation)', () => {
    const w = mountPanel({ subStatus: 'ready_to_activate', securityDeposit: 200000, rentAmount: 100000 })
    // 300000 formatted (XOF, no decimals) — assert the panel renders the summed value
    expect(w.find('[data-testid="lease-activation-panel"]').text()).toContain('300')
  })

  it('renders the resolved obligation (deposit + prepaid + each fee + outstanding) when present', () => {
    const w = mountPanel({
      subStatus: 'awaiting_initial_payment',
      initialObligation: {
        deposit: { amount: 200000, currency: 'XOF' },
        prepaid_rent: { amount: 100000, currency: 'XOF' },
        fees: [{ code: 'agency_fee', label: 'Agency Fee', amount: { amount: 50000, currency: 'XOF' } }],
        total: { amount: 350000, currency: 'XOF' },
        paid: { amount: 0, currency: 'XOF' },
        outstanding: { amount: 350000, currency: 'XOF' },
        settled: false,
      },
    })
    const text = w.find('[data-testid="lease-activation-panel"]').text()
    expect(text).toContain('Agency Fee')
    expect(text).toContain('350')
  })
})
