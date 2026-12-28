<script setup lang="ts">
import { Clock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate } from '@/lib/format'
import { kindLabel } from '../display'
import type { Deadline } from '../types'

/** The month's scheduled events from the calendar, soonest first. */
defineProps<{ rows: Deadline[]; loading?: boolean }>()

const { t, te, locale } = useI18n()
</script>

<template>
  <Card class="gap-0 py-0" data-testid="control-deadlines">
    <CardContent class="grid gap-3 p-5">
      <h2 class="text-sm font-semibold">{{ t('controlCenter.deadlines.title') }}</h2>
      <div v-if="loading" class="grid gap-2">
        <Skeleton v-for="i in 3" :key="i" class="h-9" />
      </div>
      <p
        v-else-if="rows.length === 0"
        class="text-sm text-muted-foreground"
        data-testid="control-deadlines-empty"
      >
        {{ t('controlCenter.deadlines.empty') }}
      </p>
      <ul v-else class="grid gap-3">
        <li
          v-for="row in rows"
          :key="row.key"
          class="flex items-start gap-3"
          :data-testid="`control-deadline-${row.key}`"
        >
          <Clock class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <div class="min-w-0">
            <p class="truncate text-sm font-medium" :title="row.label">{{ row.label }}</p>
            <p class="text-xs text-muted-foreground">
              {{ formatDate(row.due_date, locale)
              }}<template v-if="row.kind"> · {{ kindLabel(t, te, row.kind) }}</template>
            </p>
          </div>
        </li>
      </ul>
    </CardContent>
  </Card>
</template>
