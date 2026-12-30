<script setup lang="ts">
import { computed } from 'vue'
import { Activity, ArrowRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ToolbarButton from '@/components/ToolbarButton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatNumber } from '@/lib/format'
import { RECENT_MOST } from '../api'
import { activityTime, categoryLabel } from '../display'
import { canRetry } from '../errors'
import { statusVariant } from '../requests/display'
import { requestListErrorKey } from '../requests/errors'
import type { RequestPage } from '../requests/types'

/**
 * The newest maintenance requests, with a tab per category (those the dashboard
 * reports). `page` is kept on screen when a refresh fails.
 */
const props = defineProps<{
  page?: RequestPage
  categories: string[]
  category?: string
  loading?: boolean
  /** The rows are still the last choice's. */
  stale?: boolean
  error: unknown
  isError: boolean
  busy?: boolean
}>()
const emit = defineEmits<{ retry: []; show: [category?: string]; more: [] }>()

const { t, te, locale } = useI18n()
const router = useRouter()

const detail = (id: string) => ({ name: 'agency.maintenanceRequests.view', params: { id } })
/** A click anywhere on the row; the title is the link for keyboard users. */
function open(id: string, event: MouseEvent) {
  if ((event.target as HTMLElement).closest('a') || window.getSelection()?.toString()) return
  void router.push(detail(id))
}

const rows = computed(() => props.page?.rows ?? [])
const tabs = computed(() => {
  const names = [...props.categories]
  if (props.category && !names.includes(props.category)) names.push(props.category)
  return [
    { value: undefined, label: t('maintenance.activity.all') },
    ...names.map((value) => ({ value, label: categoryLabel(value, t) })),
  ]
})
const status = (value: string) =>
  te(`maintenance.requests.statuses.${value}`) ? t(`maintenance.requests.statuses.${value}`) : value
const list = computed(() => ({
  name: 'agency.maintenanceRequests',
  query: props.category ? { category: props.category } : {},
}))
</script>

<template>
  <section
    class="@container min-w-0 rounded-xl border bg-card"
    aria-labelledby="maintenance-activity-title"
    data-testid="maintenance-activity"
  >
    <header class="flex flex-wrap items-center gap-3 border-b p-4">
      <span
        class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary-accent"
        aria-hidden="true"
      >
        <Activity class="size-4" />
      </span>
      <div class="grid min-w-0 flex-1 basis-48 gap-0.5">
        <div class="flex flex-wrap items-center gap-2">
          <h2 id="maintenance-activity-title" class="text-sm font-semibold">
            {{ t('maintenance.activity.title') }}
          </h2>
          <Badge v-if="!isError && !loading" variant="tag-success">
            <span class="size-1.5 rounded-full bg-current" aria-hidden="true" />
            {{ t('maintenance.activity.live') }}
          </Badge>
        </div>
        <p class="text-xs text-muted-foreground">{{ t('maintenance.activity.subtitle') }}</p>
      </div>
      <div
        v-if="tabs.length > 1"
        class="flex flex-wrap gap-2"
        role="group"
        :aria-label="t('maintenance.activity.tabs')"
      >
        <ToolbarButton
          v-for="tab in tabs"
          :key="tab.value ?? 'all'"
          :variant="category === tab.value ? 'default' : 'outline'"
          :aria-pressed="category === tab.value"
          :data-testid="`maintenance-activity-tab-${tab.value ?? 'all'}`"
          @click="emit('show', tab.value)"
        >
          {{ tab.label }}
        </ToolbarButton>
      </div>
      <Button variant="link" size="sm" class="h-auto p-0" as-child>
        <RouterLink :to="list">
          {{ t('maintenance.activity.viewAll') }}<ArrowRight aria-hidden="true" />
        </RouterLink>
      </Button>
    </header>

    <div
      v-if="isError"
      role="status"
      class="flex flex-wrap items-center justify-between gap-3 p-4 text-sm text-destructive"
      data-testid="maintenance-activity-error"
    >
      {{ t(requestListErrorKey(error)) }}
      <Button
        v-if="canRetry(error)"
        variant="outline"
        size="sm"
        :disabled="busy"
        data-testid="maintenance-activity-retry"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </Button>
    </div>

    <div v-if="loading" class="grid gap-3 p-4" role="status" aria-busy="true">
      <Skeleton v-for="n in 3" :key="n" class="h-12" />
    </div>
    <p
      v-else-if="page && !rows.length && !isError"
      class="p-10 text-center text-sm text-muted-foreground"
    >
      {{ t(category ? 'maintenance.activity.emptyCategory' : 'maintenance.activity.empty') }}
    </p>
    <template v-else-if="rows.length">
      <div :class="stale && 'opacity-60'" :aria-busy="stale">
        <Table class="text-table! table-fixed">
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="pl-4 text-muted-foreground">
                {{ t('maintenance.requests.columns.title') }}
              </TableHead>
              <TableHead class="hidden w-1/5 text-muted-foreground @2xl:table-cell">
                {{ t('maintenance.requests.columns.property') }}
              </TableHead>
              <TableHead class="hidden w-32 text-muted-foreground @3xl:table-cell">
                {{ t('maintenance.requests.columns.category') }}
              </TableHead>
              <TableHead class="w-32 text-muted-foreground">
                {{ t('maintenance.requests.columns.status') }}
              </TableHead>
              <TableHead class="hidden w-28 pr-4 text-muted-foreground @xl:table-cell">
                {{ t('maintenance.requests.columns.reported') }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="row in rows"
              :key="row.id"
              class="cursor-pointer"
              data-testid="maintenance-activity-row"
              @click="open(row.id, $event)"
            >
              <TableCell class="pl-4 whitespace-normal">
                <div class="grid gap-0.5 wrap-anywhere">
                  <RouterLink
                    :to="detail(row.id)"
                    class="font-medium hover:underline focus-visible:underline"
                  >
                    {{ row.title || '—' }}
                  </RouterLink>
                  <span v-if="row.requester" class="text-xs text-muted-foreground">
                    {{ row.requester }}
                  </span>
                  <span v-if="row.property" class="text-xs text-muted-foreground @2xl:hidden">
                    {{ row.property }}
                  </span>
                </div>
              </TableCell>
              <TableCell class="hidden whitespace-normal wrap-anywhere @2xl:table-cell">
                {{ row.property || '—' }}
              </TableCell>
              <TableCell class="hidden whitespace-normal @3xl:table-cell">
                <Badge v-if="row.category" variant="muted">
                  {{ categoryLabel(row.category, t) }}
                </Badge>
              </TableCell>
              <TableCell class="whitespace-normal">
                <Badge v-if="row.status" :variant="statusVariant(row.status)">
                  {{ status(row.status) }}
                </Badge>
              </TableCell>
              <TableCell class="hidden pr-4 whitespace-nowrap @xl:table-cell">
                <time v-if="row.reportedAt" :datetime="row.reportedAt">
                  {{ activityTime(row.reportedAt, locale, t('maintenance.activity.justNow')) }}
                </time>
                <span v-else>—</span>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <footer class="flex flex-wrap items-center justify-between gap-2 border-t p-3">
        <p class="text-xs text-muted-foreground tabular-nums">
          {{
            t('maintenance.activity.showing', {
              shown: formatNumber(rows.length, locale),
              total: formatNumber(page!.total, locale),
            })
          }}
        </p>
        <Button
          v-if="rows.length < Math.min(page!.total, RECENT_MOST)"
          variant="outline"
          size="sm"
          :disabled="busy"
          data-testid="maintenance-activity-more"
          @click="emit('more')"
        >
          {{ t('maintenance.activity.more') }}
        </Button>
      </footer>
    </template>
  </section>
</template>
