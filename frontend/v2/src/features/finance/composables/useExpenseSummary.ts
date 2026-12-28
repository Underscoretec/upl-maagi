import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useFormValues } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/features/auth/store'
import { listOwnerDirectory, ownerKeys } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { listPaymentMethods, paymentKeys } from '@/features/payments/api'
import { formatDate } from '@/lib/format'
import { financeKeys } from '../api'
import { useExpenseNames } from './useExpenseNames'
import { EXPENSE_STEPS } from './useExpenseWizard'
import { AUTO, type CreateExpenseInput } from '../schemas'
import { isOwnerShare } from '../types'
import { listPropertyUnits } from '@/features/properties/api'

/** What the new-expense form holds, in words: one group of rows per step. */
export function useExpenseSummary() {
  const { t, locale } = useI18n()
  const auth = useAuthStore()
  const values = useFormValues<CreateExpenseInput>()
  const names = useExpenseNames()

  // The same requests (and cache) as the fields that chose these.
  const owners = useQuery({
    queryKey: ownerKeys.directory(),
    queryFn: ({ signal }) => listOwnerDirectory(signal),
    staleTime: 5 * 60_000,
    enabled: computed(() => auth.can('owners:read')),
  })
  const methods = useQuery({
    queryKey: paymentKeys.methods,
    queryFn: ({ signal }) => listPaymentMethods(signal),
    staleTime: 5 * 60_000,
  })
  const units = useQuery({
    queryKey: computed(() => financeKeys.units(values.value.property_id ?? '')),
    queryFn: ({ signal }) => listPropertyUnits(values.value.property_id!, signal),
    enabled: computed(() => !!values.value.property_id && auth.can('properties:read')),
  })

  function money(value: string | undefined, currency: string) {
    const amount = Number((value ?? '').replace(',', '.'))
    if (!value || !Number.isFinite(amount)) return ''
    try {
      return new Intl.NumberFormat(locale.value, { style: 'currency', currency }).format(amount)
    } catch {
      return `${value} ${currency}`
    }
  }
  const day = (value?: string) => (value ? formatDate(value, locale.value) : '')

  interface Row {
    id: string
    label: string
    value: string
  }
  /** A row with nothing in it is left out. */
  const row = (id: string, label: string, value?: string): Row[] =>
    value ? [{ id, label: t(label), value }] : []

  const sections = computed(() => {
    const v = values.value
    const bearer = v.bearer_type ?? 'owner'
    const share = isOwnerShare(bearer)
    const owner = (owners.data.value?.items ?? []).find((o) => o.id === v.owner_id)
    const unit = (units.data.value ?? []).find((u) => u.id === v.unit_id)
    const method = (methods.data.value ?? []).find((m) => m.code === v.channel)
    const f = 'finance.create.fields'
    return [
      [
        ...row(
          'category',
          `${f}.category`,
          v.category ? t(`owners.expenses.categories.${v.category}`) : '',
        ),
        ...row('subcategory', `${f}.subcategory`, v.subcategory),
      ],
      [
        ...row('bearer', `${f}.bearerType`, t(`owners.expenses.bearers.${bearer}`)),
        ...row('owner', `${f}.owner`, share && owner ? ownerDisplayName(owner) : ''),
        ...row('lease', `${f}.lease`, bearer === 'renter' ? names[v.lease_id ?? ''] : ''),
        ...row('property', `${f}.property`, bearer === 'renter' ? '' : names[v.property_id ?? '']),
        ...row('unit', `${f}.unit`, bearer === 'renter' ? '' : unit?.unit_number),
      ],
      [
        ...row('description', `${f}.description`, v.description),
        ...row('amount', `${f}.amount`, money(v.amount, v.currency ?? '')),
        ...row('tax', `${f}.tax`, money(v.tax_amount, v.currency ?? '')),
        ...row('incurred', `${f}.incurredDate`, day(v.incurred_date)),
        ...row('due', `${f}.dueDate`, day(v.due_date)),
        ...row('reference', `${f}.reference`, v.reference),
        ...row('vendor', `${f}.vendor`, names[v.vendor_id ?? '']),
        ...row(
          'channel',
          `${f}.channel`,
          method
            ? (locale.value.startsWith('fr') ? method.label_fr : method.label_en) || method.code
            : v.channel,
        ),
        ...row('channelDetail', `${f}.channelDetail`, v.channel_detail),
        ...row('paymentReference', `${f}.paymentReference`, v.payment_reference),
        ...row(
          'recipient',
          `${f}.recipientType`,
          v.recipient_type
            ? [t(`finance.create.recipients.${v.recipient_type}`), v.recipient_name]
                .filter(Boolean)
                .join(' · ')
            : '',
        ),
        ...row(
          'purpose',
          `${f}.purpose`,
          v.purpose && v.purpose !== AUTO ? t(`owners.expenses.purposes.${v.purpose}`) : '',
        ),
        ...row(
          'funding',
          `${f}.fundedBy`,
          share && v.funded_by !== AUTO ? t(`owners.expenses.funding.${v.funded_by}`) : '',
        ),
      ],
    ].map((rows, index) => ({ step: index, id: EXPENSE_STEPS[index]!, rows }))
  })

  return sections
}
