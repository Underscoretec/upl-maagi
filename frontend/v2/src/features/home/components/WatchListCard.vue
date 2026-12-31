<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQuery } from '@tanstack/vue-query'

import { Badge } from '@/components/ui/badge'
import { listExceptions, payoutKeys, titledName, type ApiException } from '@/features/payouts'
import { formatMoney, formatNumber } from '@/lib/format'
import { daysSince } from '../display'
import DashboardCard from './DashboardCard.vue'
import DashboardError from './DashboardError.vue'
import DashboardRow from './DashboardRow.vue'

/** How many the design shows; the rest are on the payments page. */
const SHOWN = 4

/** "To watch" for finance: what about paying out needs someone, oldest first. */
const { t, te, locale } = useI18n()

const list = useQuery({
  queryKey: payoutKeys.exceptionList('open'),
  queryFn: ({ signal }) => listExceptions(false, signal),
})

const to = { name: 'agency.payouts', query: { tab: 'approvals' } }

function reason(item: ApiException) {
  // A statement line says why it is held; the other kinds say enough by name.
  const why = `payouts.approvals.reason.${item.detail}`
  if (item.kind === 'statement_line' && te(why)) return t(why)
  const kind = `payouts.approvals.kind.${item.kind}`
  return te(kind) ? t(kind) : item.kind
}

const rows = computed(() =>
  (list.data.value?.items ?? []).slice(0, SHOWN).map((item) => {
    const currency = item.currency || list.data.value?.currency || ''
    const days = daysSince(item.since)
    return {
      key: item.key,
      name:
        titledName(t, item.payee_name, item.payee_salutation) ||
        item.reference ||
        t('payouts.approvals.unknownPayee'),
      reason: reason(item),
      waiting:
        days === undefined
          ? ''
          : t('dashboard.watch.waiting', { count: formatNumber(days, locale.value) }, days),
      amount:
        item.amount && currency ? formatMoney({ amount: item.amount, currency }, locale.value) : '',
    }
  }),
)
</script>

<template>
  <DashboardCard
    :title="t('dashboard.watch.title')"
    :to="to"
    :loading="list.isPending.value"
    data-testid="watch-card"
  >
    <DashboardError
      v-if="list.isError.value"
      :class="rows.length && 'mb-2'"
      :error="list.error.value"
      :stale="!!list.data.value"
      :busy="list.isFetching.value"
      @retry="list.refetch()"
    />
    <p v-if="list.data.value && !rows.length" class="text-sm text-muted-foreground">
      {{ t('dashboard.watch.empty') }}
    </p>
    <ul v-if="rows.length" class="grid gap-2">
      <li v-for="row in rows" :key="row.key">
        <DashboardRow :to="to" class="rounded-lg! border px-3! py-2!" data-testid="watch-item">
          <span class="size-2 shrink-0 rounded-full bg-primary" aria-hidden="true" />
          <span class="grid min-w-0 flex-1 gap-1">
            <span class="truncate font-medium" :title="row.name">{{ row.name }}</span>
            <span class="flex flex-wrap gap-1">
              <Badge variant="muted" class="h-auto whitespace-normal">{{ row.reason }}</Badge>
              <Badge v-if="row.waiting" variant="muted">{{ row.waiting }}</Badge>
            </span>
          </span>
          <span v-if="row.amount" class="shrink-0 text-sm font-semibold tabular-nums">
            {{ row.amount }}
          </span>
        </DashboardRow>
      </li>
    </ul>
  </DashboardCard>
</template>
