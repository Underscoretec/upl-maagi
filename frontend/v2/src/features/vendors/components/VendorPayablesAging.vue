<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { ChevronDown, CircleCheck, Wallet } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney } from '@/lib/format'
import { getPayablesAging, vendorKeys } from '../api'
import VendorLoadError from './VendorLoadError.vue'

/**
 * What the agency owes its vendors, by age, with the five vendors owed most
 * (as the old app's card). It loads and fails on its own: a failure never reads
 * as "nothing owed", and the list below does not wait for it.
 */
const TOP = 5
const BANDS = ['total', 'current', 'days_31_60', 'days_61_90', 'days_90_plus'] as const

const { t, locale } = useI18n()
const aging = useQuery({
  queryKey: vendorKeys.aging(),
  queryFn: ({ signal }) => getPayablesAging(signal),
  refetchOnMount: 'always',
})

const report = computed(() => aging.data.value)
const nothingOwed = computed(
  () => !!report.value && BANDS.every((band) => report.value![band].amount === 0),
)
const top = computed(() =>
  [...(report.value?.by_vendor ?? [])]
    .sort((a, b) => b.balance.amount - a.balance.amount)
    .slice(0, TOP),
)
</script>

<template>
  <section class="@container grid min-w-0 gap-2" aria-labelledby="vendor-aging-title">
    <h2 id="vendor-aging-title" class="text-sm font-semibold">{{ t('vendors.aging.title') }}</h2>

    <VendorLoadError
      v-if="aging.isError.value"
      :error="aging.error.value"
      what="aging"
      :busy="aging.isFetching.value"
      data-testid="vendor-aging-error"
      @retry="aging.refetch()"
    />
    <div
      v-else-if="!report"
      class="grid grid-cols-2 gap-3 @3xl:grid-cols-5"
      role="status"
      :aria-label="t('vendors.aging.loading')"
    >
      <Skeleton v-for="n in 5" :key="n" class="h-24 rounded-xl" />
    </div>
    <p
      v-else-if="nothingOwed"
      class="flex items-center gap-2 rounded-xl border bg-card p-4 text-table text-muted-foreground"
      data-testid="vendor-aging-none"
    >
      <CircleCheck class="size-4 text-success" aria-hidden="true" />
      {{ t('vendors.aging.none') }}
    </p>
    <template v-else>
      <div class="grid grid-cols-2 gap-3 @3xl:grid-cols-5">
        <!-- A very large amount wraps inside its card. -->
        <StatCard
          v-for="band in BANDS"
          :key="band"
          :label="t(`vendors.aging.${band}`)"
          :value="formatMoney(report[band], locale)"
          :icon="band === 'total' ? Wallet : undefined"
          class="min-w-0 wrap-anywhere [&_p]:flex-wrap"
          :class="band === 'total' && 'col-span-2 @3xl:col-span-1'"
          :data-testid="`vendor-aging-${band}`"
        />
      </div>

      <Collapsible v-if="top.length" v-slot="{ open }">
        <CollapsibleTrigger as-child>
          <Button variant="ghost" size="sm" class="rounded-full" data-testid="vendor-aging-top">
            {{ t('vendors.aging.top') }}
            <ChevronDown
              class="transition-transform motion-reduce:transition-none"
              :class="open && 'rotate-180'"
              aria-hidden="true"
            />
          </Button>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <ul class="mt-2 divide-y rounded-xl border bg-card text-table">
            <li
              v-for="vendor in top"
              :key="vendor.vendor_id"
              class="flex items-center justify-between gap-3 px-4 py-2.5"
              data-testid="vendor-aging-row"
            >
              <RouterLink
                :to="{ name: 'agency.vendors.view', params: { id: vendor.vendor_id } }"
                class="min-w-0 rounded-sm font-medium wrap-anywhere underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                {{ vendor.vendor_name || '—' }}
              </RouterLink>
              <span class="text-right font-medium wrap-anywhere tabular-nums">
                {{ formatMoney(vendor.balance, locale) }}
              </span>
            </li>
          </ul>
        </CollapsibleContent>
      </Collapsible>
    </template>
  </section>
</template>
