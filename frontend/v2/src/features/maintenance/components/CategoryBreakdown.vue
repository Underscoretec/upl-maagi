<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber } from '@/lib/format'
import { CATEGORIES, categoryLabel } from '../display'
import { canRetry, maintenanceErrorKey } from '../errors'
import type { MaintenanceCategory } from '../types'

/**
 * Requests per category as bars on one axis, one hue (the brand's). Each row
 * opens the list on that category. `categories` null: the server's rows could
 * not be read.
 */
const props = defineProps<{
  categories?: MaintenanceCategory[] | null
  loading?: boolean
  isError?: boolean
  error?: unknown
  busy?: boolean
}>()
const emit = defineEmits<{ retry: [] }>()

const { t, locale } = useI18n()

const number = (value: number) => formatNumber(value, locale.value)
const percent = (value: number) =>
  new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 0 }).format(
    value / 100,
  )

/** Whole-number ticks: 0 to at least the largest count, in up to five steps. */
const axis = computed(() => {
  const max = Math.max(1, ...(props.categories ?? []).map((item) => item.count))
  const power = 10 ** Math.floor(Math.log10(max / 5 || 1))
  const step = Math.max(
    1,
    [1, 2, 5, 10].map((n) => n * power).find((n) => n * 5 >= max) ?? 10 * power,
  )
  const top = Math.ceil(max / step) * step
  return { top, ticks: Array.from({ length: top / step + 1 }, (_, i) => i * step) }
})
const total = computed(() => (props.categories ?? []).reduce((sum, item) => sum + item.count, 0))

const link = (category: string) =>
  CATEGORIES.includes(category)
    ? { name: 'agency.maintenanceRequests', query: { category } }
    : { name: 'agency.maintenanceRequests' }
const row = 'grid grid-cols-[minmax(0,6.5rem)_minmax(3rem,1fr)_2.75rem] items-center gap-3'
</script>

<template>
  <section
    class="flex min-w-0 flex-col rounded-xl border bg-card"
    aria-labelledby="maintenance-categories-title"
    data-testid="maintenance-categories"
  >
    <header class="flex flex-wrap items-start justify-between gap-2 border-b p-4">
      <div class="grid gap-0.5">
        <h2 id="maintenance-categories-title" class="text-sm font-semibold">
          {{ t('maintenance.categoriesTitle') }}
        </h2>
        <p v-if="categories?.length" class="text-xs text-muted-foreground">
          {{
            t('maintenance.categoriesSummary', {
              requests: number(total),
              categories: number(categories.length),
            })
          }}
        </p>
      </div>
      <Button variant="link" size="sm" class="h-auto p-0" as-child>
        <RouterLink :to="{ name: 'agency.maintenanceRequests' }">
          {{ t('maintenance.viewDetails') }}<ArrowRight aria-hidden="true" />
        </RouterLink>
      </Button>
    </header>

    <div
      v-if="isError"
      role="status"
      class="flex flex-wrap items-center justify-between gap-3 px-4 pt-3 text-sm text-destructive"
      data-testid="maintenance-categories-error"
    >
      {{ t(maintenanceErrorKey(error)) }}
      <Button
        v-if="canRetry(error)"
        variant="outline"
        size="sm"
        :disabled="busy"
        data-testid="maintenance-categories-retry"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </Button>
    </div>

    <div v-if="loading" class="grid gap-4 p-4" role="status" aria-busy="true">
      <Skeleton v-for="n in 3" :key="n" class="h-5" />
    </div>
    <p v-else-if="isError && !categories" class="p-4" />
    <p v-else-if="categories === null" class="p-10 text-center text-sm text-muted-foreground">
      {{ t('maintenance.categoriesUnreadable') }}
    </p>
    <p v-else-if="!categories?.length" class="p-10 text-center text-sm text-muted-foreground">
      {{ t('maintenance.noData') }}
    </p>
    <div v-else class="grid gap-1 p-4">
      <div :class="row" class="text-xs text-muted-foreground tabular-nums" aria-hidden="true">
        <span />
        <span class="flex justify-between">
          <span v-for="tick in axis.ticks" :key="tick">{{ number(tick) }}</span>
        </span>
        <span />
      </div>
      <ul class="grid gap-1">
        <li v-for="item in categories" :key="item.category" data-testid="maintenance-category">
          <RouterLink
            :to="link(item.category)"
            :class="row"
            class="rounded-md py-1.5 text-sm transition-colors hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            <span class="truncate" :title="categoryLabel(item.category, t)">
              {{ categoryLabel(item.category, t) }}
            </span>
            <span
              class="h-5 rounded-sm bg-muted bg-[linear-gradient(to_right,var(--border)_1px,transparent_1px)]"
              :style="{ backgroundSize: `${100 / (axis.ticks.length - 1)}% 100%` }"
            >
              <span
                v-if="item.count"
                class="flex h-full min-w-7 items-center justify-end rounded-sm bg-primary px-1.5 text-xs font-medium text-primary-foreground tabular-nums"
                :style="{ width: `${(item.count / axis.top) * 100}%` }"
              >
                {{ number(item.count) }}
              </span>
              <span v-else class="sr-only">0</span>
            </span>
            <span class="text-right text-xs text-muted-foreground tabular-nums">
              {{ percent(item.percentage) }}
            </span>
          </RouterLink>
        </li>
      </ul>
    </div>
  </section>
</template>
