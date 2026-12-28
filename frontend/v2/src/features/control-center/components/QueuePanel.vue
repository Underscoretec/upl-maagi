<script setup lang="ts">
import { ArrowRight, ChevronRight } from '@lucide/vue'
import { RouterLink } from 'vue-router'
import type { RouteLocationRaw } from 'vue-router'

import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'

export interface QueueRow {
  id: string
  label: string
  value: string
  /** Where it is handled; none when the user cannot open that page. */
  to?: RouteLocationRaw
  /** Red for what is blocked. */
  tone?: 'destructive' | 'success' | 'warning'
}

/**
 * A titled list of figures, each a link to where it is handled, and a button
 * to the page (old app: Receivables to finalise, Payments to prepare, Statements).
 */
defineProps<{
  title: string
  rows: QueueRow[]
  /** The button to the page; none when the user cannot open it. */
  action?: { label: string; to: RouteLocationRaw }
  loading?: boolean
  testid: string
}>()
</script>

<template>
  <Card class="gap-0 py-0" :data-testid="testid">
    <CardContent class="flex h-full flex-col gap-3 p-5">
      <h2 class="text-sm font-semibold">{{ title }}</h2>
      <ul class="-mx-2 flex-1">
        <li v-for="row in rows" :key="row.id">
          <component
            :is="row.to ? RouterLink : 'div'"
            :to="row.to"
            class="flex items-center justify-between gap-3 rounded-md px-2 py-1.5 text-sm"
            :class="
              row.to &&
              'hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none'
            "
            :data-testid="`${testid}-${row.id}`"
          >
            <span class="text-muted-foreground">{{ row.label }}</span>
            <Skeleton v-if="loading" class="h-4 w-16" />
            <span
              v-else
              class="flex items-center gap-1 font-medium tabular-nums"
              :class="{
                'text-destructive': row.tone === 'destructive',
                'text-success': row.tone === 'success',
                'text-warning': row.tone === 'warning',
              }"
            >
              {{ row.value }}
              <ChevronRight
                v-if="row.to"
                class="size-3.5 text-muted-foreground"
                aria-hidden="true"
              />
            </span>
          </component>
        </li>
      </ul>
      <Button v-if="action" as-child variant="outline" shape="pill" class="self-start">
        <RouterLink :to="action.to" :data-testid="`${testid}-open`">
          {{ action.label }}
          <ArrowRight />
        </RouterLink>
      </Button>
    </CardContent>
  </Card>
</template>
