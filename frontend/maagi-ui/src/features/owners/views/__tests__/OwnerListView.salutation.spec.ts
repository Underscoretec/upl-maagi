/** The owners list prints the title before an individual, and before a represented owner's contact person. */
import { describe, it, expect, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import frSalutation from '@/locales/enhanced/fr/salutation.json'

vi.mock('vue-router', async (orig) => ({
  ...(await orig<typeof import('vue-router')>()),
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {} }),
}))
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isInitialized: true, isAuthenticated: true, initialize: vi.fn() }),
}))

import OwnerListView from '../OwnerListView.vue'
import { useOwnerStore } from '@/stores/owner'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({
    legacy: false,
    locale,
    missingWarn: false,
    fallbackWarn: false,
    messages: { en: { salutation: enSalutation }, fr: { salutation: frSalutation } },
  })

const owner = (id: string, extra: Record<string, unknown>) => ({
  id, ownerType: 'individual', status: 'active', email: `${id}@x.test`, phone: '', ...extra,
})

async function mountList(locale: 'en' | 'fr') {
  const pinia = createPinia()
  setActivePinia(pinia)
  const store = useOwnerStore()
  store.fetchOwners = vi.fn()
  store.owners = [
    owner('a', { firstName: 'Pierre', lastName: 'Agbedjro', salutation: 'mr' }),
    owner('b', { firstName: 'Yao', lastName: 'Kouame', salutation: '' }),
    owner('c', { ownerType: 'company', companyName: 'SCI Kncig', managerName: 'Fatou Dosso', managerSalutation: 'mrs', salutation: '' }),
    owner('d', { firstName: 'Awa', lastName: 'Diallo', salutation: 'me' }),
  ] as never
  const w = mount(OwnerListView, {
    global: {
      plugins: [pinia, i18n(locale)],
      stubs: { RouterLink: RouterLinkStub, BulkImportWizard: true, OwnerGroupsTab: true },
    },
  })
  await flushPromises()
  return w
}

const rowText = (w: Awaited<ReturnType<typeof mountList>>, name: string) =>
  w.findAll('tbody tr').find((tr) => tr.text().includes(name))!.text()

describe('OwnerListView title', () => {
  it('prints the short title before an individual, nothing when none', async () => {
    const w = await mountList('fr')
    expect(rowText(w, 'Agbedjro')).toContain('M. Pierre Agbedjro')
    expect(rowText(w, 'Kouame')).toContain('Yao Kouame')
    expect(rowText(w, 'Kouame')).not.toMatch(/(M\.|Mme) Yao/)
  })

  it('keeps the company name and titles the contact person', async () => {
    const w = await mountList('fr')
    const text = rowText(w, 'SCI Kncig')
    expect(text).not.toContain('Mme SCI')
    expect(text).toContain('Mme Fatou Dosso')
  })

  it('uses English forms, and prints nothing for Me', async () => {
    const w = await mountList('en')
    expect(rowText(w, 'Agbedjro')).toContain('Mr Pierre Agbedjro')
    expect(rowText(w, 'SCI Kncig')).toContain('Mrs Fatou Dosso')
    expect(rowText(w, 'Diallo')).toContain('Awa Diallo')
    expect(rowText(w, 'Diallo')).not.toContain('Me Awa')
  })
})
