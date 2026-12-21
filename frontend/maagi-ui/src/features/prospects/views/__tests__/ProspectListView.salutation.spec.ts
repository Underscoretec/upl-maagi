/** The prospects list prints the title before the name. */
import { describe, it, expect, vi } from 'vitest'
import { ref } from 'vue'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import frSalutation from '@/locales/enhanced/fr/salutation.json'

const base = { email: 'p@x.test', status: 'new', source: 'website' }

vi.mock('@/composables/useProspects', () => ({
  useProspects: () => ({
    prospects: ref([
      { id: 'a', first_name: 'Pierre', last_name: 'Agbedjro', salutation: 'mr', ...base },
      { id: 'b', first_name: 'Yao', last_name: 'Kouame', salutation: null, ...base },
      { id: 'c', first_name: 'Awa', last_name: 'Diallo', salutation: 'me', ...base },
    ]),
    loading: ref(false),
    error: ref(null),
    currentPage: ref(1),
    totalPages: ref(1),
    totalProspects: ref(3),
    statusFilter: ref(''),
    sourceFilter: ref(''),
    fetchProspects: vi.fn(),
    setStatusFilter: vi.fn(),
    setSourceFilter: vi.fn(),
    nextPage: vi.fn(),
    previousPage: vi.fn(),
    approveProspect: vi.fn(),
    startVetting: vi.fn(),
  }),
}))
vi.mock('@/composables/useBulkImportRefresh', () => ({ useBulkImportRefresh: () => ({ onRefresh: vi.fn() }) }))
vi.mock('vue-router', async (orig) => ({
  ...(await orig<typeof import('vue-router')>()),
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {} }),
}))

import ProspectListView from '../ProspectListView.vue'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({
    legacy: false,
    locale,
    missingWarn: false,
    fallbackWarn: false,
    messages: { en: { salutation: enSalutation }, fr: { salutation: frSalutation } },
  })

async function mountList(locale: 'en' | 'fr') {
  const w = mount(ProspectListView, {
    global: {
      plugins: [i18n(locale)],
      stubs: { RouterLink: RouterLinkStub, CreateProspectModal: true, EditProspectModal: true, ConvertToRenterModal: true, BulkImportProspectsModal: true, ConfirmationModal: true },
    },
  })
  await flushPromises()
  return w
}

const rowText = (w: Awaited<ReturnType<typeof mountList>>, name: string) =>
  w.findAll('tbody tr').find((tr) => tr.text().includes(name))!.text()

describe('ProspectListView title', () => {
  it('prints the short title in French and nothing when there is none', async () => {
    const w = await mountList('fr')
    expect(rowText(w, 'Agbedjro')).toContain('M. Pierre Agbedjro')
    expect(rowText(w, 'Kouame')).not.toMatch(/(M\.|Mme) Yao/)
    expect(rowText(w, 'Kouame')).toContain('Yao Kouame')
  })

  it('uses English forms, and prints nothing for Me', async () => {
    const w = await mountList('en')
    expect(rowText(w, 'Agbedjro')).toContain('Mr Pierre Agbedjro')
    expect(rowText(w, 'Diallo')).not.toContain('Me Awa')
    expect(rowText(w, 'Diallo')).toContain('Awa Diallo')
  })
})
