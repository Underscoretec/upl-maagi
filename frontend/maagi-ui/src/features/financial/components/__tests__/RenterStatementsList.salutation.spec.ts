/** The renters statements list prints the renter's title before the name. */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enStatements from '@/locales/enhanced/en/statements.json'
import frStatements from '@/locales/enhanced/fr/statements.json'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import frSalutation from '@/locales/enhanced/fr/salutation.json'

const list = vi.hoisted(() => vi.fn())
vi.mock('@/services/statementsService', () => ({ statementsService: { list } }))

import RenterStatementsList from '../RenterStatementsList.vue'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({
    legacy: false,
    locale,
    messages: {
      en: { statements: enStatements, salutation: enSalutation },
      fr: { statements: frStatements, salutation: frSalutation },
    },
  })

const row = (id: string, name: string, salutation?: string) => ({
  id, statement_number: '', party_type: 'renter', party_id: `p-${id}`, party_name: name, party_code: `R-${id}`,
  status: 'issued', amount_due: 0, currency: 'XOF', has_pdf: false, ...(salutation ? { salutation } : {}),
})

async function mountList(locale: 'en' | 'fr') {
  list.mockResolvedValue({
    total_count: 3,
    statements: [row('a', 'Christelle Flora Adjo', 'mrs'), row('b', 'Yao Kouame'), row('c', 'Awa Diallo', 'me')],
  })
  const w = mount(RenterStatementsList, { global: { plugins: [i18n(locale)], stubs: { RouterLink: RouterLinkStub } } })
  await flushPromises()
  return w
}

describe('RenterStatementsList title', () => {
  beforeEach(() => list.mockReset())

  it('shows the short title in French, none when the renter has no title', async () => {
    const w = await mountList('fr')
    expect(w.find('[data-testid="renter-row-a"]').text()).toContain('Mme Christelle Flora Adjo')
    expect(w.find('[data-testid="renter-row-b"]').text()).toContain('Yao Kouame')
    expect(w.find('[data-testid="renter-row-b"]').text()).not.toMatch(/(M\.|Mme) Yao/)
    expect(w.find('[data-testid="renter-row-c"]').text()).toContain('Me Awa Diallo')
  })

  it('uses English forms, and prints nothing for Me', async () => {
    const w = await mountList('en')
    expect(w.find('[data-testid="renter-row-a"]').text()).toContain('Mrs Christelle Flora Adjo')
    expect(w.find('[data-testid="renter-row-c"]').text()).not.toContain('Me Awa')
    expect(w.find('[data-testid="renter-row-c"]').text()).toContain('Awa Diallo')
  })

  it('searches on the plain name and the code', async () => {
    const w = await mountList('fr')
    await w.find('input').setValue('adjo')
    expect(w.find('[data-testid="renter-row-a"]').exists()).toBe(true)
    expect(w.find('[data-testid="renter-row-b"]').exists()).toBe(false)
    await w.find('input').setValue('R-b')
    expect(w.find('[data-testid="renter-row-b"]').exists()).toBe(true)
  })
})
