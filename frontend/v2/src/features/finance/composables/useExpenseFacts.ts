import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import { formatDate, formatMoney, type Money } from '@/lib/format'
import type { ApiLeaseListItem } from '@/features/leases/types'
import type { ApiPaymentMethod } from '@/features/payments/types'
import type { ExpenseDetail } from '../types'

export interface Fact {
  id: string
  label: string
  value: string
  /** The value opens this page. */
  to?: RouteLocationRaw
}
export interface ExpenseEvent {
  id: string
  label: string
  date: string
}

interface Names {
  ownerId: string
  ownerName: string
  propertyName: string
  lease: ApiLeaseListItem | null
  methods: ApiPaymentMethod[]
}

/** An expense as its page shows it: its details, and what happened when. */
export function useExpenseFacts(
  expense: MaybeRefOrGetter<ExpenseDetail | null>,
  names: MaybeRefOrGetter<Names>,
) {
  const { t, te, locale } = useI18n()

  /** A value the app does not know is shown as sent. */
  const label = (group: string, value: string) =>
    te(`owners.expenses.${group}.${value}`) ? t(`owners.expenses.${group}.${value}`) : value
  const money = (value: Money) => formatMoney(value, locale.value)
  const day = (value?: string | null) => (value ? formatDate(value, locale.value) || '—' : '—')

  /** A fact with no value is left out. */
  const fact = (id: string, value?: string | null, extra: Partial<Fact> = {}): Fact[] =>
    value ? [{ id, label: t(`finance.detail.fields.${id}`), value, ...extra }] : []

  /** Only what the expense has. */
  const facts = computed<Fact[]>(() => {
    const e = toValue(expense)
    if (!e) return []
    const { ownerId, ownerName, propertyName, lease, methods } = toValue(names)
    const method = methods.find((m) => m.code === e.channel)
    const channel =
      (locale.value.startsWith('fr') ? method?.label_fr : method?.label_en) || e.channel
    return [
      ...fact('owner', ownerName, {
        to: { name: 'agency.owners.detail', params: { id: ownerId } },
      }),
      ...fact('renter', lease?.renter_name, {
        to: { name: 'agency.renters.detail', params: { id: lease?.renter_id ?? '' } },
      }),
      ...fact('lease', lease?.lease_number, {
        to: { name: 'agency.leases.view', params: { id: lease?.id ?? '' } },
      }),
      ...fact('property', e.property_id ? propertyName || t('finance.detail.fields.view') : '', {
        to: { name: 'agency.properties.view', params: { id: e.property_id ?? '' } },
      }),
      ...fact('vendor', e.vendor_name),
      ...fact('recipient', e.recipient_name),
      ...fact('subcategory', e.subcategory),
      ...fact('incurred', day(e.incurred_date)),
      ...fact('due', e.due_date ? day(e.due_date) : ''),
      ...fact('paid', e.paid_date ? day(e.paid_date) : ''),
      ...fact('purpose', e.purpose ? label('purposes', e.purpose) : ''),
      ...fact('funding', e.funded_by ? label('funding', e.funded_by) : ''),
      ...fact('channel', [channel, e.channel_detail].filter(Boolean).join(' · ')),
      ...fact('paymentReference', e.payment_reference),
      ...fact('reference', e.reference),
    ]
  })

  /** Oldest first; only what has a date. */
  const events = computed<ExpenseEvent[]>(() => {
    const e = toValue(expense)
    if (!e) return []
    const event = (id: string, date?: string | null): ExpenseEvent[] =>
      date ? [{ id, label: t(`finance.detail.fields.${id}`), date: day(date) }] : []
    return [
      ...event('created', e.created_at),
      ...event('approved', e.approved_at),
      ...event('rejected', e.rejected_at),
      ...event('paid', e.paid_date),
      ...(e.updated_at !== e.created_at ? event('updated', e.updated_at) : []),
    ]
  })

  return { facts, events, label, money }
}
