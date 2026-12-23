<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { leaseStatusLabel, leaseStatusVariant } from '@/features/leases/display'
import type { ApiLeaseListItem } from '@/features/leases/types'
import { formatDate, formatMoney } from '@/lib/format'
import { listRenterLeases, renterKeys } from '../api'
import { isRetryable, renterErrorKey } from '../errors'
import type { ApiRenter } from '../types'
import RenterSection from './RenterSection.vue'

const props = defineProps<{ renter: ApiRenter }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const page = ref(1)
watch(
  () => props.renter.id,
  () => (page.value = 1),
)

const leases = useQuery({
  queryKey: computed(() => renterKeys.leases(props.renter.id, page.value)),
  queryFn: ({ signal }) => listRenterLeases(props.renter.id, page.value, signal),
  placeholderData: keepPreviousData,
  retry: (failures, error) => failures < 1 && isRetryable(error),
})
const items = computed(() => leases.data.value?.items ?? [])
const totalPages = computed(() => leases.data.value?.totalPages ?? 0)

const DAY = 86_400_000
/** Whole UTC days until an active lease ends; null for the others. */
function daysLeft(lease: ApiLeaseListItem) {
  if (lease.status !== 'active') return null
  const end = Date.parse(lease.end_date.slice(0, 10))
  if (Number.isNaN(end)) return null
  return Math.round((end - Date.parse(new Date().toISOString().slice(0, 10))) / DAY)
}
const rows = computed(() => items.value.map((lease) => ({ lease, days: daysLeft(lease) })))
</script>

<template>
  <RenterSection :title="t('renters.detail.sections.leases')">
    <div v-if="leases.isPending.value" class="grid gap-2">
      <Skeleton v-for="n in 2" :key="n" class="h-14" />
    </div>

    <Alert v-else-if="leases.isError.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(renterErrorKey(leases.error.value)) }}
        <Button
          v-if="isRetryable(leases.error.value)"
          variant="outline"
          size="sm"
          @click="leases.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="rows.length === 0" class="flex flex-wrap items-center gap-3">
      <p class="text-sm text-muted-foreground">{{ t('renters.detail.leases.none') }}</p>
      <Button
        v-if="auth.can('leases:create') && renter.status === 'active'"
        as-child
        variant="outline"
        size="sm"
        class="rounded-full"
      >
        <RouterLink
          :to="{ name: 'agency.leases.new', params: { locale }, query: { renterId: renter.id } }"
        >
          {{ t('renters.actions.newLease') }}
        </RouterLink>
      </Button>
    </div>

    <ul v-else class="grid divide-y rounded-lg border">
      <li v-for="{ lease, days } in rows" :key="lease.id" data-testid="renter-lease">
        <RouterLink
          :to="{ name: 'agency.leases.view', params: { locale, id: lease.id } }"
          class="flex flex-wrap items-center justify-between gap-3 px-3 py-2.5 hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none focus-visible:ring-inset"
        >
          <span class="grid min-w-0 gap-0.5">
            <span class="truncate text-sm font-medium">
              {{
                [lease.property_name, lease.unit_number].filter(Boolean).join(' · ') ||
                lease.lease_number
              }}
            </span>
            <span class="text-xs text-muted-foreground tabular-nums">
              {{ lease.lease_number }} · {{ formatDate(lease.start_date, locale) }} –
              {{ formatDate(lease.end_date, locale) }}
            </span>
            <span
              v-if="days !== null && days >= 0"
              class="text-xs"
              :class="days <= 30 ? 'font-medium text-destructive' : 'text-muted-foreground'"
            >
              {{ t('renters.detail.leases.daysLeft', days) }}
            </span>
          </span>
          <span class="flex items-center gap-3">
            <span class="text-sm tabular-nums">{{ formatMoney(lease.monthly_rent, locale) }}</span>
            <Badge :variant="leaseStatusVariant(lease.status)">
              {{ leaseStatusLabel(t, te, lease.status) }}
            </Badge>
          </span>
        </RouterLink>
      </li>
    </ul>

    <div v-if="totalPages > 1" class="flex items-center justify-end gap-2">
      <span class="text-xs text-muted-foreground tabular-nums">{{ page }} / {{ totalPages }}</span>
      <Button variant="outline" size="sm" :disabled="page <= 1" @click="page--">
        {{ t('common.previous') }}
      </Button>
      <Button variant="outline" size="sm" :disabled="page >= totalPages" @click="page++">
        {{ t('common.next') }}
      </Button>
    </div>
  </RenterSection>
</template>
