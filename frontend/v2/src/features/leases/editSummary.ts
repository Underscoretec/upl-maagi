import type { Composer } from 'vue-i18n'

import { formatDate, formatMoney } from '@/lib/format'
import { toMinor, type LeaseFormValues } from './create/schema'
import { leaseEnumLabel } from './display'

export type EditGroup = 'basics' | 'terms' | 'fees'
export const EDIT_GROUPS: readonly EditGroup[] = ['basics', 'terms', 'fees']

/** Every value of the form in words, by the step that holds it. */
export function readLease(
  v: LeaseFormValues,
  currency: string,
  t: Composer['t'],
  te: Composer['te'],
  locale: string,
) {
  const agency = t('leases.form.extra.default')
  const yesNo = (on: boolean) => t(on ? 'common.yes' : 'common.no')
  const money = (text: string) =>
    text.trim() ? formatMoney({ amount: toMinor(text, currency), currency: currency }, locale) : '—'
  const day = (d: string) => (d ? formatDate(d, locale) : '—')
  const fees = [
    ...v.recurring_fees.map((f) => `${f.name}: ${money(f.amount)}`),
    ...v.one_time_fees.map((f) => `${f.name}: ${money(f.amount)}`),
  ]
  const label = (key: string) => t(key, { currency: currency })
  return {
    basics: [
      [label('leases.form.startDate'), day(v.start_date)],
      [label('leases.form.endDate'), day(v.end_date)],
      [label('leases.form.leaseType'), t(`leases.form.leaseTypes.${v.lease_type}`)],
      [label('leases.form.monthlyRent'), money(v.monthly_rent)],
      [label('leases.form.charges.label'), money(v.monthly_charges)],
      [label('leases.form.depositMonths'), v.deposit_months],
      [label('leases.form.prepaidMonths'), v.prepaid_months],
      [
        label('leases.form.custody'),
        v.deposit_custody === 'default' ? agency : t(`leases.custody.${v.deposit_custody}`),
      ],
    ],
    terms: [
      [
        label('leases.form.extra.frequency'),
        v.payment_frequency === 'default'
          ? agency
          : leaseEnumLabel(t, te, 'frequencies', v.payment_frequency),
      ],
      [
        label('leases.form.extra.basis'),
        v.billing_basis === 'default' ? agency : t(`leases.form.extra.bases.${v.billing_basis}`),
      ],
      [label('leases.form.extra.dueDay'), v.due_day || agency],
      [label('leases.form.extra.grace'), v.grace_days || agency],
      [
        label('leases.form.more.notice'),
        v.notice_days ? t('leases.form.more.days', { n: v.notice_days }) : agency,
      ],
      [label('leases.form.more.rent_increase'), v.rent_increase || '—'],
      [label('leases.form.more.late_fee_amount'), money(v.late_fee_amount)],
      [
        label('leases.form.more.utilities'),
        v.utilities.map((u) => t(`leases.form.more.utilityNames.${u}`)).join(', ') || '—',
      ],
      [label('leases.form.more.auto_renewal'), yesNo(v.auto_renewal)],
      [label('leases.form.more.pets_allowed'), yesNo(v.pets_allowed)],
      [label('leases.form.more.sublet_allowed'), yesNo(v.sublet_allowed)],
      [label('leases.form.more.parking_spaces'), v.parking_spaces || '—'],
      [label('leases.form.more.storage'), yesNo(v.storage)],
      [label('leases.form.extra.conditions'), v.special_conditions || '—'],
    ],
    fees: [[t('leases.form.sections.fees'), fees.join(' · ') || '—']],
  } as Record<EditGroup, [string, string][]>
}
