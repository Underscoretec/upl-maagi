import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import frImport from '@/locales/enhanced/fr/import.json'
import TaxOpeningColumns from '../TaxOpeningColumns.vue'
import { TAX_OPENING_FIELDS } from '@/utils/fieldMapping'

describe('TaxOpeningColumns', () => {
  it('lists every template column with its description in the reader\'s language', () => {
    const messages = (frImport as { import?: unknown }).import ? frImport : { import: frImport }
    const i18n = createI18n({ legacy: false, locale: 'fr', messages: { fr: messages } })
    const w = mount(TaxOpeningColumns, { global: { plugins: [i18n] } })
    for (const f of TAX_OPENING_FIELDS) expect(w.find(`[data-testid="tax-opening-column-${f.name}"]`).exists()).toBe(true)
    expect(w.find('[data-testid="tax-opening-column-taxpayer_account"]').text()).toContain('sans espaces')
    expect(w.find('[data-testid="tax-opening-column-fiscal_year"]').text()).toContain('*')
  })
})
