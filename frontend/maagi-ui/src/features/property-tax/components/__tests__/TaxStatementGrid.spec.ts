import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enTax from '@/locales/enhanced/en/tax.json'
import TaxStatementGrid from '../TaxStatementGrid.vue'
import { emptyGridRow, zeroAmounts } from '../../utils/taxStatements'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { tax: enTax } } })

function mountGrid(total = zeroAmounts()) {
  const r1 = { ...emptyGridRow(), fiscal_year: 2026, amount_issued: 288000, remaining: 288000 }
  const r2 = { ...emptyGridRow(), fiscal_year: 2025, amount_issued: 100000, remaining: 100000 }
  return mount(TaxStatementGrid, { props: { rows: [r1, r2], total, currency: 'XOF' }, global: { plugins: [i18n] } })
}

describe('TaxStatementGrid', () => {
  it('says which column differs from the total row, and by how much', () => {
    const w = mountGrid({ ...zeroAmounts(), amount_issued: 388000, remaining: 380000 })
    expect(w.find('[data-testid="statement-total-check"]').text()).toContain('differ')
    const gap = w.find('[data-testid="statement-gap-remaining"]').text()
    expect(gap).toContain('8')
    expect(gap).toContain('Remaining to pay')
    expect(w.find('[data-testid="statement-gap-amount_issued"]').exists()).toBe(false)
  })

  it('says the rows add up when they do', () => {
    const w = mountGrid({ ...zeroAmounts(), amount_issued: 388000, remaining: 388000 })
    expect(w.find('[data-testid="statement-total-check"]').text()).toContain('add up')
  })

  it('types an amount in the currency and keeps minor units in the row', async () => {
    const w = mountGrid()
    const input = w.find('[data-testid="statement-penalties-0"]')
    await input.setValue('1 500')
    await input.trigger('change')
    expect(w.props('rows')[0].penalties).toBe(1500)
  })

  it('adds and removes rows', async () => {
    const w = mountGrid()
    await w.find('[data-testid="statement-add-row"]').trigger('click')
    expect(w.emitted('update:rows')![0][0]).toHaveLength(3)
    await w.find('[data-testid="statement-remove-0"]').trigger('click')
    expect((w.emitted('update:rows')![1][0] as unknown[]).length).toBe(1)
  })
})
