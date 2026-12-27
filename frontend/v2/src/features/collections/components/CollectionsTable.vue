<script setup lang="ts">
import { ref, watch } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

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
import { formatDate, formatMoney } from '@/lib/format'
import { channelLabel, clearanceLabel, clearanceVariant, nextStep, payerName } from '../display'
import type { CollectionItem } from '../types'

/**
 * The incoming payments, newest first (old app: the Collections table). A row
 * opens in place to show its channel, reference, what was applied and the
 * next step; one row is open at a time.
 */
const props = defineProps<{ rows: CollectionItem[]; loading?: boolean }>()

const { t, te, locale } = useI18n()

const open = ref<string | null>(null)
watch(
  () => props.rows,
  (rows) => {
    if (open.value && !rows.some((r) => r.id === open.value)) open.value = null
  },
)
const toggle = (id: string) => (open.value = open.value === id ? null : id)

const money = (amount: number, currency: string) => formatMoney({ amount, currency }, locale.value)
</script>

<template>
  <Table data-testid="collections-table">
    <TableHeader>
      <TableRow class="hover:bg-transparent">
        <TableHead class="pl-4">{{ t('collections.table.date') }}</TableHead>
        <TableHead>{{ t('collections.table.renter') }}</TableHead>
        <TableHead class="text-right">{{ t('collections.table.amount') }}</TableHead>
        <TableHead>{{ t('collections.table.status') }}</TableHead>
        <TableHead class="w-12 pr-4">
          <span class="sr-only">{{ t('collections.table.details') }}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody>
      <template v-if="loading">
        <TableRow
          v-for="n in 6"
          :key="`skeleton-${n}`"
          :data-testid="`collections-row-skeleton-${n}`"
        >
          <TableCell class="pl-4"><Skeleton class="h-4 w-20" /></TableCell>
          <TableCell><Skeleton class="h-4 w-40" /></TableCell>
          <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-5 w-20 rounded-full" /></TableCell>
          <TableCell class="pr-4" />
        </TableRow>
      </template>
      <template v-for="row in loading ? [] : rows" :key="row.id">
        <TableRow
          class="cursor-pointer"
          :class="open === row.id && 'bg-muted/50'"
          :data-testid="`collections-row-${row.id}`"
          @click="toggle(row.id)"
        >
          <TableCell class="pl-4 align-top whitespace-nowrap tabular-nums">
            {{ formatDate(row.date, locale) }}
          </TableCell>
          <TableCell class="align-top">
            <div class="font-medium" :data-testid="`collections-payer-${row.id}`">
              {{ payerName(t, row) }}
            </div>
            <div v-if="row.property_unit" class="text-xs text-muted-foreground">
              {{ row.property_unit }}
            </div>
          </TableCell>
          <TableCell class="text-right align-top whitespace-nowrap">
            <div class="font-medium tabular-nums" :data-testid="`collections-amount-${row.id}`">
              {{ money(row.amount, row.currency) }}
            </div>
            <div
              v-if="row.unallocated_amount > 0"
              class="text-xs text-warning tabular-nums"
              :data-testid="`collections-unallocated-${row.id}`"
            >
              {{
                t('collections.table.unallocated', {
                  amount: money(row.unallocated_amount, row.currency),
                })
              }}
            </div>
          </TableCell>
          <TableCell class="align-top">
            <Badge
              :variant="clearanceVariant(row.clearance_state)"
              :data-testid="`collections-state-${row.id}`"
            >
              {{ clearanceLabel(t, te, row.clearance_state) }}
            </Badge>
          </TableCell>
          <TableCell class="pr-4 text-right align-top">
            <Button
              variant="ghost"
              size="icon-sm"
              :aria-expanded="open === row.id"
              :aria-controls="`collections-details-${row.id}`"
              :aria-label="t('collections.table.showDetails', { name: payerName(t, row) })"
              :data-testid="`collections-toggle-${row.id}`"
              @click.stop="toggle(row.id)"
            >
              <ChevronDown class="transition-transform" :class="open === row.id && 'rotate-180'" />
            </Button>
          </TableCell>
        </TableRow>
        <TableRow
          v-if="open === row.id"
          :id="`collections-details-${row.id}`"
          class="bg-muted/50 hover:bg-muted/50"
          :data-testid="`collections-details-${row.id}`"
        >
          <TableCell colspan="5" class="px-4 pt-1 pb-4 whitespace-normal">
            <dl class="grid grid-cols-2 gap-x-6 gap-y-3 text-sm sm:grid-cols-4">
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('collections.table.channel') }}</dt>
                <dd>{{ channelLabel(t, te, row.channel) }}</dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">
                  {{ t('collections.table.reference') }}
                </dt>
                <dd class="font-mono break-all">{{ row.reference || '—' }}</dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">
                  {{ t('collections.table.allocated') }}
                </dt>
                <dd class="tabular-nums">{{ money(row.allocated_amount, row.currency) }}</dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">
                  {{ t('collections.table.notApplied') }}
                </dt>
                <dd class="tabular-nums" :class="row.unallocated_amount > 0 && 'text-warning'">
                  {{ money(row.unallocated_amount, row.currency) }}
                </dd>
              </div>
              <div class="col-span-2 sm:col-span-4">
                <dt class="text-xs text-muted-foreground">{{ t('collections.nextStep.label') }}</dt>
                <dd :data-testid="`collections-next-${row.id}`">
                  {{ nextStep(t, te, row.clearance_state) }}
                </dd>
              </div>
            </dl>
          </TableCell>
        </TableRow>
      </template>
    </TableBody>
  </Table>
</template>
