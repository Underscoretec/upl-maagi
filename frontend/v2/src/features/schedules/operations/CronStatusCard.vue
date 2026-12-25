<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { ChevronDown, RefreshCw } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Skeleton } from '@/components/ui/skeleton'
import { scheduleErrorKey } from '../api'
import { getCronStatus, operationKeys } from './api'

/**
 * Platform admin: what the server's scheduler reports. The fields are not
 * documented, so they are listed under the server's own names.
 */
const { t } = useI18n()
const open = ref(false)

const { data, isPending, isFetching, isError, error, refetch } = useQuery({
  queryKey: operationKeys.cronStatus(),
  queryFn: ({ signal }) => getCronStatus(signal),
  enabled: open,
})

const rows = computed(() =>
  Object.entries(data.value ?? {}).map(([key, value]) => ({
    name: key.split('_').join(' '),
    value:
      typeof value === 'boolean'
        ? t(value ? 'schedules.cronStatus.yes' : 'schedules.cronStatus.no')
        : value === null || value === ''
          ? '—'
          : typeof value === 'object'
            ? JSON.stringify(value)
            : String(value),
  })),
)
</script>

<template>
  <Card class="gap-0 py-0">
    <Collapsible v-model:open="open">
      <CollapsibleTrigger as-child>
        <Button
          variant="ghost"
          class="h-11 w-full justify-between px-4"
          data-testid="cron-status-toggle"
        >
          {{ t('schedules.cronStatus.title') }}
          <ChevronDown :class="open && 'rotate-180'" aria-hidden="true" />
        </Button>
      </CollapsibleTrigger>
      <CollapsibleContent class="grid gap-3 border-t px-4 py-3">
        <div v-if="isError" class="flex flex-wrap items-center gap-3 text-sm" role="alert">
          <p class="text-destructive">
            {{ t(scheduleErrorKey(error, 'schedules.cronStatus.error')) }}
          </p>
        </div>
        <Skeleton v-else-if="isPending" class="h-10 w-full" />
        <p v-else-if="!rows.length" class="text-sm text-muted-foreground">
          {{ t('schedules.cronStatus.empty') }}
        </p>
        <dl v-else class="grid grid-cols-1 gap-x-6 gap-y-1 text-sm sm:grid-cols-[auto_1fr]">
          <template v-for="row in rows" :key="row.name">
            <dt class="text-muted-foreground first-letter:uppercase">{{ row.name }}</dt>
            <dd class="min-w-0 break-all">{{ row.value }}</dd>
          </template>
        </dl>
        <Button variant="outline" size="sm" class="w-fit" :disabled="isFetching" @click="refetch()">
          <RefreshCw :class="isFetching && 'animate-spin'" aria-hidden="true" />
          {{ t('schedules.cronStatus.refresh') }}
        </Button>
      </CollapsibleContent>
    </Collapsible>
  </Card>
</template>
