<script setup lang="ts">
import { computed } from 'vue'
import { Check } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber, formatRelativeTime } from '@/lib/format'
import { countOpenRepairs, propertyKeys } from '../api'

/**
 * The activity column of a property on the list: rent collected, open
 * repairs and the last inspection. The API has no rent-collected figure per
 * property yet, so that line shows a dash.
 */
const props = defineProps<{ propertyId: string; lastInspectionAt?: string | null }>()

const { t, locale } = useI18n()

const repairs = useQuery({
  queryKey: computed(() => propertyKeys.openRepairs(props.propertyId)),
  queryFn: ({ signal }) => countOpenRepairs(props.propertyId, signal),
  staleTime: 60_000,
  retry: false,
})

const inspected = computed(() =>
  props.lastInspectionAt
    ? formatRelativeTime(props.lastInspectionAt, locale.value)
    : t('properties.card.neverInspected'),
)
</script>

<template>
  <dl class="grid content-start gap-2 text-sm" :aria-label="t('properties.card.activity')">
    <div class="flex flex-wrap items-center gap-x-2">
      <dt class="inline-flex items-center gap-2 text-muted-foreground">
        <Check class="size-4 text-success" aria-hidden="true" />
        {{ t('properties.card.rentCollected') }}
      </dt>
      <dd
        class="font-medium"
        :title="t('properties.card.notAvailable')"
        data-testid="property-rent-collected"
      >
        <span aria-hidden="true">—</span>
        <span class="sr-only">{{ t('properties.card.notAvailable') }}</span>
      </dd>
    </div>
    <div class="flex flex-wrap items-center gap-x-2">
      <dt class="inline-flex items-center gap-2 text-muted-foreground">
        <Check class="size-4 text-success" aria-hidden="true" />
        {{ t('properties.card.openRepairs') }}
      </dt>
      <dd class="font-medium tabular-nums" data-testid="property-open-repairs">
        <Skeleton v-if="repairs.isPending.value" class="h-4 w-6" />
        <span v-else-if="repairs.data.value === undefined" class="text-muted-foreground">—</span>
        <span v-else :class="repairs.data.value > 0 && 'text-warning'">
          {{ formatNumber(repairs.data.value, locale) }}
        </span>
      </dd>
    </div>
    <div class="flex flex-wrap items-center gap-x-2">
      <dt class="inline-flex items-center gap-2 text-muted-foreground">
        <Check class="size-4 text-success" aria-hidden="true" />
        {{ t('properties.card.lastInspection') }}
      </dt>
      <dd class="font-medium" data-testid="property-inspection">{{ inspected }}</dd>
    </div>
  </dl>
</template>
