import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/country_forms.json'
import { chooseSelectOption } from '@/test-utils/selectMenu'

const api = vi.hoisted(() => ({ getUISchema: vi.fn(), getPhoneDefaults: vi.fn(), getPublicPhoneDefaults: vi.fn() }))
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: api }))

import PostalAddressInput from '../PostalAddressInput.vue'
import { resetPostalAddressSchemaCache } from '@/composables/usePostalAddressSchema'
import { resetPhoneDefaultsCache } from '@/composables/usePhoneDefaults'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { country_forms: en } } })

const schema = {
  name: 'postal_address',
  empty: false,
  format: '{line1}\n{line2}\n{postal_code} {locality}\n{region}',
  formatBy: 'kind',
  formats: {
    po_box: '{line2}\n{line1} {postal_code} {locality}\n{region}',
    street: '{line1}\n{line2}\n{postal_code} {locality}\n{region}',
  },
  parties: ['owner', 'renter_organization'],
  fields: [
    {
      key: 'kind',
      input: 'select',
      required: true,
      labelKey: 'country_forms.postal_address.kind',
      options: [
        { value: 'po_box', translations: { en: 'PO box', fr: 'Boîte postale' } },
        { value: 'street', translations: { en: 'Street address', fr: 'Adresse physique' } },
      ],
    },
    { key: 'line1', input: 'text', required: true, labelKey: 'country_forms.postal_address.line1', validation: { maxLength: 120 } },
    { key: 'line2', input: 'text', required: false, labelKey: 'country_forms.postal_address.line2' },
    { key: 'locality', input: 'text', required: true, labelKey: 'country_forms.postal_address.locality' },
    { key: 'region', input: 'text', required: false, labelKey: 'country_forms.postal_address.region', appliesWhen: { abroad: true } },
    { key: 'postal_code', input: 'text', required: false, labelKey: 'country_forms.postal_address.postal_code', appliesWhen: { abroad: true } },
    { key: 'country', input: 'country', required: false, labelKey: 'country_forms.postal_address.country' },
  ],
}

let wrapper: VueWrapper | undefined
afterEach(() => {
  wrapper?.unmount()
  document.body.innerHTML = ''
})

async function mountInput(modelValue: unknown = null, props: Record<string, unknown> = {}) {
  wrapper = mount(PostalAddressInput, { props: { modelValue: modelValue as never, ...props }, global: { plugins: [i18n] }, attachTo: document.body })
  await flushPromises()
  return wrapper
}
const last = (w: VueWrapper) => w.emitted('update:modelValue')!.at(-1)![0]

beforeEach(() => {
  resetPostalAddressSchemaCache()
  resetPhoneDefaultsCache()
  vi.clearAllMocks()
  api.getUISchema.mockResolvedValue(schema)
  api.getPhoneDefaults.mockResolvedValue({ dial_code: '+225', country: 'CI', preferred_countries: [] })
})

describe('PostalAddressInput', () => {
  it('renders nothing when the country has no postal address', async () => {
    api.getUISchema.mockResolvedValue({ name: 'postal_address', empty: true, fields: [] })
    const w = await mountInput()
    expect(w.find('[data-testid="postal-address-input"]').exists()).toBe(false)
  })

  it('offers the PO box and street toggle from the pack and defaults to the first', async () => {
    const w = await mountInput()
    const box = w.get('[data-testid="postal-address-kind-po_box"]')
    expect(box.text()).toBe('PO box')
    expect(box.attributes('aria-checked')).toBe('true')
    expect(w.get('[data-testid="postal-address-kind-street"]').attributes('aria-checked')).toBe('false')
    expect(w.get('[data-testid="postal-address-line1"]').text()).toContain('01 BP 2456')
  })

  it('emits a PO box with the kind, the parts and the printed line, without a country for the agency country', async () => {
    const w = await mountInput()
    await w.get('[data-testid="postal-address-line1"] input').setValue('01 BP 2456')
    await w.get('[data-testid="postal-address-locality"] input').setValue('Abidjan 01')
    expect(last(w)).toEqual({ fields: { kind: 'po_box', line1: '01 BP 2456', locality: 'Abidjan 01' }, line: '01 BP 2456 Abidjan 01' })
  })

  it('prints line 2 first for a PO box and last for a street address', async () => {
    const w = await mountInput()
    await w.get('[data-testid="postal-address-line1"] input').setValue('01 BP 2456')
    await w.setProps({ modelValue: last(w) as never })
    await w.get('[data-testid="postal-address-line2"] input').setValue('c/o Koné')
    await w.setProps({ modelValue: last(w) as never })
    expect((last(w) as { line: string }).line).toBe('c/o Koné\n01 BP 2456')
    await w.get('[data-testid="postal-address-locality"] input').setValue('Abidjan 01')
    await w.setProps({ modelValue: last(w) as never })
    await w.get('[data-testid="postal-address-kind-street"]').trigger('click')
    expect((last(w) as { fields: Record<string, string>; line: string }).fields.kind).toBe('street')
    expect((last(w) as { line: string }).line).toBe('01 BP 2456\nc/o Koné\nAbidjan 01')
  })

  it('shows the region and postal code only for a country other than the agency country', async () => {
    const w = await mountInput({ fields: { kind: 'street', line1: '12 rue des Jardins', locality: 'Paris' }, line: '' })
    expect(w.find('[data-testid="postal-address-region"]').exists()).toBe(false)
    expect(w.find('[data-testid="postal-address-postal_code"]').exists()).toBe(false)
    await chooseSelectOption('postal-address-country', 'FR')
    expect(w.find('[data-testid="postal-address-region"]').exists()).toBe(true)
    await w.get('[data-testid="postal-address-postal_code"] input').setValue('75001')
    const out = last(w) as { fields: Record<string, string>; line: string }
    expect(out.fields).toMatchObject({ country: 'FR', postal_code: '75001', locality: 'Paris' })
    expect(out.line).toBe('12 rue des Jardins\n75001 Paris')
  })

  it('drops the country and the abroad parts when the country is the agency country again', async () => {
    const w = await mountInput({ fields: { kind: 'street', line1: 'x', locality: 'Paris', country: 'FR', postal_code: '75001' }, line: '' })
    await chooseSelectOption('postal-address-country', 'CI')
    const out = last(w) as { fields: Record<string, string> }
    expect(out.fields.country).toBeUndefined()
    expect(out.fields.postal_code).toBeUndefined()
  })

  it('asks for line 1 and the locality only once something is filled in', async () => {
    const empty = await mountInput()
    expect(empty.text()).not.toContain('Required')
    empty.unmount()
    const partial = await mountInput({ fields: { kind: 'po_box', line2: 'c/o' }, line: '' })
    expect(partial.get('[data-testid="postal-address-line1"]').text()).toContain('Required')
    expect(partial.get('[data-testid="postal-address-locality"]').text()).toContain('Required')
  })

  it('emits null when the parts are emptied', async () => {
    const w = await mountInput({ fields: { kind: 'po_box', line1: '1' }, line: '' })
    await w.get('[data-testid="postal-address-line1"] input').setValue('')
    expect(last(w)).toBeNull()
  })

  it('hides and clears the fields when the address is provided later', async () => {
    const w = await mountInput({ fields: { kind: 'po_box', line1: '01 BP 1', locality: 'Abidjan' }, line: '' }, { deferrable: true })
    await w.get('[data-testid="postal-address-later"]').setValue(true)
    expect(last(w)).toBeNull()
    expect(w.emitted('update:deferred')!.at(-1)![0]).toBe(true)
    await w.setProps({ modelValue: null, deferred: true })
    expect(w.find('[data-testid="postal-address-line1"]').exists()).toBe(false)
  })
})
