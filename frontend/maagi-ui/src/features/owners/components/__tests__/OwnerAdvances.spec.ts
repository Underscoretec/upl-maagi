import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enOwner from '@/locales/enhanced/en/owner.json'
import frOwner from '@/locales/enhanced/fr/owner.json'
import enCommon from '@/locales/enhanced/en/common.json'
import frCommon from '@/locales/enhanced/fr/common.json'
import RecordAdvanceDialog from '../RecordAdvanceDialog.vue'
import OwnerAdvancesPanel from '../OwnerAdvancesPanel.vue'

const api = vi.hoisted(() => ({
  listForOwner: vi.fn(),
  listAll: vi.fn(),
  fundsCheck: vi.fn(),
  create: vi.fn(),
  approve: vi.fn(),
  reject: vi.fn(),
}))

vi.mock('@/services/ownerAdvanceApi', async (orig) => {
  const actual = await orig<typeof import('@/services/ownerAdvanceApi')>()
  return { ...actual, ownerAdvanceApi: api }
})

function makeI18n(locale: 'en' | 'fr' = 'en') {
  return createI18n({
    legacy: false,
    locale,
    messages: { en: { owner: enOwner, common: enCommon }, fr: { owner: frOwner, common: frCommon } } as never,
  })
}

const money = (n: number) => ({ amount: n, amount_major: n, currency: 'XOF' })
const stubs = { 'router-link': { template: '<a><slot /></a>' } }

function advance(over: Record<string, unknown> = {}) {
  return {
    id: 'a1', owner_id: 'o1', principal_amount: money(500000), outstanding_amount: money(300000),
    currency: 'XOF', status: 'requested', requested_at: '2026-07-01T10:00:00Z',
    recoupment_mode: 'full', reason: 'Roof repair on the family house', funding_source: 'agency_funds',
    recovery_start: '2026-07', ...over,
  }
}

describe('RecordAdvanceDialog', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.values(api).forEach((f) => f.mockReset())
    api.fundsCheck.mockResolvedValue({
      requested: money(500000), reserve: money(200000), from_reserve: money(200000), to_advance: money(300000),
    })
  })
  afterEach(() => vi.useRealTimers())

  async function mountDialog() {
    const w = mount(RecordAdvanceDialog, {
      props: { ownerId: 'o1', currency: 'XOF', debounceMs: 300 },
      global: { plugins: [makeI18n()] },
    })
    return w
  }

  async function enterAmount(w: Awaited<ReturnType<typeof mountDialog>>, value: number) {
    await w.get('[data-testid="advance-requested-amount"]').setValue(value)
    await vi.advanceTimersByTimeAsync(350)
    await flushPromises()
  }

  it('splits the request and fills the advance amount with the shortfall', async () => {
    const w = await mountDialog()
    await enterAmount(w, 500000)
    expect(api.fundsCheck).toHaveBeenCalledTimes(1)
    expect(api.fundsCheck).toHaveBeenCalledWith('o1', 500000, 'XOF')
    expect(w.get('[data-testid="check-reserve"]').text()).toContain('200')
    expect(w.get('[data-testid="check-from-reserve"]').text()).toContain('200')
    expect(w.get('[data-testid="check-to-advance"]').text()).toContain('300')
    expect((w.get('[data-testid="advance-amount"]').element as HTMLInputElement).value).toBe('300000')
  })

  it('debounces: rapid typing triggers one check', async () => {
    const w = await mountDialog()
    await w.get('[data-testid="advance-requested-amount"]').setValue(1)
    await w.get('[data-testid="advance-requested-amount"]').setValue(12)
    await vi.advanceTimersByTimeAsync(100)
    await w.get('[data-testid="advance-requested-amount"]').setValue(123)
    await vi.advanceTimersByTimeAsync(350)
    await flushPromises()
    expect(api.fundsCheck).toHaveBeenCalledTimes(1)
    expect(api.fundsCheck).toHaveBeenCalledWith('o1', 123, 'XOF')
  })

  it('explains when the reserve covers everything and blocks submit', async () => {
    api.fundsCheck.mockResolvedValue({
      requested: money(100000), reserve: money(900000), from_reserve: money(100000), to_advance: money(0),
    })
    const w = await mountDialog()
    await enterAmount(w, 100000)
    expect(w.find('[data-testid="no-advance-needed"]').exists()).toBe(true)
    expect(w.find('[data-testid="advance-amount"]').exists()).toBe(false)
    expect(w.get('[data-testid="advance-submit"]').attributes('disabled')).toBeDefined()
  })

  it('submits the new fields with recovery_start as YYYY-MM and the adjusted amount', async () => {
    api.create.mockResolvedValue(advance())
    const w = await mountDialog()
    await enterAmount(w, 500000)
    await w.get('[data-testid="advance-amount"]').setValue(250000)
    await w.get('[data-testid="advance-reason"]').setValue('Roof repair on the family house')
    await w.get('[data-testid="advance-funding"]').setValue('trust')
    await w.get('[data-testid="recovery-month-choice"]').setValue(true)
    await w.get('[data-testid="recovery-month"]').setValue('2026-07')
    await w.get('[data-testid="advance-agreement"]').setValue('Agreed by phone')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.create).toHaveBeenCalledWith('o1', {
      principal_amount: { amount: 250000, currency: 'XOF' },
      recoupment_mode: 'full',
      reason: 'Roof repair on the family house',
      funding_source: 'trust',
      recovery_start: '2026-07',
      agreement_note: 'Agreed by phone',
    })
    expect(w.emitted('created')).toBeTruthy()
  })

  it('defaults to agency funds, next settlement (empty recovery_start) and full recovery', async () => {
    api.create.mockResolvedValue(advance())
    const w = await mountDialog()
    await enterAmount(w, 500000)
    await w.get('[data-testid="advance-reason"]').setValue('Roof repair on the family house')
    await w.get('form').trigger('submit')
    await flushPromises()
    const payload = api.create.mock.calls[0][1]
    expect(payload.funding_source).toBe('agency_funds')
    expect(payload.recovery_start).toBe('')
    expect(payload.recoupment_mode).toBe('full')
    expect(payload.recoupment_rate).toBeUndefined()
  })

  it('sends the rate for percentage recovery', async () => {
    api.create.mockResolvedValue(advance())
    const w = await mountDialog()
    await enterAmount(w, 500000)
    await w.get('[data-testid="advance-reason"]').setValue('Roof repair on the family house')
    await w.get('[data-testid="advance-mode"]').setValue('percentage')
    await w.get('[data-testid="advance-rate"]').setValue(40)
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.create.mock.calls[0][1]).toMatchObject({ recoupment_mode: 'percentage', recoupment_rate: 40 })
  })

  it('shows a localized message for a refused trust source', async () => {
    api.create.mockRejectedValue({ code: 'trust_funding_not_allowed' })
    const w = await mountDialog()
    await enterAmount(w, 500000)
    await w.get('[data-testid="advance-reason"]').setValue('Roof repair on the family house')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(w.get('[data-testid="advance-form-error"]').text()).toBe(enOwner.advances.errors.trust_funding_not_allowed)
  })
})

describe('OwnerAdvancesPanel', () => {
  beforeEach(() => {
    Object.values(api).forEach((f) => f.mockReset())
  })

  it('lists the owner advances with funding source and recovery start', async () => {
    api.listForOwner.mockResolvedValue({
      items: [advance(), advance({ id: 'a2', status: 'disbursed', funding_source: 'trust', recovery_start: undefined })],
      total: 2,
    })
    const w = mount(OwnerAdvancesPanel, { props: { ownerId: 'o1' }, global: { plugins: [makeI18n()], stubs } })
    await flushPromises()
    const rows = w.findAll('[data-testid="advance-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('Agency funds')
    expect(rows[0].text()).toContain('July 2026')
    expect(rows[1].text()).toContain('Trust funds')
    expect(rows[1].text()).toContain('Next settlement')
    // approve/reject only on requested advances
    expect(rows[0].find('[data-testid="approve-advance"]').exists()).toBe(true)
    expect(rows[1].find('[data-testid="approve-advance"]').exists()).toBe(false)
  })

  it('is null-safe when the API returns null items', async () => {
    api.listForOwner.mockResolvedValue({ items: null, total: 0 })
    const w = mount(OwnerAdvancesPanel, { props: { ownerId: 'o1' }, global: { plugins: [makeI18n()], stubs } })
    await flushPromises()
    expect(w.find('[data-testid="advances-empty"]').exists()).toBe(true)
  })

  it('shows the approval-required message in French and English on 403', async () => {
    api.listForOwner.mockResolvedValue({ items: [advance()], total: 1 })
    api.approve.mockRejectedValue({ code: 'advance_approval_required', response: { status: 403 } })
    for (const loc of ['en', 'fr'] as const) {
      const w = mount(OwnerAdvancesPanel, { props: { ownerId: 'o1' }, global: { plugins: [makeI18n(loc)], stubs } })
      await flushPromises()
      await w.get('[data-testid="approve-advance"]').trigger('click')
      await flushPromises()
      const expected = (loc === 'en' ? enOwner : frOwner).advances.errors.advance_approval_required
      expect(w.get('[data-testid="advance-action-error"]').text()).toBe(expected)
    }
    expect(api.approve).toHaveBeenCalledWith('o1', 'a1')
  })

  it('rejects with a reason', async () => {
    api.listForOwner.mockResolvedValue({ items: [advance()], total: 1 })
    api.reject.mockResolvedValue(advance({ status: 'rejected' }))
    const w = mount(OwnerAdvancesPanel, { props: { ownerId: 'o1' }, global: { plugins: [makeI18n()], stubs } })
    await flushPromises()
    await w.get('[data-testid="reject-advance"]').trigger('click')
    await w.get('[data-testid="confirm-reject"]').trigger('click')
    expect(api.reject).not.toHaveBeenCalled()
    await w.get('[data-testid="reject-reason"]').setValue('Owner withdrew the request')
    await w.get('[data-testid="confirm-reject"]').trigger('click')
    await flushPromises()
    expect(api.reject).toHaveBeenCalledWith('o1', 'a1', 'Owner withdrew the request')
  })
})
