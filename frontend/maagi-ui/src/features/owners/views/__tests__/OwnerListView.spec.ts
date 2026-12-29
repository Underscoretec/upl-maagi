/**
 * The owners directory view: rows with display names, the portfolio strip that ignores filters, the breakdown
 * popover, the filters drawer (draft, Apply, Escape), the bulk bar replacing the toolbar, and the failure state.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enOwnerDirectory from '@/locales/enhanced/en/ownerDirectory.json'
import frOwnerDirectory from '@/locales/enhanced/fr/ownerDirectory.json'
import enSalutation from '@/locales/enhanced/en/salutation.json'

const api = vi.hoisted(() => ({
  list: vi.fn(),
  summary: vi.fn(),
  bulkStatus: vi.fn(),
  listGroups: vi.fn(),
  groupMemberIds: vi.fn(),
  addToGroup: vi.fn(),
}))
const router = vi.hoisted(() => ({ push: vi.fn(), replace: vi.fn() }))

vi.mock('@/services/ownerDirectoryApi', () => ({ ownerDirectoryApi: api }))
vi.mock('vue-router', async (orig) => ({
  ...(await orig<typeof import('vue-router')>()),
  useRouter: () => router,
  useRoute: () => ({ query: {}, params: {}, name: 'owners-list' }),
}))
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isInitialized: true, isAuthenticated: true, initialize: vi.fn(), user: { id: 'u1', tenantId: 't1' } }),
}))
vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({ isAgencyAdmin: ref(true), isSystemAdmin: ref(false), hasPermission: () => true }),
}))
vi.mock('@/services/customizationsApi', () => ({
  customizationsApi: {
    getUISchema: vi.fn(async (name: string) => {
      if (name === 'party_name_prefixes') {
        return { empty: false, fields: [{ key: 'prefix', options: [{ value: 'ayants_droit', translations: { en: 'AYANTS DROIT' }, aliases: ['AYANTS DROIT'] }] }] }
      }
      if (name === 'business_registration') {
        return { empty: false, fields: [{ key: 'legal_form', options: [{ value: 'sci', translations: { en: 'SCI' }, aliases: ['S.C.I'] }] }] }
      }
      if (name === 'owner_category') {
        return {
          empty: false,
          fields: [{
            key: 'category',
            options: [
              { value: 'individual', translations: { en: 'Private individual' }, shortTranslations: { en: 'Individual' } },
              { value: 'company', translations: { en: 'Company' }, shortTranslations: { en: 'Company' } },
              { value: 'joint_tenancy', translations: { en: 'Joint ownership (indivision)' }, shortTranslations: { en: 'Joint ownership' } },
            ],
          }],
        }
      }
      return { empty: true, fields: [] }
    }),
  },
}))

import OwnerListView from '../OwnerListView.vue'
import { resetOwnerIdentityPacksCache } from '@/composables/useOwnerIdentityPacks'
import { resetPartyCategoriesCache } from '@/composables/usePartyCategories'

const owner = (id: string, extra: Record<string, unknown>) => ({
  id, owner_type: 'individual', status: 'active', email: `${id}@x.test`, phone: '', properties_count: 0, owner_code: `P-${id}`, ...extra,
})

const OWNERS = [
  owner('a', { first_name: 'Aïcha', last_name: 'Koné', phone: '+2250707080021', properties_count: 2 }),
  owner('b', { owner_type: 'joint_tenancy', company_name: 'AYANTS DROIT Serifou', primary_contact: { full_name: 'Mamadou Chérif', phone: '+2250000000000' } }),
  owner('c', { owner_type: 'company', company_name: 'SCI Résidence Laguna', status: 'inactive' }),
]

const i18n = (locale: 'en' | 'fr' = 'en') =>
  createI18n({
    legacy: false,
    locale,
    missingWarn: false,
    fallbackWarn: false,
    messages: {
      en: { ownerDirectory: enOwnerDirectory, salutation: enSalutation, common: { close: 'Close', cancel: 'Cancel' }, navigation: { propertyOwners: 'Owners' } },
      fr: { ownerDirectory: frOwnerDirectory, common: { close: 'Fermer' }, navigation: { propertyOwners: 'Propriétaires' } },
    },
  })

async function mountList(locale: 'en' | 'fr' = 'en') {
  setActivePinia(createPinia())
  const w = mount(OwnerListView, {
    attachTo: document.body,
    global: {
      plugins: [i18n(locale)],
      stubs: { RouterLink: RouterLinkStub, BulkImportWizard: true, OwnerGroupsTab: true, PhoneInput: true, SalutationSelect: true },
    },
  })
  await flushPromises()
  return w
}

beforeEach(() => {
  document.body.innerHTML = ''
  vi.clearAllMocks()
  localStorage.clear()
  resetOwnerIdentityPacksCache()
  resetPartyCategoriesCache()
  api.list.mockResolvedValue({ items: OWNERS, total: 3, page: 1, page_size: 25, total_pages: 1 })
  api.summary.mockResolvedValue({ total: 129, active: 106, inactive: 23, by_category: { individual: 92, joint_tenancy: 4 } })
})

describe('OwnerListView', () => {
  it('lists owners with display names, short types, contacts and gaps', async () => {
    const w = await mountList()
    const rows = w.findAll('[data-testid^="owner-row-"]')
    expect(rows).toHaveLength(3)
    expect(rows[1].find('[data-testid="owner-name"]').text()).toBe('AYANTS DROIT Serifou')
    expect(rows[1].find('[data-testid="owner-avatar"]').text()).toBe('SE') // the prefix is skipped for initials
    expect(rows[1].find('[data-testid="type-pill-joint_tenancy"]').text()).toBe('Joint ownership')
    expect(rows[1].text()).toContain('Mamadou Chérif')
    expect(rows[1].text()).toContain('Phone unavailable') // the placeholder number is not shown
    expect(rows[0].text()).toContain('+225 07 07 08 0021') // a person is their own contact
    expect(rows[2].find('[data-testid="owner-name"]').text()).toBe('SCI Résidence Laguna')
    expect(rows[2].find('[data-testid="owner-avatar"]').text()).toBe('RL')
    expect(rows[2].text()).toContain('No primary contact')
    expect(w.get('[data-testid="owner-count"]').text()).toBe('3 owners')
  })

  it('asks for Active owners by default and shows the whole portfolio in the strip', async () => {
    const w = await mountList()
    expect(api.list).toHaveBeenCalledWith({ page: 1, page_size: 25, status: 'active' })
    expect(w.get('[data-testid="kpi-all"]').text()).toContain('129')
    expect(w.get('[data-testid="kpi-active"]').text()).toContain('106')
    expect(w.get('[data-testid="kpi-active"]').attributes('aria-pressed')).toBe('true')
  })

  it('a breakdown row filters by category without moving the strip, Show all clears everything', async () => {
    const w = await mountList()
    await w.get('[data-testid="kpi-breakdown"]').trigger('click')
    expect(w.get('[data-testid="breakdown-company-count"]').text()).toBe('0') // zero rows stay visible
    expect(w.get('[data-testid="breakdown-individual-bar"]').attributes('style')).toContain('100%')
    await w.get('[data-testid="breakdown-joint_tenancy"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25, status: 'active', categories: 'joint_tenancy' })
    expect(w.findAll('[data-testid="filter-chip"]').map((c) => c.text())).toEqual(['Joint ownership'])
    expect(w.get('[data-testid="owner-filters-button"]').text()).toBe('Filters (1)')
    expect(w.get('[data-testid="kpi-all"]').text()).toContain('129')

    await w.get('[data-testid="kpi-breakdown"]').trigger('click')
    await w.get('[data-testid="breakdown-show-all"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25 })
    expect(w.get('[data-testid="kpi-all"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="filter-chip"]').exists()).toBe(false)
  })

  it('Clear filters keeps the search and the status', async () => {
    const w = await mountList()
    await w.get('[data-testid="kpi-inactive"]').trigger('click')
    await w.get('[data-testid="owner-search"]').setValue('Laguna')
    await w.get('[data-testid="owner-search"]').trigger('keydown.enter')
    await w.get('[data-testid="kpi-breakdown"]').trigger('click')
    await w.get('[data-testid="breakdown-individual"]').trigger('click')
    await flushPromises()
    await w.get('[data-testid="clear-filters"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25, status: 'inactive', search: 'Laguna' })
  })

  it('the filters drawer works on a draft: Escape discards, Apply commits and counts groups', async () => {
    const w = await mountList()
    const q = (id: string) => document.body.querySelector(`[data-testid="${id}"]`) as HTMLElement
    const click = async (id: string) => {
      q(id).click()
      await flushPromises()
    }
    await w.get('[data-testid="owner-filters-button"]').trigger('click')
    await click('filter-category-company')
    await click('filter-category-joint_tenancy')
    expect(document.body.textContent).toContain('1 criteria selected')
    expect(document.body.textContent).toContain('Changes pending')
    document.body.querySelector('[role="dialog"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(q('owner-filters-drawer')).toBeNull()
    expect(w.find('[data-testid="filter-chip"]').exists()).toBe(false)

    await w.get('[data-testid="owner-filters-button"]').trigger('click')
    await click('filter-category-company')
    await click('filter-category-joint_tenancy')
    await click('filters-apply')
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25, status: 'active', categories: 'company,joint_tenancy' })
    expect(w.get('[data-testid="owner-filters-button"]').text()).toBe('Filters (1)')
    expect(w.findAll('[data-testid="filter-chip"]')).toHaveLength(2)
  })

  it('selecting shows the bulk bar in place of the toolbar and clears when the result set changes', async () => {
    const w = await mountList()
    expect(w.find('[data-testid="owner-bulk-bar"]').exists()).toBe(false)
    await w.get('[data-testid="select-a"]').setValue(true)
    expect(w.get('[data-testid="bulk-selected"]').text()).toBe('1 selected')
    expect(w.find('[data-testid="owner-search"]').exists()).toBe(false)
    expect((w.get('[data-testid="select-page"]').element as HTMLInputElement).indeterminate).toBe(true)
    expect(w.find('[data-testid="bulk-export"]').exists()).toBe(true)
    expect(w.find('[data-testid="bulk-assign-contact"]').exists()).toBe(true)
    expect(w.find('[data-testid="bulk-add-to-group"]').exists()).toBe(true)
    expect(w.find('[data-testid="bulk-deactivate"]').exists()).toBe(true)
    expect(w.find('[data-testid="bulk-activate"]').exists()).toBe(false)

    await w.get('[data-testid="kpi-inactive"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="owner-bulk-bar"]').exists()).toBe(false)
  })

  it('header checkbox selects the whole page', async () => {
    const w = await mountList()
    await w.get('[data-testid="select-page"]').setValue(true)
    expect(w.get('[data-testid="bulk-selected"]').text()).toBe('3 selected')
    expect(w.find('[data-testid="bulk-activate"]').exists()).toBe(true) // the inactive one can be activated
  })

  it('a failed load shows Retry; an invalid filter offers to clear the filters', async () => {
    api.list.mockRejectedValueOnce({ response: { data: { code: 'owner.filter_invalid' } } })
    const w = await mountList()
    expect(w.get('[data-testid="owner-error"]').text()).toContain('One of the filters is not valid')
    await w.get('[data-testid="owner-retry"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="owner-error"]').exists()).toBe(false)
    expect(w.findAll('[data-testid^="owner-row-"]')).toHaveLength(3)
  })

  it('shows the no-match state with Clear filters, keeping the controls', async () => {
    const w = await mountList()
    api.list.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 25, total_pages: 0 })
    await w.get('[data-testid="owner-search"]').setValue('nobody')
    await w.get('[data-testid="owner-search"]').trigger('keydown.enter')
    await flushPromises()
    expect(w.get('[data-testid="owner-empty"]').text()).toContain('No owners match')
    expect(w.find('[data-testid="owner-search"]').exists()).toBe(true)
  })

  it('ignores a stale response that arrives after a newer one', async () => {
    let resolveFirst: (v: unknown) => void = () => {}
    api.list.mockReset()
    api.list
      .mockImplementationOnce(() => new Promise((r) => (resolveFirst = r)))
      .mockResolvedValueOnce({ items: [OWNERS[2]], total: 1, page: 1, page_size: 25, total_pages: 1 })
    const w = await mountList()
    await w.get('[data-testid="kpi-inactive"]').trigger('click')
    await flushPromises()
    resolveFirst({ items: OWNERS, total: 3, page: 1, page_size: 25, total_pages: 1 })
    await flushPromises()
    expect(w.findAll('[data-testid^="owner-row-"]')).toHaveLength(1)
  })

  it('sorts by a clicked header (arrow and aria-sort), keeps the sort with the filters, back to page 1', async () => {
    const w = await mountList()
    expect(w.get('th[aria-sort]').attributes('aria-sort')).toBe('none')
    expect(api.list.mock.calls[0][0].sort_by).toBeUndefined() // the backend's default order until a click
    await w.get('[data-testid="sort-owner"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25, status: 'active', sort_by: 'name', sort_order: 'asc' })
    expect(w.findAll('th').find((t) => t.attributes('aria-sort') === 'ascending')).toBeTruthy()
    await w.get('[data-testid="sort-owner"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25, status: 'active', sort_by: 'name', sort_order: 'desc' })
    expect(w.findAll('th').find((t) => t.attributes('aria-sort') === 'descending')).toBeTruthy()
    await w.get('[data-testid="sort-status"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ page: 1, page_size: 25, status: 'active', sort_by: 'status', sort_order: 'asc' })
    expect(router.replace).toHaveBeenLastCalledWith({ query: { sort: 'status', order: 'asc' } })
    expect(w.find('[data-testid="sort-contact"]').exists()).toBe(false)
  })

  it('speaks French', async () => {
    const w = await mountList('fr')
    expect(w.get('[data-testid="add-owner-button"]').text()).toBe('Ajouter un propriétaire')
    expect(w.get('[data-testid="kpi-all"]').text()).toContain('Tous les propriétaires')
    expect(w.get('[data-testid="owner-count"]').text()).toBe('3 propriétaires')
  })
})
