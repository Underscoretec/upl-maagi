<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge, type BadgeVariants } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import TabDataState from '@/features/properties/detail/components/TabDataState.vue'
import type { ApiLease } from '@/features/properties/detail/api'
import LeaseContractLink from '@/features/properties/detail/components/LeaseContractLink.vue'
import { leaseDeposit, leasePaymentTerms } from '@/features/properties/detail/lease'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { engagementKeys, listEngagementLeases } from '../api'

/**
 * The leases signed under a rental engagement (GET /leases?engagement_id=):
 * the first page, and how many more there are. Shown as text only.
 */
const props = defineProps<{ engagementId: string }>()

const { t, te, locale } = useI18n()

const query = useQuery({
  queryKey: computed(() => engagementKeys.leases(props.engagementId)),
  queryFn: ({ signal }) => listEngagementLeases(props.engagementId, signal),
})
const leases = computed(() => query.data.value?.items ?? [])
const more = computed(() => Math.max(0, (query.data.value?.total ?? 0) - leases.value.length))

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  pending: 'warning',
  draft: 'muted',
  expired: 'muted',
  terminated: 'destructive',
  cancelled: 'muted',
  renewed: 'info',
}
const statusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'
const statusLabel = (status: string) =>
  te(`engagements.leases.statuses.${status}`) ? t(`engagements.leases.statuses.${status}`) : status

const date = (value?: string | null) => (value ? formatDate(value, locale.value) : '—')

/** "Rent due on day 1 · 5 days' grace · 2% late fee", only what the lease sets. */
function terms(lease: ApiLease): string {
  const { day, grace, lateFee } = leasePaymentTerms(lease)
  return [
    day !== null ? t('properties.detail.lease.dueDay', { day }) : '',
    grace !== null ? t('properties.detail.lease.grace', { n: grace }, grace) : '',
    lateFee !== null
      ? t('properties.detail.lease.lateFee', { rate: formatNumber(lateFee, locale.value) })
      : '',
  ]
    .filter(Boolean)
    .join(' · ')
}

/** The list query fills renter_name; the renter's own names otherwise. */
function renterName(lease: ApiLease): string {
  const r = lease.renter
  const person = [r?.first_name, r?.last_name].filter(Boolean).join(' ').trim()
  return (
    lease.renter_name?.trim() || r?.full_name?.trim() || person || r?.company_name?.trim() || '—'
  )
}
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="engagement-leases">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('engagements.leases.title') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 sm:px-6">
      <div v-if="leases.length > 0" class="overflow-x-auto rounded-xl border dark:border-input">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('engagements.leases.lease') }}</TableHead>
              <TableHead>{{ t('engagements.leases.renter') }}</TableHead>
              <TableHead class="text-right">{{ t('engagements.leases.rent') }}</TableHead>
              <TableHead>{{ t('engagements.leases.period') }}</TableHead>
              <TableHead>{{ t('properties.detail.lease.contractColumn') }}</TableHead>
              <TableHead>{{ t('engagements.leases.status') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="lease in leases" :key="lease.id" data-testid="engagement-lease-row">
              <TableCell class="font-mono text-xs">
                <RouterLink
                  :to="{ name: 'agency.leases.view', params: { id: lease.id } }"
                  class="rounded-sm underline underline-offset-4 hover:text-primary focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                  data-testid="lease-link"
                >
                  {{ lease.lease_number }}
                </RouterLink>
              </TableCell>
              <TableCell>{{ renterName(lease) }}</TableCell>
              <TableCell class="text-right tabular-nums">
                {{ lease.monthly_rent ? formatMoney(lease.monthly_rent, locale) : '—' }}
                <span
                  v-if="leaseDeposit(lease)"
                  class="block text-xs text-muted-foreground"
                  data-testid="lease-deposit"
                >
                  {{
                    t('properties.detail.lease.depositOf', {
                      amount: formatMoney(leaseDeposit(lease)!, locale),
                    })
                  }}
                </span>
              </TableCell>
              <TableCell class="whitespace-nowrap">
                {{ date(lease.start_date) }} – {{ date(lease.end_date) }}
                <span
                  v-if="terms(lease)"
                  class="block max-w-44 text-xs whitespace-normal text-muted-foreground"
                  data-testid="lease-terms"
                >
                  {{ terms(lease) }}
                </span>
              </TableCell>
              <TableCell class="whitespace-nowrap"><LeaseContractLink :lease="lease" /></TableCell>
              <TableCell>
                <Badge :variant="statusVariant(lease.status)">{{
                  statusLabel(lease.status)
                }}</Badge>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <TabDataState
        v-else
        :state="query.isError.value ? 'error' : query.isPending.value ? 'pending' : 'empty'"
        empty-key="engagements.leases.empty"
        error-key="engagements.leases.error"
        :retrying="query.isFetching.value"
        @retry="query.refetch()"
      />
      <p v-if="more > 0" class="text-sm text-muted-foreground" data-testid="engagement-leases-more">
        {{ t('engagements.leases.more', { n: formatNumber(more, locale) }, more) }}
      </p>
    </CardContent>
  </Card>
</template>
