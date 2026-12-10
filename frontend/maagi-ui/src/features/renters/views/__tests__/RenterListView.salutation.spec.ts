/** The renters list prints the title before an individual's name, and before a company's contact person. */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import frSalutation from '@/locales/enhanced/fr/salutation.json'

const getRenters = vi.hoisted(() => vi.fn())
vi.mock('@/services/renterService', () => ({ renterService: { getRenters } }))
vi.mock('vue-router', async (orig) => ({
  ...(await orig<typeof import('vue-router')>()),
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {} }),
}))
vi.mock('@/composables/useBulkImportRefresh', () => ({ useBulkImportRefresh: () => ({ onRefresh: vi.fn() }) }))

import RenterListView from '../RenterListView.vue'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({
    legacy: false,
    locale,
    missingWarn: false,
    fallbackWarn: false,
    messages: { en: { salutation: enSalutation }, fr: { salutation: frSalutation } },
  })

const renter = (id: string, extra: Record<string, unknown>) => ({
  id, renter_type: 'individual', status: 'active', email: `${id}@x.test`, phone: '', ...extra,
})

async function mountList(locale: 'en' | 'fr') {
  getRenters.mockResolvedValue({
    total: 4,
    renters: [
      renter('a', { first_name: 'Christelle Flora', last_name: 'Adjo', salutation: 'mrs' }),
      renter('b', { first_name: 'Yao', last_name: 'Kouame' }),
      renter('c', { renter_type: 'company', company_name: 'Sika SARL', contact_person_name: 'Fatou Dosso', salutation: 'mrs' }),
      renter('d', { first_name: 'Awa', last_name: 'Diallo', salutation: 'me' }),
    ],
  })
  const w = mount(RenterListView, {
    global: {
      plugins: [i18n(locale)],
      stubs: { RouterLink: RouterLinkStub, LeasingTabs: true, BulkImportWizard: true },
    },
  })
  await flushPromises()
  return w
}

const rowText = (w: Awaited<ReturnType<typeof mountList>>, name: string) =>
  w.findAll('tbody tr').find((tr) => tr.text().includes(name))!.text()

describe('RenterListView title', () => {
  beforeEach(() => getRenters.mockReset())

  it('prints the title before an individual, nothing when there is none', async () => {
    const w = await mountList('fr')
    expect(rowText(w, 'Adjo')).toContain('Mme Christelle Flora Adjo')
    expect(rowText(w, 'Kouame')).not.toMatch(/(M\.|Mme|Mr) Yao/)
  })

  it('keeps the company name and titles the contact person', async () => {
    const w = await mountList('fr')
    const text = rowText(w, 'Sika SARL')
    expect(text).not.toContain('Mme Sika')
    expect(text).toContain('Mme Fatou Dosso')
  })

  it('uses the screen language, and EN prints nothing for Me', async () => {
    const w = await mountList('en')
    expect(rowText(w, 'Adjo')).toContain('Mrs Christelle Flora Adjo')
    expect(rowText(w, 'Diallo')).toContain('Awa Diallo')
    expect(rowText(w, 'Diallo')).not.toContain('Me Awa')
  })
})
