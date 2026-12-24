<script setup lang="ts">
import { FileText } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { getLease, leaseKeys } from '@/features/leases/api'
import { leaseStatusLabel, leaseStatusVariant } from '@/features/leases/display'
import { formatDate } from '@/lib/format'

/** The lease made for this prospect: its number, status and dates, linking to it. */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()

const {
  data: lease,
  isPending,
  isError,
} = useQuery({
  queryKey: leaseKeys.detail(props.id),
  queryFn: ({ signal }) => getLease(props.id, signal),
})
</script>

<template>
  <div class="flex min-w-0 items-start gap-3" data-testid="prospect-lease-row">
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <FileText class="size-4" />
    </span>
    <Skeleton v-if="isPending" class="mt-2 h-4 w-40" />
    <p v-else-if="isError || !lease" class="pt-2 text-sm text-muted-foreground">
      {{ t('prospects.detail.property.leaseUnavailable') }}
    </p>
    <div v-else class="grid gap-0.5">
      <div class="flex flex-wrap items-center gap-2">
        <RouterLink
          :to="{ name: 'agency.leases.view', params: { id: lease.id } }"
          class="text-sm font-medium underline-offset-4 hover:underline"
        >
          {{ lease.lease_number }}
        </RouterLink>
        <Badge :variant="leaseStatusVariant(lease.status)">
          {{ leaseStatusLabel(t, te, lease.status) }}
        </Badge>
      </div>
      <span class="text-xs text-muted-foreground tabular-nums">
        {{ formatDate(lease.start_date, locale) }} – {{ formatDate(lease.end_date, locale) }}
      </span>
    </div>
  </div>
</template>
