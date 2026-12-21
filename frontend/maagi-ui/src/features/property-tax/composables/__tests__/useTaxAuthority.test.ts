import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

const getTaxAuthority = vi.fn()
vi.mock('@/services/propertyTaxApi', () => ({ default: { getTaxAuthority: () => getTaxAuthority() } }))

import { resetTaxAuthority, useTaxAuthority } from '../useTaxAuthority'

const ci = {
  country_code: 'CI',
  name: { en: 'General Tax Directorate', fr: 'Direction Générale des Impôts' },
  short_name: { en: 'DGI', fr: 'DGI' },
  identifier_label: { en: 'Taxpayer account number (NCC)', fr: 'Numéro de compte contribuable (NCC)' },
  identifier_example: '1234567A',
  tax_centres: [{ code: 'abidjan_plateau', name: 'Abidjan Plateau' }],
  accounting_posts: []
}

function probe(locale: string) {
  let api: ReturnType<typeof useTaxAuthority> | undefined
  const C = defineComponent({
    setup() {
      api = useTaxAuthority()
      return () => h('span', api!.identifierLabel.value)
    }
  })
  const w = mount(C, { global: { plugins: [createI18n({ legacy: false, locale, messages: {} })] } })
  return { w, api: () => api! }
}

describe('useTaxAuthority', () => {
  beforeEach(() => {
    resetTaxAuthority()
    getTaxAuthority.mockReset()
  })

  it("labels the identifier in the user's language and lists the pack's tax centres", async () => {
    getTaxAuthority.mockResolvedValue(ci)
    const { w, api } = probe('fr')
    await flushPromises()
    expect(w.text()).toBe('Numéro de compte contribuable (NCC)')
    expect(api().shortName.value).toBe('DGI')
    expect(api().taxCentres.value.map((c) => c.name)).toEqual(['Abidjan Plateau'])
  })

  it('loads the authority once per session', async () => {
    getTaxAuthority.mockResolvedValue(ci)
    probe('en')
    probe('en')
    await flushPromises()
    expect(getTaxAuthority).toHaveBeenCalledTimes(1)
  })

  it('shows nothing when the country has no authority, and tries again later', async () => {
    getTaxAuthority.mockRejectedValue({ code: 'tax.authority.not_found' })
    const { w, api } = probe('en')
    await flushPromises()
    expect(w.text()).toBe('')
    expect(api().taxCentres.value).toEqual([])
    getTaxAuthority.mockResolvedValue(ci)
    const again = probe('en')
    await flushPromises()
    expect(again.w.text()).toBe('Taxpayer account number (NCC)')
  })
})
