<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge, type BadgeVariants } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { listPropertyLeases, propertyDetailKeys, type ApiEngagement, type ApiLease } from '../api'
import { leaseDeposit, leasePaymentTerms } from '../lease'
import LeaseContractLink from './LeaseContractLink.vue'
import TabDataState from './TabDataState.vue'

/**
 * The property's engagements (loaded by the page, shared with the banner) and
 * its leases (GET /leases?property_id=, the first TAB_PAGE_SIZE).
 */
const props = defineProps<{
  propertyId: string
  engagements?: ApiEngagement[]
  engagementsPending: boolean
  engagementsError: boolean
  engagementsRetrying: boolean
}>()
const emit = defineEmits<{ retryEngagements: [] }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()

const leasesQuery = useQuery({
  queryKey: computed(() => propertyDetailKeys.leases(props.propertyId)),
  queryFn: ({ signal }) => listPropertyLeases(props.propertyId, signal),
})
const leases = computed(() => leasesQuery.data.value?.items ?? [])

const label = (key: string, value: string) => (te(`${key}.${value}`) ? t(`${key}.${value}`) : value)

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  draft: 'muted',
  pending: 'warning',
  paused: 'warning',
  expired: 'muted',
  terminated: 'destructive',
  cancelled: 'muted',
  closed: 'muted',
  renewed: 'info',
}
const statusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'

const date = (value?: string | null) => (value ? formatDate(value, locale.value) : '—')
/** "Dec 22, 2026 – Open-ended": a missing end means no end date, not unknown. */
const period = (start?: string | null, end?: string | null) => {
  if (!start && !end) return '—'
  const from = start ? date(start) : t('engagements.period.noStart')
  const to = end ? date(end) : t('engagements.period.openEnded')
  return `${from} – ${to}`
}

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

/** The list sends `renter_name`; a single lease may carry the renter's own names. */
function renterName(lease: ApiLease): string {
  const r = lease.renter
  const person = [r?.first_name, r?.last_name].filter(Boolean).join(' ').trim()
  return (
    lease.renter_name?.trim() || r?.full_name?.trim() || person || r?.company_name?.trim() || '—'
  )
}
</script>

<template>
  <div class="grid gap-8" data-testid="property-rental-tab">
    <section class="grid gap-3" aria-labelledby="property-engagements-title">
      <h2 id="property-engagements-title" class="text-base font-semibold">
        {{ t('properties.detail.rental.engagementsTitle') }}
      </h2>
      <ul
        v-if="engagements && engagements.length > 0"
        class="divide-y rounded-xl border dark:border-input"
      >
        <li
          v-for="engagement in engagements"
          :key="engagement.id"
          class="flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3 text-sm"
          data-testid="engagement-row"
        >
          <RouterLink
            :to="{ name: 'agency.engagements.view', params: { id: engagement.id } }"
            class="rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            {{ label('properties.detail.engagementTypes', engagement.engagement_type) }}
          </RouterLink>
          <Badge :variant="statusVariant(engagement.status)">
            {{ label('properties.detail.rental.engagementStatuses', engagement.status) }}
          </Badge>
          <span class="text-muted-foreground">
            {{ period(engagement.start_date, engagement.end_date) }}
          </span>
          <span v-if="engagement.commission_rate" class="text-muted-foreground sm:ml-auto">
            {{
              t('properties.detail.rental.commission', {
                rate: formatNumber(engagement.commission_rate, locale),
              })
            }}
          </span>
        </li>
      </ul>
      <TabDataState
        v-else
        :state="engagementsError ? 'error' : engagementsPending ? 'pending' : 'empty'"
        empty-key="properties.detail.rental.noEngagements"
        error-key="properties.detail.rental.engagementsError"
        :retrying="engagementsRetrying"
        @retry="emit('retryEngagements')"
      />
    </section>

    <section class="grid gap-3" aria-labelledby="property-leases-title">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 id="property-leases-title" class="text-base font-semibold">
          {{ t('properties.detail.rental.leasesTitle') }}
        </h2>
        <Button v-if="auth.can('leases:create')" size="sm" as-child>
          <RouterLink
            :to="{ name: 'agency.leases.new', query: { propertyId } }"
            data-testid="property-new-lease"
          >
            {{ t('leases.actions.new') }}
          </RouterLink>
        </Button>
      </div>
      <div v-if="leases.length > 0" class="overflow-x-auto rounded-xl border dark:border-input">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('properties.detail.rental.lease') }}</TableHead>
              <TableHead>{{ t('properties.detail.rental.renter') }}</TableHead>
              <TableHead class="text-right">{{ t('properties.detail.rental.rent') }}</TableHead>
              <TableHead class="text-right">{{ t('properties.detail.lease.deposit') }}</TableHead>
              <TableHead>{{ t('properties.detail.rental.period') }}</TableHead>
              <TableHead>{{ t('properties.detail.lease.contractColumn') }}</TableHead>
              <TableHead>{{ t('properties.detail.rental.status') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="lease in leases" :key="lease.id" data-testid="lease-row">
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
                {{ formatMoney(lease.monthly_rent, locale) }}
              </TableCell>
              <TableCell class="text-right tabular-nums" data-testid="lease-deposit">
                {{ leaseDeposit(lease) ? formatMoney(leaseDeposit(lease)!, locale) : '—' }}
              </TableCell>
              <TableCell class="whitespace-nowrap">
                {{ period(lease.start_date, lease.end_date) }}
                <span
                  v-if="terms(lease)"
                  class="block max-w-44 text-xs whitespace-normal text-muted-foreground"
                  data-testid="lease-terms"
                >
                  {{ terms(lease) }}
                </span>
              </TableCell>
              <TableCell><LeaseContractLink :lease="lease" /></TableCell>
              <TableCell>
                <Badge :variant="statusVariant(lease.status)">
                  {{ label('properties.detail.rental.leaseStatuses', lease.status) }}
                </Badge>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <TabDataState
        v-else
        :state="
          leasesQuery.isError.value ? 'error' : leasesQuery.isPending.value ? 'pending' : 'empty'
        "
        empty-key="properties.detail.rental.noLeases"
        error-key="properties.detail.rental.leasesError"
        :retrying="leasesQuery.isFetching.value"
        @retry="leasesQuery.refetch()"
      />
    </section>
  </div>
</template>
