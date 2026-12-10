/**
 * DestinationKindForm — sends exactly the detail keys the backend reads
 * (financial/domain/payment_destination.go) and reports when the destination
 * can be saved.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import DestinationKindForm from '../DestinationKindForm.vue'
import {
  DESTINATION_FIELDS,
  DESTINATION_KINDS,
  defaultDestinationForm,
  missingDestinationFields,
  type DestinationFormValue,
} from '../destinationKind'

vi.mock('@/composables/usePhoneDefaults', () => ({
  usePhoneDefaults: () => ({
    defaults: { value: { dial_code: '+225', preferred_countries: ['CI'] } },
    ready: Promise.resolve({ dial_code: '+225', preferred_countries: ['CI'] }),
  }),
}))

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })

// Required detail keys per kind, as the backend constructors refuse them (missing_<key>).
const BACKEND_REQUIRED: Record<string, string[]> = {
  bank_transfer: ['bank_name', 'account_number', 'account_name'],
  mobile_money: ['provider', 'phone', 'account_name'],
  cash_pickup: ['pickup_location', 'contact_name'],
  check_to_payee: ['payable_to', 'mailing_address'],
  wire_swift: ['swift_code', 'bank_name', 'account_number', 'account_name'],
  other: ['description'],
}

function mountForm(value: DestinationFormValue, defaultPayeeName = '') {
  return mount(DestinationKindForm, {
    props: { modelValue: value, defaultPayeeName, 'onUpdate:modelValue': () => {} },
    global: { plugins: [i18n] },
  })
}

describe('destination fields', () => {
  it('offers only the kinds the backend accepts', () => {
    expect([...DESTINATION_KINDS].sort()).toEqual(Object.keys(BACKEND_REQUIRED).sort())
  })

  it.each(Object.entries(BACKEND_REQUIRED))('%s requires the keys the backend checks', (kind, keys) => {
    const required = DESTINATION_FIELDS[kind as keyof typeof DESTINATION_FIELDS].filter((f) => f.required).map((f) => f.key)
    expect(required.sort()).toEqual([...keys].sort())
  })

  it('lists the label and each empty required key as missing', () => {
    const form = defaultDestinationForm()
    expect(missingDestinationFields(form)).toEqual(['display_label', 'bank_name', 'account_name', 'account_number'])
  })
})

describe('DestinationKindForm', () => {
  it('renders one input per backend key for the chosen kind', async () => {
    const w = mountForm({ ...defaultDestinationForm(), destinationKind: 'mobile_money', details: { provider: 'wave', phone: '', account_name: '' } })
    await flushPromises()
    for (const key of ['provider', 'phone', 'account_name']) {
      expect(w.find(`[data-testid="destination-field-${key}"]`).exists()).toBe(true)
    }
    expect(w.find('[data-testid="destination-field-phone_number"]').exists()).toBe(false)
  })

  it('starts a new kind from the payee name', async () => {
    const w = mountForm(defaultDestinationForm('Awa Koné'), 'Awa Koné')
    await w.find('[data-testid="destination-kind"]').setValue('check_to_payee')
    const next = w.emitted('update:modelValue')!.at(-1)![0] as DestinationFormValue
    expect(next.destinationKind).toBe('check_to_payee')
    expect(next.details).toEqual({ payable_to: 'Awa Koné', mailing_address: '' })
  })

  it('is valid once the label and required details are filled', async () => {
    const w = mountForm({
      destinationKind: 'bank_transfer',
      displayLabel: 'Main account',
      isPrimary: false,
      details: { bank_name: 'SGCI', account_name: 'Awa Koné', account_number: 'CI008 01234', iban: '', swift_code: '', routing_number: '' },
    })
    await flushPromises()
    expect(w.emitted('update:valid')!.at(-1)![0]).toBe(true)
  })

  it('is not valid while the mobile money number does not fit the country', async () => {
    const w = mountForm({
      destinationKind: 'mobile_money',
      displayLabel: 'Wave',
      isPrimary: false,
      details: { provider: 'wave', phone: '+2250912345678', account_name: 'Awa Koné' },
    })
    await flushPromises()
    expect(w.emitted('update:valid')!.at(-1)![0]).toBe(false)
  })
})
