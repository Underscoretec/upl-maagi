import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CountryDefaultsEditor from '../CountryDefaultsEditor.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en: {
      admin: {
        config: {
          country: {
            defaultsEditor: {
              paymentProfileTitle: 'Payment profile',
              basis: 'Billing basis',
              basisAdvance: 'Advance',
              basisArrears: 'Arrears',
              frequency: 'Billing frequency',
              frequencyMonthly: 'Monthly',
              frequencyBimonthly: 'Bimonthly',
              frequencyQuarterly: 'Quarterly',
              frequencyQuadrimonthly: 'Quadrimonthly',
              frequencySemiAnnually: 'Semi-annually',
              frequencyAnnually: 'Annually',
              dueDay: 'Due day',
              dueDayHint: 'hint',
              dueDayOverflow: 'Overflow',
              dueDayOverflowClamp: 'Clamp',
              dueDayOverflowNextMonth: 'Next month',
              graceDays: 'Grace days',
              graceDaysHint: 'hint',
              leadTimeDays: 'Lead time days',
              leadTimeDaysHint: 'hint',
              firstPaymentTitle: 'First payment',
              depositMonths: 'Deposit months',
              prepaidRentMonths: 'Prepaid rent months',
              prepaidRentMonthsHint: 'hint',
              feeCodes: 'Fee codes',
              feeCodesEmpty: 'empty',
              scalarsTitle: 'Country settings',
              currency: 'Currency',
              currencyHint: 'hint',
              dialCode: 'Dial code',
              dialCodeHint: 'hint',
              invoiceTaxLine: 'Invoice tax line',
              invoiceTaxLineAuto: 'Auto',
              invoiceTaxLineHidden: 'Hidden',
              invoiceTaxLineAlways: 'Always',
              feeCatalogTitle: 'Fee catalog',
              feeCatalogHint: 'hint',
              feeCode: 'Code',
              feeLabelFr: 'Label FR',
              feeLabelEn: 'Label EN',
              feeKind: 'Kind',
              feeKindFixed: 'Fixed',
              feeKindPercentOfMonthlyRent: 'Percent of monthly rent',
              feeKindPercentOfBase: 'Percent of base',
              feeKindFixedPerUnit: 'Fixed per unit',
              feeKindOperatorInput: 'Operator input',
              feeAmount: 'Amount',
              feeAmountHint: 'hint',
              feeBase: 'Base',
              feeBaseNone: '(none)',
              feeBaseMonthlyRent: 'Monthly rent',
              feeBaseMonthlyRentTimesLeaseMonths: 'Monthly rent x lease months',
              feeBaseInvoiceTotal: 'Invoice total',
              addFee: 'Add fee',
              removeFee: 'Remove',
              feeCatalogEmpty: 'No fees',
              paymentMethodsTitle: 'Payment methods',
              paymentMethodsHint: 'hint',
              pmCode: 'Code',
              pmLabelEn: 'Label EN',
              pmLabelFr: 'Label FR',
              pmSortOrder: 'Sort order',
              addPaymentMethod: 'Add payment method',
              removePaymentMethod: 'Remove',
              paymentMethodsEmpty: 'No payment methods',
            },
          },
        },
      },
    },
  },
})

function seededModelValue() {
  return {
    payment_profile: {
      basis: 'advance',
      frequency: 'monthly',
      due_day: 5,
      due_day_overflow: 'clamp',
      grace_days: 3,
      first_payment: {
        deposit_months: 2,
        fee_codes: ['agency_fee'],
      },
    },
    currency: 'XOF',
    default_dial_code: '+225',
    invoice_tax_line: 'auto',
    fee_catalog: [
      {
        code: 'agency_fee',
        translations: { fr: 'Frais agence', en: 'Agency fee' },
        default_kind: 'fixed',
        default_amount: '50000',
        currency: 'XOF',
        commission_eligible: true,
      },
    ],
    payment_methods: [
      { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 1 },
    ],
    // Unknown sibling keys this editor does not render — must survive a save untouched.
    charge_schedule: [{ month: 1, label: 'January' }],
    move_inspection_template: { sections: ['kitchen'] },
    renter_document_culture: { require_id: true },
  }
}

function mountEditor(modelValue: Record<string, unknown>) {
  return mount(CountryDefaultsEditor, {
    props: { modelValue, 'onUpdate:modelValue': () => {} },
    global: { plugins: [i18n] },
  })
}

describe('CountryDefaultsEditor', () => {
  it('renders seeded values', () => {
    const w = mountEditor(seededModelValue())
    expect((w.find('[data-testid="cde-basis"]').element as HTMLSelectElement).value).toBe('advance')
    expect((w.find('[data-testid="cde-due-day"]').element as HTMLInputElement).value).toBe('5')
    expect((w.find('[data-testid="cde-grace-days"]').element as HTMLInputElement).value).toBe('3')
    expect((w.find('[data-testid="cde-currency"]').element as HTMLInputElement).value).toBe('XOF')
    expect((w.find('[data-testid="cde-dial-code"]').element as HTMLInputElement).value).toBe('+225')
    expect((w.find('[data-testid="cde-fee-code-input-0"]').element as HTMLInputElement).value).toBe('agency_fee')
    expect((w.find('[data-testid="cde-fee-label-fr-0"]').element as HTMLInputElement).value).toBe('Frais agence')
    expect((w.find('[data-testid="cde-fee-label-en-0"]').element as HTMLInputElement).value).toBe('Agency fee')
    expect((w.find('[data-testid="cde-pm-code-0"]').element as HTMLInputElement).value).toBe('cash')
    // the fee_codes checkbox for the one catalog entry is checked (fee_codes includes it)
    expect((w.find('[data-testid="cde-fee-code-agency_fee"]').element as HTMLInputElement).checked).toBe(true)
  })

  it('edits a field and emits the full object while preserving unknown keys', async () => {
    const w = mountEditor(seededModelValue())
    const basisSelect = w.find('[data-testid="cde-basis"]')
    await basisSelect.setValue('arrears')

    const emitted = w.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted!.at(-1)![0] as Record<string, unknown>

    expect((last.payment_profile as Record<string, unknown>).basis).toBe('arrears')
    // Unmodified payment_profile fields survive.
    expect((last.payment_profile as Record<string, unknown>).due_day).toBe(5)
    // Unknown top-level sibling keys survive untouched.
    expect(last.charge_schedule).toEqual([{ month: 1, label: 'January' }])
    expect(last.move_inspection_template).toEqual({ sections: ['kitchen'] })
    expect(last.renter_document_culture).toEqual({ require_id: true })
  })

  it('editing a fee-catalog cell preserves the row extra keys and emits the full object', async () => {
    const w = mountEditor(seededModelValue())
    const amountInput = w.find('[data-testid="cde-fee-amount-0"]')
    await amountInput.setValue('75000')

    const emitted = w.emitted('update:modelValue')!.at(-1)![0] as Record<string, unknown>
    const fees = emitted.fee_catalog as Record<string, unknown>[]
    expect(fees[0].default_amount).toBe('75000')
    // Extra per-fee keys not rendered by this editor are preserved.
    expect(fees[0].commission_eligible).toBe(true)
    expect(fees[0].currency).toBe('XOF')
    // Sibling unknown top-level keys still survive.
    expect(emitted.charge_schedule).toEqual([{ month: 1, label: 'January' }])
  })

  it('omits grace_days from the emitted payment_profile when cleared (inherit)', async () => {
    const w = mountEditor(seededModelValue())
    await w.find('[data-testid="cde-grace-days"]').setValue('')

    const emitted = w.emitted('update:modelValue')!.at(-1)![0] as Record<string, unknown>
    const pp = emitted.payment_profile as Record<string, unknown>
    expect('grace_days' in pp).toBe(false)
  })

  it('re-initializes the draft when modelValue identity changes', async () => {
    const w = mountEditor(seededModelValue())
    const next = seededModelValue()
    next.currency = 'GHS'
    await w.setProps({ modelValue: next })
    expect((w.find('[data-testid="cde-currency"]').element as HTMLInputElement).value).toBe('GHS')
  })
})
