<script setup lang="ts">
import { computed } from 'vue'
import { useInfiniteQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { getScheduleHistory, scheduleKeys } from '../api'
import { formatLocalDateTime } from '../dates'
import { label, statusVariant } from '../display'

/** Past runs, newest first, ten at a time. */
const props = defineProps<{ id: string }>()
const { t, te, locale } = useI18n()

const { data, isPending, isError, refetch, hasNextPage, fetchNextPage, isFetchingNextPage } =
  useInfiniteQuery({
    queryKey: computed(() => scheduleKeys.history(props.id)),
    queryFn: ({ pageParam, signal }) => getScheduleHistory(props.id, pageParam, signal),
    initialPageParam: 0,
    getNextPageParam: (last) => {
      const next = last.offset + last.executions.length
      return last.executions.length && next < last.total ? next : undefined
    },
  })
const executions = computed(() => data.value?.pages.flatMap((p) => p.executions) ?? [])
</script>

<template>
  <Card data-testid="schedule-history">
    <CardHeader>
      <CardTitle>{{ t('schedules.history.title') }}</CardTitle>
    </CardHeader>
    <CardContent class="grid gap-3">
      <div v-if="isPending" class="grid gap-2" aria-busy="true">
        <Skeleton v-for="n in 3" :key="n" class="h-10 w-full" />
      </div>
      <div
        v-else-if="isError && !executions.length"
        class="flex flex-wrap items-center justify-between gap-3"
        role="alert"
      >
        <p class="text-destructive">{{ t('schedules.errors.history') }}</p>
        <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
      </div>
      <p v-else-if="!executions.length" class="text-muted-foreground">
        {{ t('schedules.history.empty') }}
      </p>
      <ul v-else class="divide-y">
        <li v-for="run in executions" :key="run.id" class="grid gap-1 py-2 first:pt-0">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="tabular-nums">{{ formatLocalDateTime(run.executed_at, locale) }}</span>
            <Badge :variant="statusVariant(run.status)">
              {{ label(t, te, 'statuses', run.status) }}
            </Badge>
          </div>
          <p class="text-xs text-muted-foreground">
            {{
              t('schedules.history.items', {
                processed: run.items_processed,
                succeeded: run.items_successful,
                failed: run.items_failed,
              })
            }}
            <template v-if="run.duration_ms !== undefined">
              · {{ t('schedules.history.duration', { ms: run.duration_ms }) }}
            </template>
          </p>
          <p v-if="run.error_message" class="text-xs break-words text-destructive">
            {{ run.error_message }}
          </p>
        </li>
      </ul>
      <Button
        v-if="hasNextPage"
        variant="outline"
        size="sm"
        class="justify-self-center"
        :disabled="isFetchingNextPage"
        @click="fetchNextPage()"
      >
        {{ t('schedules.history.more') }}
      </Button>
    </CardContent>
  </Card>
</template>
