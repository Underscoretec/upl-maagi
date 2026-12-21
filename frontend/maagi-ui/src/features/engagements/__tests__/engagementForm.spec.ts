import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/engagements.json'
import { todayInputValue } from '@/features/commissions/commissionDisplay'

const m = vi.hoisted(() => ({
  getProps: vi.fn(),
  getEngs: vi.fn(),
  create: vi.fn(),
  activate: vi.fn(),
  getOne: vi.fn(),
  update: vi.fn(),
  getUnits: vi.fn(),
  updateUnit: vi.fn(),
  push: vi.fn(),
  replace: vi.fn(),
  query: {} as Record<string, string>
}))

vi.mock('@/services/engagementApi', () => ({
  engagementApi: {
    getPropertiesWithEngagements: m.getProps,
    getEngagements: m.getEngs,
    createEngagement: m.create,
    activateEngagement: m.activate,
    getEngagement: m.getOne,
    updateEngagement: m.update
  }
}))
vi.mock('@/services/propertyApi', () => ({
  propertyApi: {
    getProperties: vi.fn().mockResolvedValue({
      properties: [{ id: 'p1', title: 'Villa Basse', neighborhood: 'Modeste', district: 'Grand-Bassam', status: 'active', ownerId: 'o1' }]
    })
  }
}))
vi.mock('@/services/ownerService', () => ({
  ownerService: { getOwners: vi.fn().mockResolvedValue({ owners: [{ id: 'o1', company_name: 'Digital Connect Africa' }] }) }
}))
vi.mock('@/services/unitApi', () => ({ unitApi: { getUnits: m.getUnits, updateUnit: m.updateUnit } }))
vi.mock('@/services/leaseApi', () => ({
  leaseApi: { getLeases: vi.fn().mockResolvedValue({ leases: [{ id: 'l1', unitNumber: 'A1', renterName: 'Awa', rentAmount: 300000 }] }) }
}))
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: m.push, replace: m.replace, back: vi.fn() }),
  useRoute: () => ({ query: m.query, params: {} })
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))

import EngagementForm from '../components/EngagementForm.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  missingWarn: false,
  messages: { en: { engagements: en, common: { loading: 'Loading', back: 'Back' } } }
})
const stubs = { 'router-link': { template: '<a><slot /></a>' } }

function day(offset: number): string {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  return todayInputValue(d)
}

const activeRental = {
  id: 'a1',
  reference: 'ENG-0248',
  engagement_type: 'rental',
  status: 'active',
  start_date: '2026-01-01T00:00:00Z',
  commission_type: 'percent',
  commission_rate: 8
}

async function mountForm(props: Record<string, unknown> = {}) {
  const w = mount(EngagementForm, { props, global: { plugins: [i18n], stubs } })
  await flushPromises()
  return w
}

describe('EngagementForm (create)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    Object.values(m).forEach(v => typeof v === 'function' && 'mockReset' in v && (v as ReturnType<typeof vi.fn>).mockReset())
    m.query = { property_id: 'p1' }
    m.getProps.mockResolvedValue({
      items: [{ property_id: 'p1', lease_overrides: 2, engagements: [activeRental] }],
      total: 1, page: 1, page_size: 100
    })
    m.create.mockResolvedValue({ id: 'new1', status: 'draft' })
    m.activate.mockResolvedValue({ id: 'new1', status: 'active' })
    m.getUnits.mockResolvedValue({ units: [] })
    m.updateUnit.mockResolvedValue({})
  })

  it('preselects the property, shows the owner, existing engagements and the leases notice', async () => {
    const w = await mountForm()
    expect((w.get('input[role="combobox"]').element as HTMLInputElement).value).toBe('Villa Basse')
    expect(w.text()).toContain('Digital Connect Africa')
    expect(w.text()).toContain('ENG-0248')
    expect(w.text()).toContain('2 of this property')
  })

  it('shows a scheduled handover for a future start date', async () => {
    const w = await mountForm()
    await w.get('#eng-start-date').setValue(day(10))
    expect(w.get('[data-testid="activation-notice"]').text()).toContain('ENG-0248 will end on')
    expect(w.get('[data-testid="activate"]').text()).toBe('Schedule')
  })

  it('asks for confirmation before replacing now, then activates with replace', async () => {
    const w = await mountForm()
    await w.get('#commission-rate').setValue('8')
    await w.get('[data-testid="activate"]').trigger('click')
    await flushPromises()
    expect(m.create).not.toHaveBeenCalled()
    expect(w.text()).toContain('Replace ENG-0248 now?')
    await w.get('[data-testid="confirm-replace"]').trigger('click')
    await flushPromises()
    expect(m.create).toHaveBeenCalledTimes(1)
    expect(m.create.mock.calls[0][0]).toMatchObject({ property_id: 'p1', engagement_type: 'rental', commission_type: 'percent', commission_rate: 8 })
    expect(m.activate).toHaveBeenCalledWith('new1', { replaceActive: true })
  })

  it('does not save an invalid commission and lists the problem as a sentence', async () => {
    const w = await mountForm()
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(m.create).not.toHaveBeenCalled()
    expect(w.get('[data-testid="commission-errors"]').text()).toBe('Enter a percentage between 0 and 100.')
  })

  it('saves a draft without activating', async () => {
    const w = await mountForm()
    await w.get('#commission-rate').setValue('8')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(m.create).toHaveBeenCalledTimes(1)
    expect(m.activate).not.toHaveBeenCalled()
  })

  it('restores unit market-rent editing for rental mandates and saves the changed rents', async () => {
    m.getUnits.mockResolvedValue({
      units: [
        { id: 'u1', propertyId: 'p1', unitNumber: 'A1', unitType: 'apartment', status: 'available', marketRent: { amount: 300000, currency: 'XOF' } },
        { id: 'u2', propertyId: 'p1', unitNumber: 'A2', unitType: 'apartment', status: 'available', marketRent: { amount: 200000, currency: 'XOF' } }
      ]
    })
    const w = await mountForm()
    expect(w.find('[data-testid="unit-rents"]').exists()).toBe(true)
    await w.get('#unit-rent-u1').setValue('350000')
    await w.get('#commission-rate').setValue('8')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(m.updateUnit).toHaveBeenCalledTimes(1)
    expect(m.updateUnit.mock.calls[0][0]).toMatchObject({ id: 'u1', marketRent: { amount: 350000, currency: 'XOF' } })
  })
})

describe('EngagementForm (edit): end date both ways', () => {
  const existing = {
    id: 'e9', reference: 'ENG-0900', property_id: 'p1', engagement_type: 'rental', status: 'active',
    start_date: '2026-01-01T00:00:00Z', end_date: '2026-12-31T00:00:00Z', commission_type: 'percent', commission_rate: 8,
    property_title: 'Villa Basse', owner_name: 'Digital Connect Africa'
  }
  beforeEach(() => {
    setActivePinia(createPinia())
    m.query = {}
    m.getOne.mockReset().mockResolvedValue(existing)
    m.update.mockReset().mockResolvedValue({ ...existing, end_date: undefined })
    m.getProps.mockReset().mockResolvedValue({ items: [], total: 0, matching_engagements: 0, page: 1, page_size: 100 })
    m.getEngs.mockReset().mockResolvedValue({ engagements: [existing], total: 1, offset: 0, limit: 100 })
    m.getUnits.mockReset().mockResolvedValue({ units: [] })
    m.push.mockReset()
  })

  it('sends end_date: null when "Open-ended" is chosen on an engagement that had an end date', async () => {
    const w = await mountForm({ engagementId: 'e9' })
    expect((w.get('#eng-end-mode').element as HTMLSelectElement).value).toBe('date')
    await w.get('#eng-end-mode').setValue('open')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(m.update).toHaveBeenCalledTimes(1)
    expect(m.update.mock.calls[0][1]).toHaveProperty('end_date', null)
  })

  it('sends the new date when an end date is chosen', async () => {
    const w = await mountForm({ engagementId: 'e9' })
    await w.get('input[type="date"][aria-label="End Date"]').setValue('2027-03-31')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(m.update.mock.calls[0][1].end_date).toContain('2027-03-31')
  })
})
