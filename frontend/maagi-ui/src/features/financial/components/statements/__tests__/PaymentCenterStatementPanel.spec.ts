import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import PaymentCenterStatementPanel from '../PaymentCenterStatementPanel.vue'

const getOwners = vi.fn()
const getOwner = vi.fn()

vi.mock('@/services/ownerService', () => ({
  ownerService: {
    getOwners: (...a: unknown[]) => getOwners(...a),
    getOwner: (...a: unknown[]) => getOwner(...a),
    computeOwnerName: () => '',
  },
}))

const TabStub = {
  name: 'OwnerStatementsTab',
  props: ['ownerId', 'period'],
  template: '<div data-testid="tab-stub">{{ ownerId }}|{{ period }}</div>',
}

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })

const owner = { id: 'o-1', first_name: 'Awa', last_name: 'Kone', owner_type: 'individual', owner_code: 'P-00001', email: 'a@b.c' }

function mountPanel(props: Record<string, unknown>) {
  return mount(PaymentCenterStatementPanel, {
    props: { open: true, ...props },
    attachTo: document.body,
    global: { plugins: [i18n], stubs: { OwnerStatementsTab: TabStub, Teleport: true } },
  })
}

describe('PaymentCenterStatementPanel', () => {
  beforeEach(() => {
    vi.useRealTimers()
    getOwners.mockReset().mockResolvedValue({ owners: [owner] })
    getOwner.mockReset().mockResolvedValue(owner)
  })

  it('searches owners, picks one and shows the statements for that owner', async () => {
    const w = mountPanel({})
    expect(w.find('[data-testid="tab-stub"]').exists()).toBe(false)
    await w.find('[data-testid="statement-owner-search"]').setValue('kon')
    await new Promise((r) => setTimeout(r, 300))
    await flushPromises()
    expect(getOwners).toHaveBeenCalledWith({ search: 'kon', limit: 10 })
    const result = w.find('[data-testid="statement-owner-result"]')
    expect(result.text()).toContain('P-00001')
    await result.trigger('click')
    expect(w.find('[data-testid="tab-stub"]').text()).toContain('o-1')
    expect(w.find('[data-testid="statement-owner-search"]').exists()).toBe(false)
    await w.find('[data-testid="statement-owner-change"]').trigger('click')
    expect(w.find('[data-testid="tab-stub"]').exists()).toBe(false)
    expect(w.find('[data-testid="statement-owner-search"]').exists()).toBe(true)
    w.unmount()
  })

  it('opened with an owner skips the search and passes the period', async () => {
    const w = mountPanel({ ownerId: 'o-1', period: '2026-11' })
    await flushPromises()
    expect(w.find('[data-testid="statement-owner-search"]').exists()).toBe(false)
    expect(w.find('[data-testid="tab-stub"]').text()).toBe('o-1|2026-11')
    expect(w.find('[data-testid="statement-owner-picked"]').text()).toContain('P-00001')
    w.unmount()
  })

  it('closes on Escape', async () => {
    const w = mountPanel({ ownerId: 'o-1' })
    await flushPromises()
    await w.find('[data-testid="statement-panel"]').trigger('keydown', { key: 'Escape' })
    expect(w.emitted('close')).toBeTruthy()
    w.unmount()
  })
})
