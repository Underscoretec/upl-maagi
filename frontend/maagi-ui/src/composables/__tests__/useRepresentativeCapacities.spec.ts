import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

const api = vi.hoisted(() => ({ getUISchema: vi.fn() }))
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: api }))

import { useRepresentativeCapacities, resetRepresentativeCapacitiesCache } from '../useRepresentativeCapacities'

const i18n = createI18n({
  legacy: false,
  locale: 'fr',
  messages: { fr: { representative_capacity: { not_specified: 'Non précisée' } }, en: { representative_capacity: { not_specified: 'Not specified' } } },
})

async function run() {
  let result!: ReturnType<typeof useRepresentativeCapacities>
  mount(
    defineComponent({
      setup() {
        result = useRepresentativeCapacities()
        return () => h('div')
      },
    }),
    { global: { plugins: [i18n] } },
  )
  await flushPromises()
  return result
}

beforeEach(() => {
  resetRepresentativeCapacitiesCache()
  api.getUISchema.mockReset()
})

describe('useRepresentativeCapacities', () => {
  it('lists the pack capacities after Not specified, in the language of the user', async () => {
    api.getUISchema.mockResolvedValue({
      name: 'representative_capacity',
      empty: false,
      fields: [
        {
          key: 'capacity',
          options: [
            { value: 'gerant', translations: { fr: 'Gérant', en: 'Manager (gérant)' }, aliases: ['Gérante'] },
            { value: 'president', translations: { fr: 'Président', en: 'President' } },
          ],
        },
      ],
    })
    const r = await run()
    expect(r.available.value).toBe(true)
    expect(r.options.value.map((o) => [o.value, o.label])).toEqual([
      ['', 'Non précisée'],
      ['gerant', 'Gérant'],
      ['president', 'Président'],
    ])
    expect(r.labelFor('gerant')).toBe('Gérant')
    expect(r.labelFor('unknown')).toBe('')
  })

  it('is not available when the country declares no list, so the field is hidden', async () => {
    api.getUISchema.mockResolvedValue({ name: 'representative_capacity', empty: true, fields: [] })
    const r = await run()
    expect(r.available.value).toBe(false)
  })

  it('is not available when the schema cannot be read', async () => {
    api.getUISchema.mockRejectedValue(new Error('boom'))
    const r = await run()
    expect(r.available.value).toBe(false)
  })
})
