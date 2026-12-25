<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { ChevronDown } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Skeleton } from '@/components/ui/skeleton'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { scheduleErrorKey } from '../api'
import { useScheduleRoutes } from '../composables/useScheduleRoutes'
import { formatLocalDateTime } from '../dates'
import { listUpcomingRuns, operationKeys } from './api'

/** What runs next. Closed at first, so the list page asks for nothing extra. */
const { t, locale } = useI18n()
const routes = useScheduleRoutes()

const WINDOWS = { day: 24, week: 168 } as const
type Window = keyof typeof WINDOWS
const SHOWN = 10

const open = ref(false)
const span = ref<Window>('day')
const hours = computed(() => WINDOWS[span.value])

const { data, isPending, isError, error, refetch } = useQuery({
  queryKey: computed(() => operationKeys.upcoming(hours.value)),
  queryFn: ({ signal }) => listUpcomingRuns(hours.value, signal),
  enabled: open,
})

const runs = computed(() =>
  [...(data.value ?? [])].sort((a, b) => a.next_run_at.localeCompare(b.next_run_at)),
)
const isDue = (iso: string) => new Date(iso).getTime() <= Date.now()

// A press on the chosen item would empty the group: keep the choice.
function setSpan(value: unknown) {
  if (value === 'day' || value === 'week') span.value = value
}
</script>

<template>
  <Card class="gap-0 py-0">
    <Collapsible v-model:open="open">
      <CollapsibleTrigger as-child>
        <Button
          variant="ghost"
          class="h-11 w-full justify-between px-4"
          data-testid="upcoming-toggle"
        >
          {{ t('schedules.upcoming.title') }}
          <ChevronDown :class="open && 'rotate-180'" aria-hidden="true" />
        </Button>
      </CollapsibleTrigger>
      <CollapsibleContent class="grid gap-3 border-t px-4 py-3">
        <ToggleGroup
          type="single"
          variant="outline"
          size="sm"
          :model-value="span"
          :aria-label="t('schedules.upcoming.window')"
          @update:model-value="setSpan"
        >
          <ToggleGroupItem value="day">{{ t('schedules.upcoming.day') }}</ToggleGroupItem>
          <ToggleGroupItem value="week" data-testid="upcoming-week">
            {{ t('schedules.upcoming.week') }}
          </ToggleGroupItem>
        </ToggleGroup>

        <div v-if="isError" class="flex flex-wrap items-center gap-3 text-sm" role="alert">
          <p class="text-destructive">
            {{ t(scheduleErrorKey(error, 'schedules.upcoming.error')) }}
          </p>
          <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
        </div>
        <Skeleton v-else-if="isPending" class="h-10 w-full" />
        <p v-else-if="!runs.length" class="text-sm text-muted-foreground">
          {{ t('schedules.upcoming.empty') }}
        </p>
        <ul v-else class="divide-y text-sm">
          <li
            v-for="run in runs.slice(0, SHOWN)"
            :key="run.schedule_id"
            class="flex flex-wrap items-center justify-between gap-2 py-2"
          >
            <RouterLink
              :to="routes.detail(run.schedule_id)"
              class="min-w-0 truncate font-medium hover:underline"
            >
              {{ run.schedule_name }}
            </RouterLink>
            <span class="text-muted-foreground">
              {{
                isDue(run.next_run_at)
                  ? t('schedules.upcoming.due')
                  : formatLocalDateTime(run.next_run_at, locale) || '—'
              }}
            </span>
          </li>
        </ul>
        <p v-if="runs.length > SHOWN" class="text-xs text-muted-foreground">
          {{ t('schedules.upcoming.more', { count: runs.length - SHOWN }) }}
        </p>
      </CollapsibleContent>
    </Collapsible>
  </Card>
</template>
