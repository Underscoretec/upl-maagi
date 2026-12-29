import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent, h, ref, type Ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getUISchema = vi.fn()
vi.mock('@/services/customizationsApi', () => ({
  customizationsApi: { getUISchema: (n: string) => getUISchema(n) },
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k, locale: { value: 'fr' } }) }))

import { usePartyCategories, resetPartyCategoriesCache } from '../usePartyCategories'

function run(role: 'owner' | 'renter', current?: Ref<string | undefined>) {
  let result!: ReturnType<typeof usePartyCategories>
  const C = defineComponent({
    setup() {
      result = usePartyCategories(role, current)
      return () => h('div')
    },
  })
  mount(C)
  return () => result
}

describe('usePartyCategories', () => {
  beforeEach(() => {
    getUISchema.mockReset()
    resetPartyCategoriesCache()
  })

  it('falls back to the six platform categories when the pack has none', async () => {
    getUISchema.mockResolvedValue({ empty: true, fields: [] })
    const r = run('owner')
    await flushPromises()
    expect(r().options.value.map((o) => o.value)).toEqual([
      'individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization',
    ])
    expect(r().options.value[2].label).toBe('party_categories.company')
  })

  it('uses the pack options and loads once per role', async () => {
    getUISchema.mockResolvedValue({
      empty: false,
      fields: [{
        key: 'category',
        input: 'select',
        options: [
          { value: 'individual', labelKey: 'party_categories.individual' },
          { value: 'company', labelKey: 'party_categories.company' },
        ],
      }],
    })
    const a = run('renter')
    await flushPromises()
    run('renter')
    await flushPromises()
    expect(a().options.value.map((o) => o.value)).toEqual(['individual', 'company'])
    expect(getUISchema).toHaveBeenCalledTimes(1)
    expect(getUISchema).toHaveBeenCalledWith('renter_category')
  })

  it('falls back on error and keeps a legacy current value', async () => {
    getUISchema.mockRejectedValue(new Error('boom'))
    const current = ref<string | undefined>('joint_tenancy')
    const r = run('owner', current)
    await flushPromises()
    const values = r().options.value.map((o) => o.value)
    expect(values).toHaveLength(7)
    expect(values[6]).toBe('joint_tenancy')
  })

  it('shows the pack label in the user language and keeps hidden options off the list', async () => {
    getUISchema.mockResolvedValue({
      empty: false,
      fields: [{
        key: 'category',
        input: 'select',
        options: [
          { value: 'individual', labelKey: 'party_categories.individual', translations: { fr: 'Particulier', en: 'Private individual' } },
          { value: 'joint_tenancy', labelKey: 'party_categories.joint_tenancy', translations: { fr: 'Indivision' }, hidden: true },
        ],
      }],
    })
    const r = run('owner')
    await flushPromises()
    expect(r().options.value).toEqual([{ value: 'individual', label: 'Particulier' }])

    resetPartyCategoriesCache()
    const stored = run('owner', ref<string | undefined>('joint_tenancy'))
    await flushPromises()
    expect(stored().options.value.map((o) => o.label)).toEqual(['Particulier', 'Indivision'])
  })
})
