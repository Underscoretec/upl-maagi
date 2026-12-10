import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref } from 'vue'
import enFinancial from '@/locales/enhanced/en/financial.json'
import frFinancial from '@/locales/enhanced/fr/financial.json'
import enCommon from '@/locales/enhanced/en/common.json'
import enExpenses from '@/locales/enhanced/en/expenses.json'
import UnderReviewTab from '../UnderReviewTab.vue'

const api = vi.hoisted(() => ({ list: vi.fn(), hold: vi.fn(), patch: vi.fn() }))
vi.mock('@/services/reviewItemApi', async (orig) => {
  const actual = await orig<typeof import('@/services/reviewItemApi')>()
  return { ...actual, reviewItemApi: api }
})

const ownerSearch = vi.hoisted(() => ({ getOwners: vi.fn(), computeOwnerName: (o: { company_name?: string }) => o.company_name ?? '' }))
vi.mock('@/services/ownerService', () => ({ ownerService: ownerSearch }))

const canDecide = ref(true)
vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasPermission: (r: string, a: string) => (r === 'financial' && a === 'review_decide' ? canDecide.value : true),
  }),
}))

const money = (n: number) => ({ amount: n * 100, amount_major: n, currency: 'XOF' })
function item(over: Record<string, unknown> = {}) {
  return {
    id: 'r1', reason: 'no_rule', reason_detail: 'Nothing matched the label', status: 'pending',
    source_type: 'import', owner_id: 'o1', amount: money(50000), occurred_on: '2026-06-03',
    description: 'Plumber', decision: null, created_at: '2026-06-04T10:00:00Z', ...over,
  }
}

function makeI18n(locale: 'en' | 'fr' = 'en') {
  return createI18n({
    legacy: false, locale,
    messages: {
      en: { financial: enFinancial, common: enCommon, expenses: enExpenses },
      fr: { financial: frFinancial, common: enCommon, expenses: enExpenses },
    } as never,
  })
}
const stubs = { 'router-link': { template: '<a><slot /></a>' } }

async function mountView() {
  const w = mount(UnderReviewTab, { global: { plugins: [makeI18n()], stubs } })
  await flushPromises()
  return w
}

async function pickFirstOwner(w: Awaited<ReturnType<typeof mountView>>) {
  ;(w.get('[data-testid="owner-result"]').element as HTMLElement).click()
  await flushPromises()
}

function listReply(items: unknown[], summary: unknown[] = []) {
  return { items, total: items.length, summary }
}

describe('UnderReviewTab', () => {
  beforeEach(() => {
    canDecide.value = true
    Object.values(api).forEach((f) => f.mockReset())
    ownerSearch.getOwners.mockReset()
    const summary = [{ reason: 'no_rule', count: 2, total: money(80000) }, { reason: 'manual', count: 1, total: money(5000) }]
    const asked = item({ id: 'r2', status: 'asked', decision: { question: 'Whose roof?' }, occurred_on: '2026-05-01', owner_name: 'SCI Les Palmiers' })
    api.list.mockImplementation(async (p: { status?: string }) =>
      p.status === 'asked' ? listReply([asked], summary)
        : p.status === 'open' ? listReply([item(), asked], summary)
        : listReply([item()], summary))
    api.patch.mockResolvedValue({})
    api.hold.mockResolvedValue({})
  })

  it('renders open lines (one paged request), summary cards and the question', async () => {
    const w = await mountView()
    expect(api.list).toHaveBeenCalledTimes(1)
    expect(api.list).toHaveBeenCalledWith(expect.objectContaining({ status: 'open', page: 1, limit: 25 }))
    expect(w.findAll('[data-testid="review-row"]')).toHaveLength(2)
    expect(w.text()).toContain('No rule matches')
    expect(w.text()).toContain('Nothing matched the label')
    expect(w.text()).toContain('Whose roof?')
    expect(w.get('[data-testid="review-count"]').text()).toBe('3')
    expect(w.findAll('[data-testid="review-reason-card"]')).toHaveLength(2)
    expect(w.text()).toContain('Held by staff')
  })

  it("shows the owner's name, and a placeholder when the line has no owner", async () => {
    api.list.mockResolvedValue(listReply([item({ owner_name: 'SCI Les Palmiers' }), item({ id: 'r3', owner_id: null })]))
    const w = await mountView()
    const owners = w.findAll('[data-testid="review-owner"]').map((c) => c.text())
    expect(owners).toEqual(['SCI Les Palmiers', 'No owner yet'])
  })

  it('pages through the lines', async () => {
    api.list.mockResolvedValue({ items: [item()], total: 60, summary: [] })
    const w = await mountView()
    expect(w.get('[data-testid="list-pagination"]').text()).toContain('Page 1 of 3')
    api.list.mockClear()
    const two = w.findAll('[data-testid="list-pagination"] button').find((b) => b.text() === '2')!
    await two.trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenCalledWith(expect.objectContaining({ page: 2, status: 'open' }))
  })

  it('is null-safe when the API returns null lists', async () => {
    api.list.mockResolvedValue({ items: null, total: 0, summary: null })
    const w = await mountView()
    expect(w.find('[data-testid="review-empty"]').exists()).toBe(true)
    expect(w.get('[data-testid="review-count"]').text()).toBe('0')
  })

  it('shows a localized message when loading fails', async () => {
    api.list.mockRejectedValue({ response: { data: { code: 'review_item_not_found' } } })
    const w = await mountView()
    expect(w.get('[data-testid="review-load-error"]').text()).toBe('This line no longer exists.')
  })

  it('hides every write action without financial:review_decide', async () => {
    canDecide.value = false
    const w = await mountView()
    expect(w.findAll('[data-testid="review-row"]').length).toBeGreaterThan(0)
    expect(w.find('[data-testid="hold-line-button"]').exists()).toBe(false)
    expect(w.find('[data-testid="review-decide"]').exists()).toBe(false)
    expect(w.find('[data-testid="review-move"]').exists()).toBe(false)
    expect(w.find('[data-testid="review-ask"]').exists()).toBe(false)
  })

  it('filters by reason and by a single status', async () => {
    const w = await mountView()
    api.list.mockClear()
    await w.get('[data-testid="review-reason-filter"]').setValue('manual')
    expect(api.list).toHaveBeenCalledWith(expect.objectContaining({ reason: 'manual', status: 'open' }))
    api.list.mockClear()
    await w.get('[data-testid="review-status-filter"]').setValue('decided')
    await flushPromises()
    expect(api.list).toHaveBeenCalledTimes(1)
    expect(api.list).toHaveBeenCalledWith(expect.objectContaining({ status: 'decided', reason: 'manual' }))
  })

  describe('decide dialog', () => {
    async function openDecide() {
      const w = await mountView()
      await w.findAll('[data-testid="review-decide"]')[0].trigger('click')
      return w
    }

    it('agency cost needs no owner and can carry a category and note', async () => {
      const w = await openDecide()
      await w.get('[data-testid="outcome-agency_cost"]').setValue(true)
      expect(w.find('[data-testid="owner-search"]').exists()).toBe(false)
      await w.get('[data-testid="review-category"]').setValue('repairs')
      await w.get('[data-testid="review-note"]').setValue(' fixed ')
      await w.get('form').trigger('submit')
      await flushPromises()
      expect(api.patch).toHaveBeenCalledWith('r1', { action: 'decide', outcome: 'agency_cost', category: 'repairs', note: 'fixed' })
    })

    it('owner cost uses the suggested owner and sends it', async () => {
      const w = await openDecide()
      await w.get('form').trigger('submit')
      await flushPromises()
      expect(api.patch).toHaveBeenCalledWith('r1', { action: 'decide', outcome: 'owner_cost', owner_id: 'o1', note: undefined })
    })

    it('owner advance sends the owner and no category', async () => {
      const w = await openDecide()
      await w.get('[data-testid="outcome-owner_advance"]').setValue(true)
      expect(w.find('[data-testid="review-category"]').exists()).toBe(false)
      await w.get('form').trigger('submit')
      await flushPromises()
      expect(api.patch).toHaveBeenCalledWith('r1', { action: 'decide', outcome: 'owner_advance', owner_id: 'o1', note: undefined })
    })

    it.each(['owner_cost', 'owner_advance'])('requires an owner for %s', async (outcome) => {
      api.list.mockImplementation(async () => listReply([item({ owner_id: null })]))
      const w = await mountView()
      await w.findAll('[data-testid="review-decide"]')[0].trigger('click')
      await w.get(`[data-testid="outcome-${outcome}"]`).setValue(true)
      await w.get('form').trigger('submit')
      await flushPromises()
      expect(api.patch).not.toHaveBeenCalled()
      expect(w.get('[data-testid="review-error"]').text()).toBe('Choose an owner for this decision.')
    })

    it('can pick an owner by search', async () => {
      api.list.mockImplementation(async () => listReply([item({ owner_id: null })]))
      ownerSearch.getOwners.mockResolvedValue({ owners: [{ id: 'o9', company_name: 'Acme SCI' }] })
      vi.useFakeTimers()
      const w = await mountView()
      await w.findAll('[data-testid="review-decide"]')[0].trigger('click')
      await w.get('[data-testid="owner-search"]').setValue('Acme')
      await vi.advanceTimersByTimeAsync(300)
      vi.useRealTimers()
      await flushPromises()
      await pickFirstOwner(w)
      await w.get('form').trigger('submit')
      await flushPromises()
      expect(api.patch).toHaveBeenCalledWith('r1', expect.objectContaining({ outcome: 'owner_cost', owner_id: 'o9' }))
    })

    it('shows a localized message for a server error code', async () => {
      api.patch.mockRejectedValue({ response: { data: { code: 'review_item_decided' } } })
      const w = await openDecide()
      await w.get('form').trigger('submit')
      await flushPromises()
      expect(w.get('[data-testid="review-error"]').text()).toBe('This line has already been decided.')
    })
  })

  it('move sends the target owner', async () => {
    const w = await mountView()
    await w.findAll('[data-testid="review-move"]')[0].trigger('click')
    expect(w.find('[data-testid="outcome-owner_cost"]').exists()).toBe(false)
    // the suggested owner is prefilled; clear it and pick another
    await w.get('[data-testid="owner-clear"]').trigger('click')
    ownerSearch.getOwners.mockResolvedValue({ owners: [{ id: 'o2', company_name: 'Other' }] })
    vi.useFakeTimers()
    await w.get('[data-testid="owner-search"]').setValue('Oth')
    await vi.advanceTimersByTimeAsync(300)
    vi.useRealTimers()
    await flushPromises()
    await pickFirstOwner(w)
    await w.get('[data-testid="review-note"]').setValue('wrong owner')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.patch).toHaveBeenCalledWith('r1', { action: 'move', owner_id: 'o2', note: 'wrong owner' })
  })

  it('ask sends the question and requires one', async () => {
    const w = await mountView()
    await w.findAll('[data-testid="review-ask"]')[0].trigger('click')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.patch).not.toHaveBeenCalled()
    expect(w.get('[data-testid="review-error"]').text()).toBe('Write your question first.')
    await w.get('[data-testid="review-question"]').setValue(' Which unit? ')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.patch).toHaveBeenCalledWith('r1', { action: 'ask', question: 'Which unit?' })
  })

  it('holds a line by hand', async () => {
    const w = await mountView()
    await w.get('[data-testid="hold-line-button"]').trigger('click')
    await w.get('[data-testid="hold-amount"]').setValue(12000)
    await w.get('[data-testid="hold-date"]').setValue('2026-06-10')
    await w.get('[data-testid="hold-description"]').setValue('Cash to a vendor')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.hold).toHaveBeenCalledWith({
      amount: { amount: 12000, currency: 'XOF' }, occurred_on: '2026-06-10', description: 'Cash to a vendor',
    })
  })

  it('rejects a hold without a valid amount or date', async () => {
    const w = await mountView()
    await w.get('[data-testid="hold-line-button"]').trigger('click')
    await w.get('form').trigger('submit')
    expect(w.get('[data-testid="hold-error"]').text()).toBe('Enter an amount greater than zero.')
    await w.get('[data-testid="hold-amount"]').setValue(10)
    await w.get('form').trigger('submit')
    expect(w.get('[data-testid="hold-error"]').text()).toBe('Choose a valid date.')
    expect(api.hold).not.toHaveBeenCalled()
  })

  it('has every error code and reason in French too', () => {
    const codes = ['review_item_not_found', 'review_item_decided', 'review_item_exists', 'review_owner_required', 'invalid_review_outcome', 'question_required', 'invalid_amount', 'invalid_occurred_on']
    const fr = frFinancial.underReview
    for (const c of codes) expect((fr.errors as Record<string, string>)[c]).toBeTruthy()
    expect(fr.reason.manual).toBe("Mis en attente par l'équipe")
    expect(fr.title).toBe('À revoir')
  })
})
