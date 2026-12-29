import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

const getUISchema = vi.fn()
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: { getUISchema: (n: string) => getUISchema(n) } }))

import { resetTaxNumberFieldCache, useTaxNumberField } from '../useTaxNumberField'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { tax_number: { label: 'Tax number' }, pack: { label: 'Pack label', hint: 'Pack hint' } } },
})

function setup() {
  let api!: ReturnType<typeof useTaxNumberField>
  mount(
    defineComponent({
      setup() {
        api = useTaxNumberField()
        return () => null
      },
    }),
    { global: { plugins: [i18n] } },
  )
  return api
}

describe('useTaxNumberField', () => {
  beforeEach(() => {
    resetTaxNumberFieldCache()
    getUISchema.mockReset()
  })

  it('takes label, hint and pattern from the pack schema', async () => {
    getUISchema.mockResolvedValue({
      fields: [{ key: 'tax_number', labelKey: 'pack.label', hintKey: 'pack.hint', validation: { pattern: '^[0-9]{7} ?[A-Z]$' } }],
    })
    const f = setup()
    await flushPromises()
    expect(f.label.value).toBe('Pack label')
    expect(f.hint.value).toBe('Pack hint')
    expect(f.isValid('1234567A')).toBe(true)
    expect(f.isValid(' 1234567 a ')).toBe(true)
    expect(f.isValid('123')).toBe(false)
    expect(f.isValid('')).toBe(true)
  })

  it('falls back to a generic label and no pattern', async () => {
    getUISchema.mockResolvedValue({ fields: [], empty: true })
    const f = setup()
    await flushPromises()
    expect(f.label.value).toBe('Tax number')
    expect(f.hint.value).toBe('')
    expect(f.isValid('anything')).toBe(true)
  })

  it('loads the schema once', async () => {
    getUISchema.mockResolvedValue({ fields: [] })
    setup()
    await flushPromises()
    setup()
    await flushPromises()
    expect(getUISchema).toHaveBeenCalledTimes(1)
  })
})
