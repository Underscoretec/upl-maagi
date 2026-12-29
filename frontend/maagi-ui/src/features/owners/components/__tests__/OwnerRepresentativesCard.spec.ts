import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { readSelectMenuValues } from '@/test-utils/selectMenu'
import OwnerRepresentativesCard from '../OwnerRepresentativesCard.vue'

vi.mock('@/services/ownerRepresentativesApi', async (orig) => ({
  ...(await orig<typeof import('@/services/ownerRepresentativesApi')>()),
  ownerRepresentativesApi: { list: vi.fn().mockResolvedValue(null) },
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k, te: () => true }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))

afterEach(() => {
  document.body.innerHTML = ''
})

const mountCard = (ownerType: string) =>
  mount(OwnerRepresentativesCard, {
    props: { ownerId: 'o1', ownerType },
    attachTo: document.body,
    global: { mocks: { $t: (k: string) => k }, stubs: { PhoneInput: true, SalutationSelect: true } },
  })

describe('OwnerRepresentativesCard role filtering', () => {
  beforeEach(() => vi.clearAllMocks())

  it('offers the legal representative role to an organisation', async () => {
    const w = mountCard('company')
    await flushPromises()
    await w.get('[data-testid="representative-add"]').trigger('click')
    const values = await readSelectMenuValues('representative-role')
    expect(values).toContain('legal_representative')
    expect(values).toHaveLength(4)
  })

  it('does not offer it to a natural person', async () => {
    const w = mountCard('individual')
    await flushPromises()
    await w.get('[data-testid="representative-add"]').trigger('click')
    const values = await readSelectMenuValues('representative-role')
    expect(values).not.toContain('legal_representative')
    expect(values).toHaveLength(3)
  })
})
