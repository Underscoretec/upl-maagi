<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import SummaryStrip, { type SummaryItem } from '@/components/SummaryStrip.vue'
import { formatDate, formatMoney } from '@/lib/format'
import { hasCharges } from '../display'
import type { ApiLease } from '../types'

/** Who rents, for how much, until when, and what is still owed before the start. */
const props = defineProps<{ lease: ApiLease }>()

const { t, locale } = useI18n()

const DAY = 86_400_000
const items = computed<SummaryItem[]>(() => {
  const l = props.lease
  const money = (value: { amount: number; currency: string }) => formatMoney(value, locale.value)
  const left = Math.ceil((Date.parse(l.end_date) - Date.now()) / DAY)
  const running = l.status === 'active' && left >= 0
  const first = l.initial_obligation
  return [
    {
      id: 'renter',
      label: t('leases.detail.sections.renter'),
      value: l.renter_name || t('leases.detail.parties.noRenter'),
      hint: l.renter_code || undefined,
      to:
        l.renter_id && l.renter_name
          ? { name: 'agency.renters.detail', params: { locale: locale.value, id: l.renter_id } }
          : undefined,
    },
    {
      id: 'rent',
      label: t('leases.detail.rent.monthlyRent'),
      value: money(l.monthly_rent),
      hint: hasCharges(l)
        ? t('leases.detail.summary.withCharges', { amount: money(l.total_monthly_charges!) })
        : undefined,
    },
    {
      id: 'end',
      label: t('leases.detail.dates.end'),
      value: formatDate(l.end_date, locale.value) || '—',
      hint: running ? t('leases.detail.dates.days', { n: left }, left) : undefined,
      warn: running && left <= 30,
    },
    first && !first.settled
      ? {
          id: 'owed',
          label: t('leases.detail.sections.firstPayment'),
          value: money(first.outstanding),
          hint: t('leases.detail.first.outstanding'),
          warn: true,
        }
      : {
          id: 'deposit',
          label: t('leases.detail.rent.deposit'),
          value: money(l.security_deposit),
          hint: first ? t('leases.detail.first.settled') : undefined,
        },
  ]
})
</script>

<template>
  <SummaryStrip :items="items" />
</template>
