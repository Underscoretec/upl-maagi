import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref } from 'vue'
import enOwner from '@/locales/enhanced/en/owner.json'
import frOwner from '@/locales/enhanced/fr/owner.json'
import enCommon from '@/locales/enhanced/en/common.json'
import enFinancial from '@/locales/enhanced/en/financial.json'
import AdvancesTab from '../AdvancesTab.vue'

const api = vi.hoisted(() => ({
  listAll: vi.fn(),
  statistics: vi.fn(),
  approve: vi.fn(),
  reject: vi.fn(),
  writeOff: vi.fn(),
  recoupments: vi.fn(),
}))
vi.mock('@/services/ownerAdvanceApi', async (orig) => {
  const actual = await orig<typeof import('@/services/ownerAdvanceApi')>()
  return { ...actual, ownerAdvanceApi: api }
})
vi.mock('@/services/ownerService', () => ({ ownerService: { getOwners: vi.fn(), computeOwnerName: () => '' } }))

const canUpdate = ref(true)
vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasPermission: (r: string, a: string) => (r === 'financial' && a === 'update' ? canUpdate.value : true),
  }),
}))

const money = (n: number) => ({ amount: n, amount_major: n, currency: 'XOF' })
function advance(over: Record<string, unknown> = {}) {
  return {
    id: 'a1', owner_id: 'o1', owner_name: 'SCI Les Palmiers', principal_amount: money(500000),
    outstanding_amount: money(300000), currency: 'XOF', status: 'partially_recouped',
    requested_at: '2026-07-01T10:00:00Z', recoupment_mode: 'full', reason: 'Roof repair',
    funding_source: 'agency_funds', kind: 'advance', recovery_start: '2026-07', ...over,
  }
}

function makeI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    messages: { en: { owner: enOwner, common: enCommon, financial: enFinancial } } as never,
  })
}
const stubs = { 'router-link': { template: '<a><slot /></a>' }, Teleport: true }

async function mountTab() {
  const w = mount(AdvancesTab, { global: { plugins: [makeI18n()], stubs } })
  await flushPromises()
  return w
}

describe('AdvancesTab', () => {
  beforeEach(() => {
    canUpdate.value = true
    Object.values(api).forEach((f) => f.mockReset())
    api.listAll.mockResolvedValue({ items: [advance()], total: 1 })
    api.statistics.mockResolvedValue({ total_outstanding: { amount: 300000, currency: 'XOF' } })
    api.recoupments.mockResolvedValue([
      { id: 'r1', advance_id: 'a1', payment_id: 'p1', transaction_id: 't1', amount: money(200000),
        remaining_after: money(300000), recouped_at: '2026-08-05T10:00:00Z' },
    ])
    api.writeOff.mockResolvedValue({})
    api.approve.mockResolvedValue({})
  })

  it("lists advances with the owner's name, one page at a time", async () => {
    const w = await mountTab()
    expect(api.listAll).toHaveBeenCalledWith({ status: undefined, owner_id: undefined, page: 1, limit: 25 })
    expect(w.get('[data-testid="advance-owner"]').text()).toBe('SCI Les Palmiers')
    expect(w.text()).toContain('Advance')
    expect(w.text()).toContain('Partly recovered')
  })

  it('names an owner without an account instead of showing an id', async () => {
    api.listAll.mockResolvedValue({ items: [advance({ owner_name: '' })], total: 1 })
    const w = await mountTab()
    expect(w.get('[data-testid="advance-owner"]').text()).toBe('Owner without an account')
  })

  it('pages and filters on the server', async () => {
    api.listAll.mockResolvedValue({ items: [advance()], total: 60 })
    const w = await mountTab()
    expect(w.get('[data-testid="list-pagination"]').text()).toContain('Page 1 of 3')
    api.listAll.mockClear()
    await w.findAll('[data-testid="list-pagination"] button').find((b) => b.text() === '3')!.trigger('click')
    await flushPromises()
    expect(api.listAll).toHaveBeenLastCalledWith(expect.objectContaining({ page: 3 }))

    api.listAll.mockClear()
    await w.get('[data-testid="advance-status-filter"]').setValue('requested')
    await flushPromises()
    // A new filter starts again from page 1.
    expect(api.listAll).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'requested', page: 1 }))
  })

  it('opens the advance with its recovery history', async () => {
    const w = await mountTab()
    await w.get('[data-testid="advance-row"]').trigger('click')
    await flushPromises()
    expect(api.recoupments).toHaveBeenCalledWith('o1', 'a1')
    const drawer = w.get('[data-testid="advance-detail-drawer"]')
    expect(drawer.text()).toContain('SCI Les Palmiers')
    expect(drawer.find('[data-testid="advance-recoveries"]').exists()).toBe(true)
  })

  it('writes off a recoverable advance with a reason', async () => {
    const w = await mountTab()
    await w.get('[data-testid="advance-row"]').trigger('click')
    await flushPromises()
    await w.get('[data-testid="advance-write-off"]').trigger('click')
    await w.get('[data-testid="advance-confirm-action"]').trigger('click')
    expect(api.writeOff).not.toHaveBeenCalled()
    await w.get('[data-testid="advance-action-reason"]').setValue('Owner left the agency')
    await w.get('[data-testid="advance-confirm-action"]').trigger('click')
    await flushPromises()
    expect(api.writeOff).toHaveBeenCalledWith('o1', 'a1', 'Owner left the agency')
    expect(api.listAll).toHaveBeenCalledTimes(2)
  })

  it('approves a requested advance from its details', async () => {
    api.listAll.mockResolvedValue({ items: [advance({ status: 'requested', outstanding_amount: money(0) })], total: 1 })
    const w = await mountTab()
    await w.get('[data-testid="advance-review"]').trigger('click')
    await flushPromises()
    expect(api.recoupments).not.toHaveBeenCalled()
    await w.get('[data-testid="advance-approve"]').trigger('click')
    await flushPromises()
    expect(api.approve).toHaveBeenCalledWith('o1', 'a1')
  })

  it('offers no actions without financial:update', async () => {
    canUpdate.value = false
    api.listAll.mockResolvedValue({ items: [advance({ status: 'requested' })], total: 1 })
    const w = await mountTab()
    expect(w.find('[data-testid="advance-review"]').exists()).toBe(false)
    await w.get('[data-testid="advance-row"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="advance-approve"]').exists()).toBe(false)
    expect(w.find('[data-testid="advance-open-owner"]').exists()).toBe(true)
  })

  it('has the new wording in French too', () => {
    const fr = frOwner.advances
    expect(fr.page.tabs.review).toBe('À revoir')
    expect(fr.actions.writeOff).toBeTruthy()
    expect(fr.detail.recoveries).toBeTruthy()
    expect(fr.table.unknownOwner).toBeTruthy()
  })
})
