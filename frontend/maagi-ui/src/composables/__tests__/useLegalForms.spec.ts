import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent, h, ref, type Ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getUISchema = vi.fn()
vi.mock('@/services/customizationsApi', () => ({
  customizationsApi: { getUISchema: (n: string) => getUISchema(n) },
}))
const known = new Set([
  'country_forms.business.legal_forms.sarl',
  'country_forms.business.legal_forms.sci',
  'country_forms.business.legal_forms.gie',
])
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k: string) => `T:${k}`, te: (k: string) => known.has(k), locale: { value: 'fr' } }),
}))

import { useLegalForms, resetLegalFormsCache } from '../useLegalForms'

function run(current?: Ref<string | undefined>) {
  let result!: ReturnType<typeof useLegalForms>
  mount(
    defineComponent({
      setup() {
        result = useLegalForms(current)
        return () => h('div')
      },
    }),
  )
  return () => result
}

const schema = {
  empty: false,
  fields: [
    {
      key: 'legal_form',
      options: [
        { value: 'entreprise_individuelle', labelKey: 'country_forms.business.legal_forms.entreprise_individuelle' },
        { value: 'sarl', labelKey: 'country_forms.business.legal_forms.sarl' },
        { value: 'sci', labelKey: 'country_forms.business.legal_forms.sci' },
      ],
    },
  ],
}

describe('useLegalForms', () => {
  beforeEach(() => {
    getUISchema.mockReset()
    resetLegalFormsCache()
  })

  it('lists the pack legal forms without the sole proprietorship', async () => {
    getUISchema.mockResolvedValue(schema)
    const r = run()
    await flushPromises()
    expect(r().options.value.map((o) => o.value)).toEqual(['sarl', 'sci'])
    expect(r().options.value[0].label).toBe('T:country_forms.business.legal_forms.sarl')
  })

  it('loads once for several consumers', async () => {
    getUISchema.mockResolvedValue(schema)
    run()
    run()
    await flushPromises()
    expect(getUISchema).toHaveBeenCalledTimes(1)
  })

  it('offers nothing when the schema is empty or fails', async () => {
    getUISchema.mockResolvedValue({ empty: true, fields: [] })
    const a = run()
    await flushPromises()
    expect(a().options.value).toEqual([])
    resetLegalFormsCache()
    getUISchema.mockRejectedValue(new Error('x'))
    const b = run()
    await flushPromises()
    expect(b().options.value).toEqual([])
  })

  it('keeps a stored code selectable only when it has a label', async () => {
    getUISchema.mockResolvedValue(schema)
    const cur = ref<string | undefined>('gie')
    const r = run(cur)
    await flushPromises()
    expect(r().options.value.map((o) => o.value)).toEqual(['sarl', 'sci', 'gie'])
    cur.value = 'mystery'
    expect(r().options.value.map((o) => o.value)).toEqual(['sarl', 'sci'])
  })

  it('labelFor never returns a raw code', async () => {
    getUISchema.mockResolvedValue(schema)
    const r = run()
    await flushPromises()
    expect(r().labelFor('sci')).toBe('T:country_forms.business.legal_forms.sci')
    expect(r().labelFor('gie')).toBe('T:country_forms.business.legal_forms.gie')
    expect(r().labelFor('mystery')).toBe('')
    expect(r().labelFor(null)).toBe('')
  })
})
