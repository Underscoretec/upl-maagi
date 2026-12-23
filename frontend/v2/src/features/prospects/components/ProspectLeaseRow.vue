<script setup lang="ts">
import { computed } from 'vue'
import { FileText } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { getLease, leaseKeys } from '@/features/leases/api'
import { leaseStatusLabel, leaseStatusVariant } from '@/features/leases/display'
import { formatDate } from '@/lib/format'

/** The prospect's lease (as the old app shows it): number, status and dates, linking to it. */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const { data: lease, isPending } = useQuery({
  queryKey: computed(() => leaseKeys.detail(props.id)),
  queryFn: ({ signal }) => getLease(props.id, signal),
})
const dates = computed(() => {
  const l = lease.value
  if (!l?.start_date) return null
  const start = formatDate(l.start_date, locale.value)
  const end = l.end_date ? formatDate(l.end_date, locale.value) : '…'
  return `${start} – ${end}`
})
</script>

<template>
  <RouterLink
    :to="{ name: 'agency.leases.view', params: { id }}"
    class="flex items-start gap-3 rounded-lg border p-3 hover:bg-muted/50 focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
    data-testid="prospect-lease"
  >
    <span
      class="flex size-8 shrink-0 items-center justify-center rounded-full bg-info/10 text-info"
      aria-hidden="true"
    >
      <FileText class="size-4" />
    </span>
    <div v-if="isPending" class="grid flex-1 gap-1.5 pt-0.5">
      <Skeleton class="h-4 w-32" />
      <Skeleton class="h-3 w-48" />
    </div>
    <div v-else class="grid min-w-0 gap-0.5">
      <span class="flex flex-wrap items-center gap-2 text-sm font-medium">
        {{ lease?.lease_number || t('prospects.detail.openLease') }}
        <Badge v-if="lease" :variant="leaseStatusVariant(lease.status)">
          {{ leaseStatusLabel(t, te, lease.status) }}
        </Badge>
      </span>
      <span v-if="dates" class="text-xs text-muted-foreground tabular-nums">{{ dates }}</span>
    </div>
  </RouterLink>
</template>
