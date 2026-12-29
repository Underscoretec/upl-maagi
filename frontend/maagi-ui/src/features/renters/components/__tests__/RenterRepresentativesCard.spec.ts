import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { readSelectMenuValues } from '@/test-utils/selectMenu'
import RenterRepresentativesCard from '../RenterRepresentativesCard.vue'

vi.mock('@/services/renterRepresentativesApi', async (orig) => ({
  ...(await orig<typeof import('@/services/renterRepresentativesApi')>()),
  renterRepresentativesApi: { list: vi.fn().mockResolvedValue(null) },
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k, te: () => true }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))

const mountCard = (renterType: string, canEdit = true) =>
  mount(RenterRepresentativesCard, {
    props: { renterId: 'r1', renterType, canEdit },
    attachTo: document.body,
    global: { mocks: { $t: (k: string) => k }, stubs: { PhoneInput: true, SalutationSelect: true } },
  })

const roles = () => readSelectMenuValues('renter-representative-role')

describe('RenterRepresentativesCard', () => {
  beforeEach(() => vi.clearAllMocks())
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('offers legal representative, signatory and contact to a company', async () => {
    const w = mountCard('company')
    await flushPromises()
    await w.get('[data-testid="renter-representative-add"]').trigger('click')
    expect(await roles()).toEqual(['legal_representative', 'authorized_signatory', 'contact'])
  })

  it.each(['individual', 'individual_enterprise'])('does not offer a legal representative to %s', async (type) => {
    const w = mountCard(type)
    await flushPromises()
    await w.get('[data-testid="renter-representative-add"]').trigger('click')
    expect(await roles()).toEqual(['authorized_signatory', 'contact'])
  })

  it('hides the add action without write access', async () => {
    const w = mountCard('company', false)
    await flushPromises()
    expect(w.find('[data-testid="renter-representative-add"]').exists()).toBe(false)
  })
})
