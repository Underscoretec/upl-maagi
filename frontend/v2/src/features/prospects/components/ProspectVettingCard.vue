<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { getVettingStatus, prospectKeys } from '../api'

/**
 * The agency's checks on this applicant (GET /prospects/:id/vetting-status):
 * how far they are, the score against the pass mark, and the reasons when
 * they did not pass. Shown once vetting has started. A vetting without
 * checks (none are set up: backend request #39) says so instead of an empty
 * progress and a 0 score.
 */
const props = defineProps<{ prospectId: string }>()

const { t, locale } = useI18n()
const vetting = useQuery({
  queryKey: computed(() => [...prospectKeys.detail(props.prospectId), 'vetting']),
  queryFn: ({ signal }) => getVettingStatus(props.prospectId, signal),
  retry: (count, error) => !(isApiError(error) && error.status === 404) && count < 2,
})
const v = computed(() => vetting.data.value)
const progress = computed(() =>
  v.value?.total_steps ? Math.round((v.value.completed_steps / v.value.total_steps) * 100) : 0,
)
const finished = computed(() => !!v.value?.completed_at)
const notFound = computed(
  () =>
    vetting.isError.value && isApiError(vetting.error.value) && vetting.error.value.status === 404,
)
</script>

<template>
  <Card v-if="!notFound" class="py-4 sm:py-6" data-testid="prospect-vetting">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle class="flex items-center justify-between gap-2">
        <h2 class="text-base">{{ t('prospects.vetting.title') }}</h2>
        <Badge
          v-if="v && finished"
          :variant="v.passed ? 'success' : 'destructive'"
          data-testid="prospect-vetting-result"
        >
          {{ t(v.passed ? 'prospects.vetting.passed' : 'prospects.vetting.failed') }}
        </Badge>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 text-sm sm:px-6">
      <template v-if="vetting.isPending.value">
        <Skeleton class="h-4 w-40" /><Skeleton class="h-2 w-full" />
      </template>
      <p v-else-if="vetting.isError.value" class="text-destructive" role="alert">
        {{ t('prospects.vetting.loadError') }}
      </p>
      <p
        v-else-if="v && !v.total_steps"
        class="text-muted-foreground"
        data-testid="prospect-vetting-no-checks"
      >
        {{ t('prospects.vetting.noChecks') }}
      </p>
      <template v-else-if="v">
        <div class="grid gap-1.5">
          <div class="flex justify-between text-muted-foreground">
            <span>{{
              t('prospects.vetting.steps', { done: v.completed_steps, total: v.total_steps })
            }}</span>
            <span class="tabular-nums">{{ progress }} %</span>
          </div>
          <Progress :model-value="progress" />
        </div>
        <dl class="grid grid-cols-2 gap-x-4 gap-y-2">
          <dt class="text-muted-foreground">{{ t('prospects.vetting.score') }}</dt>
          <dd class="text-right font-medium tabular-nums">
            {{ Math.round(v.overall_score) }} / {{ Math.round(v.pass_threshold) }}
          </dd>
          <template v-if="v.started_at">
            <dt class="text-muted-foreground">{{ t('prospects.vetting.started') }}</dt>
            <dd class="text-right tabular-nums">{{ formatDate(v.started_at, locale) }}</dd>
          </template>
          <template v-if="v.completed_at">
            <dt class="text-muted-foreground">{{ t('prospects.vetting.completed') }}</dt>
            <dd class="text-right tabular-nums">{{ formatDate(v.completed_at, locale) }}</dd>
          </template>
        </dl>
        <ul
          v-if="v.failure_reasons?.length"
          class="grid list-disc gap-1 pl-5 text-destructive"
          data-testid="prospect-vetting-reasons"
        >
          <li v-for="(r, i) in v.failure_reasons" :key="i">{{ r }}</li>
        </ul>
      </template>
    </CardContent>
  </Card>
</template>
