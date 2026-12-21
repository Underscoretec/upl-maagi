import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import { createI18n } from 'vue-i18n'
import propertyTaxEn from '@/locales/enhanced/en/propertyTax.json'

const { listPage, deleteDecl, getOwners } = vi.hoisted(() => ({
  listPage: vi.fn(),
  deleteDecl: vi.fn(),
  getOwners: vi.fn()
}))

vi.mock('@/services/propertyTaxApi', () => ({
  default: { listDeclarationsPage: listPage, deleteTaxDeclaration: deleteDecl }
}))
vi.mock('@/services/ownerService', () => ({ ownerService: { getOwners } }))
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: { year: '2026' }, params: {} })
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))
vi.mock('@/features/import/components/BulkImportWizard.vue', () => ({ default: { name: 'BulkImportWizard', render: () => null } }))
vi.mock('../../components/CreateTaxRecordModal.vue', () => ({ default: { name: 'CreateTaxRecordModal', render: () => null } }))
vi.mock('../../components/InstallmentStatusCell.vue', () => ({ default: { name: 'InstallmentStatusCell', render: () => null } }))
vi.mock('../../composables/useTaxPermissions', () => ({ useTaxPermissions: () => ({ canManageTax: ref(true) }) }))

import TaxDeclarationsView from '../TaxDeclarationsView.vue'
import ListPagination from '@/components/common/ListPagination.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  missingWarn: false,
  fallbackWarn: false,
  messages: {
    en: {
      propertyTax: propertyTaxEn,
      common: { pageOf: 'Page {current} of {total}', first: 'First', last: 'Last', previous: 'Previous', next: 'Next' },
      salutations: { short: { mrs: 'Mrs' } }
    }
  }
})

const stubs = {
  InstallmentStatusCell: true,
  CreateTaxRecordModal: true,
  BulkImportWizard: true
}

function declaration(id: string, over: Record<string, unknown> = {}) {
  return {
    id,
    taxYear: 2026,
    ownerName: 'Affoué Kouamé',
    ownerSalutation: 'mrs',
    ownerCode: 'OWN-A',
    ownerDeclarationCount: 2,
    propertyName: 'Villa ' + id,
    propertyCode: 'P-' + id,
    taxCenter: 'Plateau',
    annualTax: { amount: 400000, currency: 'XOF' },
    previousArrears: 0,
    installments: [],
    ...over
  }
}

function pageOf(declarations: unknown[], total: number) {
  return {
    declarations,
    total,
    page: 1,
    pageSize: 20,
    statusCounts: { paid: 3, partial: 5, due: 7, overdue: 11 },
    taxCenters: ['Cocody', 'Plateau']
  }
}

describe('TaxDeclarationsView', () => {
  beforeEach(() => {
    listPage.mockReset()
    getOwners.mockReset()
    listPage.mockResolvedValue(pageOf([declaration('d1'), declaration('d2')], 45))
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('loads the first page from the server and shows its totals and counts', async () => {
    const w = mount(TaxDeclarationsView, { global: { plugins: [i18n], stubs } })
    await flushPromises()

    expect(listPage).toHaveBeenCalledTimes(1)
    expect(listPage).toHaveBeenCalledWith(expect.objectContaining({ year: 2026, page: 1, pageSize: 20, search: '', status: '' }))
    expect(getOwners).not.toHaveBeenCalled()

    expect(w.get('[data-testid="declarations-total"]').text()).toContain('45')
    expect(w.get('[data-testid="count-paid"]').text()).toBe('3')
    expect(w.get('[data-testid="count-partial"]').text()).toBe('5')
    expect(w.get('[data-testid="count-overdue"]').text()).toBe('11')

    const row = w.get('[data-testid="declaration-row-d1"]')
    expect(row.text()).toContain('Affoué Kouamé')
    expect(row.text()).toContain('2') // owner's declaration count badge
    expect(w.find('[data-testid="declaration-row-d2"]').exists()).toBe(true)

    // Tax centre options come from the server.
    const centers = w.get('[data-testid="tax-center-filter"]').findAll('option').map(o => o.text())
    expect(centers).toEqual(expect.arrayContaining(['Cocody', 'Plateau']))

    const pager = w.getComponent(ListPagination)
    expect(pager.props()).toMatchObject({ page: 1, total: 45, limit: 20 })
  })

  it('asks the server for another page', async () => {
    const w = mount(TaxDeclarationsView, { global: { plugins: [i18n], stubs } })
    await flushPromises()

    w.getComponent(ListPagination).vm.$emit('update:page', 3)
    await flushPromises()

    expect(listPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 3, pageSize: 20 }))
    expect(w.getComponent(ListPagination).props('page')).toBe(3)
  })

  it('sends filters to the server and goes back to page 1', async () => {
    const w = mount(TaxDeclarationsView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    w.getComponent(ListPagination).vm.$emit('update:page', 2)
    await flushPromises()

    await w.get('[data-testid="status-filter"]').setValue('overdue')
    await flushPromises()
    expect(listPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, status: 'overdue' }))

    await w.get('[data-testid="quarter-filter"]').setValue('2')
    await w.get('[data-testid="tax-center-filter"]').setValue('Cocody')
    await w.get('[data-testid="legal-status-filter"]').setValue('none')
    await flushPromises()
    expect(listPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1, status: 'overdue', quarter: '2', taxCenter: 'Cocody', legalStatus: 'none'
    }))
  })

  it('debounces the search by 300 ms', async () => {
    vi.useFakeTimers()
    const w = mount(TaxDeclarationsView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    listPage.mockClear()

    const input = w.get('[data-testid="declarations-search"]')
    await input.setValue('kou')
    await input.setValue('kouame')
    vi.advanceTimersByTime(299)
    expect(listPage).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    await flushPromises()
    expect(listPage).toHaveBeenCalledTimes(1)
    expect(listPage).toHaveBeenCalledWith(expect.objectContaining({ page: 1, search: 'kouame' }))
  })

  it('ignores a slower, older response', async () => {
    let resolveFirst: (v: unknown) => void = () => {}
    listPage.mockReset()
    listPage
      .mockImplementationOnce(() => new Promise(r => { resolveFirst = r }))
      .mockResolvedValueOnce(pageOf([declaration('new')], 1))
    const w = mount(TaxDeclarationsView, { global: { plugins: [i18n], stubs } })
    await w.get('[data-testid="status-filter"]').setValue('paid')
    await flushPromises()
    resolveFirst(pageOf([declaration('old')], 99))
    await flushPromises()

    expect(w.find('[data-testid="declaration-row-new"]').exists()).toBe(true)
    expect(w.find('[data-testid="declaration-row-old"]').exists()).toBe(false)
    expect(w.get('[data-testid="declarations-total"]').text()).toContain('1')
  })
})
