import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import type { OwnerFundsList, OwnerFundsSheet, OwnerFundsSummary } from '@/services/ownerFundsApi'

const mockList = vi.fn()
const mockSheet = vi.fn()
vi.mock('@/services/ownerFundsApi', () => ({
  ownerFundsApi: {
    list: (...args: unknown[]) => mockList(...args),
    sheet: (...args: unknown[]) => mockSheet(...args),
  },
}))

function owner(overrides: Partial<OwnerFundsSummary>): OwnerFundsSummary {
  return {
    ownerId: 'o', accountId: 'a', ownerName: 'Owner', ownerCode: '', currency: 'XOF', hasPrimaryBank: true,
    periodStart: '2026-12-01T00:00:00Z', broughtForward: 0, collected: 0, commission: 0,
    deductions: 0, adjustments: 0, propertyCount: 0, balance: 0, inProgress: 0, notCleared: 0, deferred: 0, available: 0,
    status: 'nothing_to_pay', ...overrides,
  }
}

const kone = owner({
  ownerId: 'kone', ownerName: 'Aya Koné', ownerCode: 'P-3Q6GX', propertyCount: 3, broughtForward: 225000, collected: 880000, commission: 88000,
  deductions: 273000, balance: 832000, inProgress: 150000, notCleared: 162000, available: 682000, status: 'ready',
})
const sangare = owner({ ownerId: 'sangare', ownerName: 'Mariam Sangaré', balance: -40000, available: -40000, status: 'owes_agency' })
const kncig = owner({ ownerId: 'kncig', ownerName: 'SCI Kncig', collected: 1200000, deductions: 120000, balance: 1080000, available: 1080000, status: 'ready' })

const list: OwnerFundsList = {
  asOf: '2026-12-07T12:00:00Z',
  totals: { currency: 'XOF', available: 1762000, ownersReady: 2, inProgress: 150000, ownersInFlight: 1, notCleared: 162000, owedByOwners: 40000, ownersOwing: 1 },
  owners: [kone, sangare, kncig],
}

const sheet: OwnerFundsSheet = {
  asOf: '2026-12-07T12:00:00Z',
  summary: kone,
  lines: [
    { id: 'l1', kind: 'collection', occurredAt: '2026-12-02T00:00:00Z', category: 'rent_income', description: '', amount: 405000, gross: 450000, commission: 45000, rentPeriodStart: '2026-12-01T00:00:00Z', renterName: 'Awa Diallo', propertyTitle: 'Villa Riviera 3', unitNumber: '', method: 'bank_transfer', receivedOn: '2026-12-02T00:00:00Z' },
    { id: 'l2', kind: 'expense', occurredAt: '2026-12-04T00:00:00Z', category: 'vendor_payment', description: 'Plumbing repair', amount: -35000, gross: 0, commission: 0, rentPeriodStart: null, renterName: '', propertyTitle: '', unitNumber: '', method: '', receivedOn: null },
  ],
  openDisbursements: [{ id: 'd1', createdAt: '2026-12-06T00:00:00Z', status: 'pending_signature', method: 'bank_transfer', remaining: 150000 }],
  unclearedPayments: [{ id: 'p1', paymentDate: '2026-12-05', method: 'check', amount: 162000, renterName: 'Fatou Bamba', propertyTitle: 'Cocody B12', unitNumber: '', rentPeriodStart: '2026-12-01' }],
  unexplained: 0,
}

async function mountTab(props: { search?: string; asOf?: string } = {}) {
  const { default: PaymentCenterFundsTab } = await import('../PaymentCenterFundsTab.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter, salutation: enSalutation } } })
  const wrapper = mount(PaymentCenterFundsTab, {
    props,
    global: { plugins: [i18n], stubs: { Teleport: true, Transition: { template: '<div><slot /></div>' } } },
  })
  await flushPromises()
  return wrapper
}

describe('PaymentCenterFundsTab', () => {
  beforeEach(() => {
    mockList.mockReset().mockResolvedValue(list)
    mockSheet.mockReset().mockResolvedValue(sheet)
  })

  it('shows one row of four figures with the totals', async () => {
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="funds-kpis"]').findAll('button')).toHaveLength(4)
    expect(wrapper.find('[data-testid="funds-kpi-with_funds"]').text()).toContain('Available to disburse')
    expect(wrapper.find('[data-testid="funds-kpi-debit"]').text()).toContain('1 owner(s)')
  })

  it('filters the table from a figure, and clears it on a second click', async () => {
    const wrapper = await mountTab()
    const card = wrapper.find('[data-testid="funds-kpi-debit"]')
    await card.trigger('click')
    expect(card.attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-testid^="funds-row-"]').map(r => r.attributes('data-testid'))).toEqual(['funds-row-sangare'])
    expect(wrapper.find('[data-testid="funds-chip-debit"]').attributes('aria-pressed')).toBe('true')

    await card.trigger('click')
    expect(wrapper.findAll('[data-testid^="funds-row-"]')).toHaveLength(3)
  })

  it('names a person owner with their title and a company by its name alone', async () => {
    mockList.mockResolvedValue({ ...list, owners: [{ ...kone, ownerSalutation: 'mrs' }, kncig] })
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="funds-row-kone"]').text()).toContain('Mrs Aya Koné')
    const company = wrapper.find('[data-testid="funds-row-kncig"]').text()
    expect(company).toContain('SCI Kncig')
    expect(company).not.toMatch(/(Mr|Mrs) SCI Kncig/)
  })

  it('shows the owner code and properties under the name', async () => {
    const wrapper = await mountTab()
    const owner = wrapper.findAll('[data-testid="funds-row-kone"] td')[1]
    expect(owner.text()).toContain('P-3Q6GX')
    expect(owner.text()).toContain('3 properties')
    expect(wrapper.find('[data-testid="funds-code-sangare"]').exists()).toBe(false)
  })

  it('keeps money to disburse and money owed in separate columns', async () => {
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="funds-available-kone"]').text()).toContain('+')
    expect(wrapper.find('[data-testid="funds-debit-kone"]').text()).toBe('—')
    expect(wrapper.find('[data-testid="funds-available-sangare"]').text()).toBe('—')
    expect(wrapper.find('[data-testid="funds-debit-sangare"]').text()).not.toBe('—')
  })

  it('groups owners in chips with counts', async () => {
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="funds-chip-all"]').text()).toContain('3')
    expect(wrapper.find('[data-testid="funds-chip-with_funds"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="funds-chip-debit"]').text()).toContain('1')
    await wrapper.find('[data-testid="funds-chip-with_funds"]').trigger('click')
    expect(wrapper.findAll('[data-testid^="funds-row-"]')).toHaveLength(2)
  })

  it('shows every column of the sum when the breakdown is on', async () => {
    const wrapper = await mountTab()
    const headers = () => wrapper.findAll('[data-testid="funds-table"] th').map(h => h.text())
    expect(headers()).not.toContain('Brought forward')

    await wrapper.find('[data-testid="funds-breakdown-toggle"]').trigger('click')
    expect(headers()).toEqual(expect.arrayContaining(['Brought forward', 'Collected', 'Deductions', 'Balance', 'In progress']))
    // No owner has an adjustment, so the column stays out.
    expect(headers()).not.toContain('Adjustments')
  })

  it('keeps the breakdown tight: one signed balance, the currency stated once, short statuses', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="funds-breakdown-toggle"]').trigger('click')
    const headers = wrapper.findAll('[data-testid="funds-table"] th').map(h => h.text())

    expect(headers).not.toContain('Available')
    expect(headers).not.toContain('Debit balance')
    expect(wrapper.find('[data-testid="funds-amounts-in"]').exists()).toBe(true)
    const balance = wrapper.find('[data-testid="funds-balance-sangare"]')
    expect(balance.text()).toMatch(/^-\s?40/)
    expect(balance.text()).not.toMatch(/F|CFA|XOF/)
    expect(wrapper.find('[data-testid="funds-status-sangare"]').text()).toBe('Owes')
  })

  it('lists owners with the most to disburse first and explains each status', async () => {
    const wrapper = await mountTab()
    const rows = wrapper.findAll('[data-testid^="funds-row-"]')
    expect(rows.map(r => r.attributes('data-testid'))).toEqual(['funds-row-kncig', 'funds-row-kone', 'funds-row-sangare'])
    expect(wrapper.find('[data-testid="funds-status-sangare"]').text()).toBe('Owes the agency')
    expect(wrapper.find('[data-testid="funds-disburse-sangare"]').exists()).toBe(false)
  })

  it('searches owners by name or code, ignoring accents', async () => {
    const byName = await mountTab({ search: 'kone' })
    expect(byName.findAll('[data-testid^="funds-row-"]').map(r => r.attributes('data-testid'))).toEqual(['funds-row-kone'])
    const byCode = await mountTab({ search: 'p-3q6' })
    expect(byCode.findAll('[data-testid^="funds-row-"]').map(r => r.attributes('data-testid'))).toEqual(['funds-row-kone'])
  })

  it('explains an empty search', async () => {
    const wrapper = await mountTab({ search: 'nobody' })
    expect(wrapper.find('[data-testid="funds-empty"]').text()).toContain('No owner matches')
  })

  it('asks the parent to disburse an owner', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="funds-disburse-kone"]').trigger('click')
    expect(wrapper.emitted('disburse')?.[0]?.[0]).toMatchObject({ ownerId: 'kone' })
    expect(mockSheet).not.toHaveBeenCalled()
  })

  it('opens the owner funds sheet from a row', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="funds-row-kone"]').trigger('click')
    await flushPromises()

    expect(mockSheet).toHaveBeenCalledWith('kone')
    const drawer = wrapper.find('[data-testid="owner-funds-drawer"]')
    expect(drawer.exists()).toBe(true)
    expect(drawer.find('[data-testid="owner-funds-name"]').text()).toBe('Aya Koné')
    expect(drawer.find('[data-testid="owner-funds-line-l1"]').text()).toContain('Awa Diallo')
    expect(drawer.find('[data-testid="owner-funds-not-cleared"]').exists()).toBe(true)
    expect(drawer.find('[data-testid="owner-funds-unexplained"]').exists()).toBe(false)

    await drawer.find('[data-testid="owner-funds-disburse"]').trigger('click')
    expect(wrapper.emitted('disburse')?.[0]?.[0]).toMatchObject({ ownerId: 'kone' })
  })

  it('loads a past day read-only, with a way back to today', async () => {
    const wrapper = await mountTab({ asOf: '2026-09-30' })

    expect(mockList).toHaveBeenCalledWith('2026-09-30')
    expect(wrapper.find('[data-testid="funds-past-banner"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="funds-as-of"]').element).toHaveProperty('value', '2026-09-30')
    expect(wrapper.find('[data-testid="funds-disburse-kone"]').exists()).toBe(false)

    await wrapper.find('[data-testid="funds-back-to-today"]').trigger('click')
    expect(wrapper.emitted('update:asOf')?.[0]).toEqual([''])
  })

  it('opens the sheet for the same past day, without Disburse', async () => {
    const wrapper = await mountTab({ asOf: '2026-09-30' })
    await wrapper.find('[data-testid="funds-row-kone"]').trigger('click')
    await flushPromises()

    expect(mockSheet).toHaveBeenCalledWith('kone', '2026-09-30')
    expect(wrapper.find('[data-testid="owner-funds-disburse"]').exists()).toBe(false)
  })

  it('reloads when the day changes, and treats today as live', async () => {
    const wrapper = await mountTab()
    expect(mockList).toHaveBeenLastCalledWith()
    expect(wrapper.find('[data-testid="funds-past-banner"]').exists()).toBe(false)

    const input = wrapper.find('[data-testid="funds-as-of"]')
    await input.setValue('2026-09-30')
    expect(wrapper.emitted('update:asOf')?.at(-1)).toEqual(['2026-09-30'])

    await wrapper.setProps({ asOf: '2026-09-30' })
    await flushPromises()
    expect(mockList).toHaveBeenLastCalledWith('2026-09-30')

    await input.setValue((input.element as HTMLInputElement).max)
    expect(wrapper.emitted('update:asOf')?.at(-1)).toEqual([''])
  })

  it('selects owners with funds and prepares a batch with their total', async () => {
    const wrapper = await mountTab()
    // Every owner has a box; one who owes the agency cannot be picked.
    const owing = wrapper.find('[data-testid="funds-select-sangare"]')
    expect(owing.attributes('disabled')).toBeDefined()
    expect(owing.attributes('title')).toBe('This owner owes the agency and cannot be paid.')
    expect(wrapper.find('[data-testid="funds-selection-bar"]').exists()).toBe(false)

    await wrapper.find('[data-testid="funds-select-kone"]').setValue(true)
    const bar = wrapper.find('[data-testid="funds-selection-bar"]')
    expect(bar.text()).toContain('1 owner selected')
    expect(wrapper.find('[data-testid="funds-selection-total"]').text()).toMatch(/682/)

    await wrapper.find('[data-testid="funds-select-all"]').setValue(true)
    expect(wrapper.find('[data-testid="funds-selection-bar"]').text()).toContain('2 owners selected')

    await wrapper.find('[data-testid="funds-prepare-batch"]').trigger('click')
    const owners = wrapper.emitted('prepareBatch')?.[0]?.[0] as OwnerFundsSummary[]
    expect(owners.map(o => o.ownerId).sort()).toEqual(['kncig', 'kone'])

    await wrapper.find('[data-testid="funds-clear-selection"]').trigger('click')
    expect(wrapper.find('[data-testid="funds-selection-bar"]').exists()).toBe(false)
  })

  it('lets an owner whose debt is on a recovery plan be paid', async () => {
    // Owes 40 000 in all, 50 000 of it in instalments not yet due: 10 000 available.
    const onPlan = owner({ ownerId: 'plan', ownerName: 'Plan Owner', balance: -40000, deferred: 50000, available: 10000, status: 'ready' })
    mockList.mockResolvedValue({ ...list, owners: [...list.owners, onPlan] })
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="funds-select-plan"]').attributes('disabled')).toBeUndefined()
    expect(wrapper.find('[data-testid="funds-plan-plan"]').text()).toBe('On a recovery plan')
    expect(wrapper.find('[data-testid="funds-debit-plan"]').text()).toMatch(/40.000/)
    expect(wrapper.find('[data-testid="funds-plan-sangare"]').exists()).toBe(false)
  })

  it('cannot select on a past day', async () => {
    const wrapper = await mountTab({ asOf: '2026-09-30' })
    expect(wrapper.find('[data-testid="funds-select-all"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="funds-select-kone"]').exists()).toBe(false)
  })

  it('says so when the funds cannot be loaded', async () => {
    mockList.mockRejectedValueOnce(new Error('boom'))
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="funds-error"]').text()).toBe('Owner funds could not be loaded. Please try again.')
  })
})
