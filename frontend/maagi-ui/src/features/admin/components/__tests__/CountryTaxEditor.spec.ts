import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CountryTaxEditor from '../CountryTaxEditor.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en: {
      admin: {
        config: {
          country: {
            taxEditor: {
              needsReview: 'Needs review',
              needsReviewHint: 'hint',
              paymentSchedule: 'Payment schedule',
              gracePeriodDays: 'Grace period days',
              penaltyRate: 'Penalty rate',
              penaltyRateHint: 'hint',
              maxPenaltyRate: 'Max penalty rate',
              maxPenaltyRateHint: 'hint',
              declarationCycle: 'Declaration cycle',
              declarationDeadline: 'Declaration deadline',
              declarationDeadlineHint: 'hint',
              amendmentPeriodDays: 'Amendment period days',
              taxRatesTitle: 'Tax rates',
              taxRatesHint: 'hint',
              rateKey: 'Property type',
              rateValue: 'Rate',
              addRate: 'Add rate',
              removeRate: 'Remove',
              taxRatesEmpty: 'No rates',
              exemptionTitle: 'Exemption threshold',
              exemptionAmount: 'Amount',
              exemptionCurrency: 'Currency',
              deadlinesTitle: 'Payment deadlines',
              deadlinesHint: 'hint',
              deadlineQuarter: 'Quarter',
              deadlineMonth: 'Month',
              deadlineDay: 'Day',
              deadlineDescription: 'Description',
              addDeadline: 'Add deadline',
              removeDeadline: 'Remove',
              deadlinesEmpty: 'No deadlines',
            },
          },
        },
      },
    },
  },
})

function seededModelValue() {
  return {
    _needs_review: false,
    payment_schedule: 'quarterly',
    grace_period_days: 15,
    penalty_rate: 0.02,
    max_penalty_rate: 0.5,
    declaration_cycle: 'annual',
    declaration_deadline: '03-31',
    amendment_period_days: 30,
    tax_rates: { residential: 0.02, commercial: 0.05 },
    exemption_threshold: { amount: 100000, currency: 'XOF' },
    payment_deadlines: [
      { quarter: 1, month: 3, day: 31, description: 'Q1 Payment' },
    ],
    // Unknown keys this editor doesn't render — must survive a save untouched.
    custom_key: 'should-survive',
    country_code: 'CI',
  }
}

function mountEditor(modelValue: Record<string, unknown>) {
  return mount(CountryTaxEditor, {
    props: { modelValue, 'onUpdate:modelValue': () => {} },
    global: { plugins: [i18n] },
  })
}

describe('CountryTaxEditor', () => {
  it('renders seeded values', () => {
    const w = mountEditor(seededModelValue())
    expect((w.find('[data-testid="cte-needs-review"]').element as HTMLInputElement).checked).toBe(false)
    expect((w.find('[data-testid="cte-payment-schedule"]').element as HTMLInputElement).value).toBe('quarterly')
    expect((w.find('[data-testid="cte-grace-period-days"]').element as HTMLInputElement).value).toBe('15')
    expect((w.find('[data-testid="cte-penalty-rate"]').element as HTMLInputElement).value).toBe('0.02')
    expect((w.find('[data-testid="cte-declaration-deadline"]').element as HTMLInputElement).value).toBe('03-31')
    expect((w.find('[data-testid="cte-exemption-amount"]').element as HTMLInputElement).value).toBe('100000')
    expect((w.find('[data-testid="cte-exemption-currency"]').element as HTMLInputElement).value).toBe('XOF')
    expect((w.find('[data-testid="cte-rate-key-0"]').element as HTMLInputElement).value).toBe('residential')
    expect((w.find('[data-testid="cte-rate-value-0"]').element as HTMLInputElement).value).toBe('0.02')
    expect((w.find('[data-testid="cte-deadline-description-0"]').element as HTMLInputElement).value).toBe('Q1 Payment')
  })

  it('edits a field and emits the full object while preserving unknown keys', async () => {
    const w = mountEditor(seededModelValue())
    await w.find('[data-testid="cte-needs-review"]').setValue(true)

    const emitted = w.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted!.at(-1)![0] as Record<string, unknown>

    expect(last._needs_review).toBe(true)
    // Unknown top-level keys survive untouched.
    expect(last.custom_key).toBe('should-survive')
    expect(last.country_code).toBe('CI')
    // Untouched fields still carried through.
    expect(last.payment_schedule).toBe('quarterly')
    expect(last.tax_rates).toEqual({ residential: 0.02, commercial: 0.05 })
  })

  it('editing a tax-rate row rebuilds the map and preserves unknown keys', async () => {
    const w = mountEditor(seededModelValue())
    await w.find('[data-testid="cte-rate-value-0"]').setValue('0.03')

    const emitted = w.emitted('update:modelValue')!.at(-1)![0] as Record<string, unknown>
    expect(emitted.tax_rates).toEqual({ residential: 0.03, commercial: 0.05 })
    expect(emitted.custom_key).toBe('should-survive')
  })

  it('adds and removes a payment-deadline row', async () => {
    const w = mountEditor(seededModelValue())
    await w.find('[data-testid="cte-deadline-add"]').trigger('click')

    let emitted = w.emitted('update:modelValue')!.at(-1)![0] as Record<string, unknown>
    expect((emitted.payment_deadlines as unknown[]).length).toBe(2)

    await w.find('[data-testid="cte-deadline-remove-1"]').trigger('click')
    emitted = w.emitted('update:modelValue')!.at(-1)![0] as Record<string, unknown>
    expect((emitted.payment_deadlines as unknown[]).length).toBe(1)
    expect(emitted.custom_key).toBe('should-survive')
  })

  it('re-initializes the draft when modelValue identity changes', async () => {
    const w = mountEditor(seededModelValue())
    const next = seededModelValue()
    next.payment_schedule = 'monthly'
    await w.setProps({ modelValue: next })
    expect((w.find('[data-testid="cte-payment-schedule"]').element as HTMLInputElement).value).toBe('monthly')
  })
})
