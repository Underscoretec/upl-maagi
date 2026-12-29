import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import { createI18n } from 'vue-i18n'
import taxEn from '@/locales/enhanced/en/tax.json'
import type { TaxExpenseAudit } from '@/services/taxExpenseLinkApi'

const { getAudit, link, unlink } = vi.hoisted(() => ({ getAudit: vi.fn(), link: vi.fn(), unlink: vi.fn() }))
vi.mock('@/services/taxExpenseLinkApi', () => ({ getTaxExpenseAudit: getAudit, linkTaxExpenses: link, unlinkTaxExpense: unlink }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))
vi.mock('@/composables/useConfirmDialog', () => ({ confirmDialog: vi.fn().mockResolvedValue(true) }))
vi.mock('../../composables/useTaxPermissions', () => ({ useTaxPermissions: () => ({ canManageTax: ref(true) }) }))

import TaxExpenseLinksView from '../TaxExpenseLinksView.vue'

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: { tax: (taxEn as { tax?: unknown }).tax ?? taxEn } } })
const file = (id: string, year = 2026) => ({ dossier_id: id, fiscal_year: year, asset_label: 'Villa' })

function audit(): TaxExpenseAudit {
  return {
    expenses: [
      { expense_id: 'e1', owner_id: 'o1', owner_name: 'Adjo', owner_salutation: '', description: 'Acompte', amount: 150000, currency: 'XOF', paid_on: '2026-02-05', paid_with_advance: false,
        suggested: file('d1'), suggest_reason: 'single_file', years: [2026, 2025], choices: [file('d1')] },
      { expense_id: 'e2', owner_id: 'o2', owner_name: 'Koffi', owner_salutation: '', description: 'Acompte', amount: 50000, currency: 'XOF', paid_on: '2026-03-05', paid_with_advance: true,
        suggest_reason: 'choose', years: [2026, 2025], choices: [file('d2'), file('d3', 2025)] },
      { expense_id: 'e3', owner_id: 'o3', owner_name: 'Awa', owner_salutation: '', description: 'Impôt', amount: 10000, currency: 'XOF', paid_on: '2026-03-05', paid_with_advance: false,
        suggest_reason: 'no_tax_file', years: [2026, 2025], choices: [] },
      { expense_id: 'e4', owner_id: 'o1', owner_name: 'Adjo', owner_salutation: '', description: 'Impôt', amount: 20000, currency: 'XOF', paid_on: '2026-01-05', paid_with_advance: false,
        link: { id: 'l4', kind: 'tax_file', ...file('d1'), origin: 'manual', applied: 20000, pending: 0 }, years: [2026, 2025], choices: [file('d1')] }
    ],
    count: 4, earlier_year_count: 0, earlier_year_amount: 0, unlinked_count: 3, unlinked_amount: 210000, linked_amount: 20000, pending_amount: 0, currency: 'XOF', legacy_instalments_without_file: 0
  }
}

const mountView = () => mount(TaxExpenseLinksView, { global: { plugins: [i18n] } })
const find = (w: ReturnType<typeof mountView>, id: string) => w.find(`[data-testid="${id}"]`)

describe('TaxExpenseLinksView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getAudit.mockResolvedValue(audit())
    link.mockResolvedValue([{ expense_id: 'e1', link_id: 'l1', dossier_id: 'd1', applied: 150000, pending: 0 }])
  })

  it('lists the expenses not linked with nothing preselected, the hint shown', async () => {
    const w = mountView()
    await flushPromises()
    expect(find(w, 'tax-expense-link-suggested').exists()).toBe(false)
    expect((find(w, 'tax-expense-file-e1').element as HTMLSelectElement).value).toBe('')
    expect(find(w, 'tax-expense-link-e1').attributes('disabled')).toBeDefined()
    expect(find(w, 'tax-expense-hint-e1').exists()).toBe(true)
    expect(find(w, 'tax-expense-advance-e2').exists()).toBe(true)
    expect(find(w, 'tax-expense-e4').exists()).toBe(false)
  })

  it('links a chosen tax file, or sets an expense aside as an earlier year', async () => {
    const w = mountView()
    await flushPromises()
    await find(w, 'tax-expense-file-e2').setValue('d3')
    await find(w, 'tax-expense-link-e2').trigger('click')
    await flushPromises()
    expect(link).toHaveBeenLastCalledWith([{ expense_id: 'e2', dossier_id: 'd3' }])
    await find(w, 'tax-expense-file-e3').setValue('__earlier_year__')
    await find(w, 'tax-expense-link-e3').trigger('click')
    await flushPromises()
    expect(link).toHaveBeenLastCalledWith([{ expense_id: 'e3', earlier_year: true }])
  })

  it('unlinks a linked expense', async () => {
    const w = mountView()
    await flushPromises()
    await find(w, 'tax-expense-filter-linked').trigger('click')
    await find(w, 'tax-expense-unlink-e4').trigger('click')
    await flushPromises()
    expect(unlink).toHaveBeenCalledWith('l4')
  })
})
