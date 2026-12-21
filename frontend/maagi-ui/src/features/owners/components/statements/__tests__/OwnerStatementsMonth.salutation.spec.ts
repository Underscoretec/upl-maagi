/** The owners month list prints the owner's title before the name. */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enOwnerStatements from '@/locales/enhanced/en/ownerStatements.json'
import frOwnerStatements from '@/locales/enhanced/fr/ownerStatements.json'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import frSalutation from '@/locales/enhanced/fr/salutation.json'

const svc = vi.hoisted(() => ({ month: vi.fn(), estimates: vi.fn() }))
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: vi.fn() }))
vi.mock('@/services/ownerStatementsService', async (orig) => ({
  ...(await orig<typeof import('@/services/ownerStatementsService')>()),
  ownerStatementsService: svc,
}))

import OwnerStatementsMonth from '../OwnerStatementsMonth.vue'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({
    legacy: false,
    locale,
    messages: {
      en: { ownerStatements: enOwnerStatements, salutation: enSalutation },
      fr: { ownerStatements: frOwnerStatements, salutation: frSalutation },
    },
  })

const owner = (id: string, name: string, salutation?: string) => ({
  owner_id: id, owner_name: name, owner_code: `P-${id}`, has_email: true, statement: null, ...(salutation ? { salutation } : {}),
})

async function mountList(locale: 'en' | 'fr') {
  svc.month.mockResolvedValue({
    period: '2026-11',
    owners: [owner('o1', 'Pierre Agbedjro', 'mr'), owner('o2', 'SCI Kncig'), owner('o3', 'Awa Diallo', 'me')],
  })
  const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n(locale)], stubs: { RouterLink: RouterLinkStub } } })
  await flushPromises()
  return w
}

describe('OwnerStatementsMonth title', () => {
  beforeEach(() => {
    svc.month.mockReset()
    svc.estimates.mockResolvedValue({})
  })

  it('shows the short title before a person, nothing for an owner without one', async () => {
    const w = await mountList('fr')
    expect(w.find('[data-testid="owner-row-o1"]').text()).toContain('M. Pierre Agbedjro')
    expect(w.find('[data-testid="owner-row-o2"]').text()).toContain('SCI Kncig')
    expect(w.find('[data-testid="owner-row-o2"]').text()).not.toMatch(/(M\.|Mme|Mr|Mrs) SCI/)
    expect(w.find('[data-testid="owner-row-o3"]').text()).toContain('Me Awa Diallo')
  })

  it('uses the English form, and prints nothing for Me', async () => {
    const w = await mountList('en')
    expect(w.find('[data-testid="owner-row-o1"]').text()).toContain('Mr Pierre Agbedjro')
    expect(w.find('[data-testid="owner-row-o3"]').text()).toContain('Awa Diallo')
    expect(w.find('[data-testid="owner-row-o3"]').text()).not.toContain('Me Awa')
  })

  it('still finds an owner by the plain name and code', async () => {
    const w = await mountList('fr')
    await w.find('input[type="search"], input[type="text"]').setValue('agbedjro')
    expect(w.find('[data-testid="owner-row-o1"]').exists()).toBe(true)
    expect(w.find('[data-testid="owner-row-o2"]').exists()).toBe(false)
  })
})
