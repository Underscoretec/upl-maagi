import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import OwnerSuccessionCard from '../OwnerSuccessionCard.vue'

const api = vi.hoisted(() => ({ get: vi.fn(), save: vi.fn(), act: vi.fn(), confirmAsSuccession: vi.fn() }))
vi.mock('@/services/ownerSuccessionApi', () => ({ ownerSuccessionApi: api }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k, te: () => true }) }))
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }))
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))
const confirm = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useConfirmDialog', () => ({ confirmDialog: confirm }))

const pending = {
  case: { id: 'c1', owner_id: 'o1', deceased_name: 'Koffi Aman', death_date: '2026-10-01', reported_on: '2026-10-05', status: 'pending', heir_count: 3 },
  payout_held: true,
  payout_hold_reason: 'succession_not_verified',
}
const none = { case: null, payout_held: false, payout_hold_reason: '' }

const mountCard = async (ownerType: string) => {
  const w = mount(OwnerSuccessionCard, {
    props: { ownerId: 'o1', ownerType, ownerName: 'Aya Kone' },
    global: { mocks: { $t: (k: string) => k }, stubs: { SalutationSelect: true } },
  })
  await flushPromises()
  return w
}

describe('OwnerSuccessionCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    sessionStorage.clear()
    confirm.mockResolvedValue(true)
  })

  it('shows a pending succession with the held warning, and verifies it after confirmation', async () => {
    api.get.mockResolvedValue(pending)
    api.act.mockResolvedValue({})
    const w = await mountCard('succession')
    expect(w.get('[data-testid="succession-status"]').text()).toBe('owner.succession.status.pending')
    expect(w.get('[data-testid="succession-deceased"]').text()).toContain('Koffi Aman')
    expect(w.get('[data-testid="succession-payout-held-reason"]').text()).toBe('owner.succession.held.succession_not_verified')
    expect(w.find('[data-testid="succession-go-representatives"]').exists()).toBe(false)
    await w.get('[data-testid="succession-verify"]').trigger('click')
    await flushPromises()
    expect(confirm).toHaveBeenCalled()
    expect(api.act).toHaveBeenCalledWith('o1', 'verify')
    expect(w.emitted('changed')).toBeTruthy()
  })

  it('points to the representatives when that is what holds the payout', async () => {
    api.get.mockResolvedValue({ ...pending, case: { ...pending.case, status: 'verified' }, payout_hold_reason: 'representative_not_verified' })
    const w = await mountCard('succession')
    expect(w.get('[data-testid="succession-payout-held-reason"]').text()).toBe('owner.succession.held.representative_not_verified')
    expect(w.find('[data-testid="succession-go-representatives"]').exists()).toBe(true)
    expect(w.find('[data-testid="succession-verify"]').exists()).toBe(false)
    expect(w.find('[data-testid="succession-reopen"]').exists()).toBe(true)
  })

  it('offers an individual without a case a discreet report-a-death action', async () => {
    api.get.mockResolvedValue(none)
    api.save.mockResolvedValue({})
    const w = await mountCard('individual')
    expect(w.find('[data-testid="succession-card"]').exists()).toBe(false)
    await w.get('[data-testid="succession-report-open"]').trigger('click')
    expect((w.get('[data-testid="succession-name"]').element as HTMLInputElement).value).toBe('Aya Kone')
    await w.get('[data-testid="succession-death-date"]').setValue('2026-11-02')
    await w.get('[data-testid="succession-report-form"]').trigger('submit')
    await flushPromises()
    expect(api.save).toHaveBeenCalledWith('o1', expect.objectContaining({ deceased_name: 'Aya Kone', death_date: '2026-11-02' }))
  })

  it('shows nothing for a company without a case', async () => {
    api.get.mockResolvedValue(none)
    const w = await mountCard('company')
    expect(w.find('[data-testid="owner-succession"]').exists()).toBe(false)
  })

  it('shows no succession prompt for joint ownership, a category of its own', async () => {
    api.get.mockResolvedValue(none)
    const w = await mountCard('joint_tenancy')
    expect(w.find('[data-testid="succession-indivision-banner"]').exists()).toBe(false)
    expect(w.find('[data-testid="owner-succession"]').exists()).toBe(false)
  })
})
