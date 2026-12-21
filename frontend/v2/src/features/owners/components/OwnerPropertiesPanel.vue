<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import ListPagination from '@/components/ListPagination.vue'
import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { Paginated } from '@/lib/api'
import { formatMoney, formatNumber } from '@/lib/format'
import type { ApiOwnerProperty, OwnerPropertyStats } from '../types'

/** The "Properties" tab: figures on top, then the owner's properties, paged. */
const props = defineProps<{
  stats: OwnerPropertyStats | undefined
  statsErrorKey: string | null
  page: Paginated<ApiOwnerProperty> | undefined
  loading: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ 'update:page': [page: number]; retry: [] }>()

const { t, te, locale } = useI18n()

const label = (group: string, value: string) =>
  te(`${group}.${value}`) ? t(`${group}.${value}`) : value
const where = (p: ApiOwnerProperty) => [p.city, p.country].filter(Boolean).join(', ')

const revenue = computed(() =>
  props.stats
    ? formatMoney(
        {
          amount: Math.round(props.stats.monthly_revenue),
          currency: props.stats.currency || 'XOF',
        },
        locale.value,
      )
    : '—',
)
const num = (value: number | undefined) =>
  value === undefined ? '—' : formatNumber(value, locale.value)
</script>

<template>
  <div class="grid gap-4" data-testid="owner-properties">
    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <StatCard
        :label="t('owners.detail.properties.total')"
        :value="num(stats?.total_properties)"
      />
      <StatCard :label="t('owners.detail.properties.units')" :value="num(stats?.total_units)" />
      <StatCard
        :label="t('owners.detail.properties.occupancy')"
        :value="stats ? `${formatNumber(Math.round(stats.occupancy_rate), locale)} %` : '—'"
      />
      <StatCard :label="t('owners.detail.properties.revenue')" :value="revenue" />
    </div>
    <p v-if="statsErrorKey" class="text-xs text-destructive" role="alert">{{ t(statsErrorKey) }}</p>

    <div v-if="loading && !page" class="grid gap-2" data-testid="owner-properties-loading">
      <Skeleton v-for="n in 4" :key="n" class="h-14 rounded-lg" />
    </div>

    <Alert
      v-else-if="errorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-properties-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <p
      v-else-if="!page || page.items.length === 0"
      class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
      data-testid="owner-properties-empty"
    >
      {{ t('owners.detail.properties.empty') }}
    </p>

    <template v-else>
      <ul class="grid gap-2">
        <li
          v-for="property in page.items"
          :key="property.id"
          class="flex flex-wrap items-center gap-3 rounded-xl border bg-background p-3 text-sm dark:bg-input/10"
          data-testid="owner-property-row"
        >
          <div class="grid min-w-0 flex-1 gap-0.5">
            <span class="truncate font-medium">{{ property.title }}</span>
            <span class="truncate text-xs text-muted-foreground">
              {{ [property.property_code, where(property)].filter(Boolean).join(' · ') }}
            </span>
          </div>
          <Badge variant="muted">{{ label('properties.types', property.property_type) }}</Badge>
          <Badge variant="info">{{ label('properties.statuses', property.property_status) }}</Badge>
        </li>
      </ul>
      <ListPagination
        :page="page.page"
        :page-size="page.pageSize"
        :total="page.total"
        :total-pages="page.totalPages"
        @update:page="emit('update:page', $event)"
      />
    </template>
  </div>
</template>
