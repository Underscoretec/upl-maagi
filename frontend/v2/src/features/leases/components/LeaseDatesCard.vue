<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { formatDate } from '@/lib/format'
import type { ApiLease } from '../types'

/**
 * The lease's dates: its term, when it was signed, move-in and move-out, and
 * for a terminated lease when and why. A date not reached yet says so.
 */
const props = defineProps<{ lease: ApiLease }>()

const { t, locale } = useI18n()

const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '')

const items = computed(() => {
  const l = props.lease
  const from = new Date(l.start_date).getTime()
  const to = new Date(l.end_date).getTime()
  const DAY = 86_400_000
  const months = Math.round((to - from) / DAY / 30.44)
  const left = Math.ceil((to - Date.now()) / DAY)
  return [
    { id: 'start', value: day(l.start_date) || '—' },
    { id: 'end', value: day(l.end_date) || '—' },
    ...(months > 0
      ? [{ id: 'duration', value: t('leases.detail.dates.months', { n: months }, months) }]
      : []),
    ...(left > 0 && l.status !== 'terminated'
      ? [{ id: 'remaining', value: t('leases.detail.dates.days', { n: left }, left) }]
      : []),
    { id: 'signed', value: day(l.signed_date) || t('leases.detail.dates.notSigned') },
    { id: 'moveIn', value: day(l.move_in_date) || t('leases.detail.dates.notYet') },
    ...(l.move_out_date ? [{ id: 'moveOut', value: day(l.move_out_date) }] : []),
    ...(l.termination_date ? [{ id: 'terminated', value: day(l.termination_date) }] : []),
  ]
})
const reason = computed(() =>
  props.lease.status === 'terminated' ? props.lease.termination_reason?.trim() : '',
)
const conditions = computed(() =>
  (props.lease.lease_terms?.special_conditions ?? []).filter((c) => c?.trim()),
)
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-dates">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.sections.dates') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-5 px-4 sm:px-6">
      <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-3">
        <div v-for="item in items" :key="item.id" class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t(`leases.detail.dates.${item.id}`) }}</dt>
          <dd class="font-medium tabular-nums" :data-testid="`lease-date-${item.id}`">
            {{ item.value }}
          </dd>
        </div>
        <div v-if="reason" class="grid gap-1 sm:col-span-3">
          <dt class="text-muted-foreground">{{ t('leases.detail.dates.reason') }}</dt>
          <dd class="whitespace-pre-line" data-testid="lease-termination-reason">{{ reason }}</dd>
        </div>
      </dl>

      <div v-if="conditions.length > 0" class="grid gap-2" data-testid="lease-conditions">
        <h3 class="text-sm font-medium">{{ t('leases.detail.dates.conditions') }}</h3>
        <ul class="grid list-disc gap-1 pl-5 text-sm">
          <li v-for="(condition, index) in conditions" :key="index">{{ condition }}</li>
        </ul>
      </div>
    </CardContent>
  </Card>
</template>
