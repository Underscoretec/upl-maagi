<script setup lang="ts">
import { ArrowDown, ArrowUp, ArrowUpDown, ArrowUpRight } from '@lucide/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import { hasCharges, leaseStatusLabel, leaseStatusVariant, leaseUnitLine } from '../display'
import type { ApiLeaseListItem, LeaseSort, LeaseSortField } from '../types'

/**
 * One row per lease: number, property and unit, renter, dates, rent, status.
 * Every column but status sorts on the server (one column at a time).
 */
const props = defineProps<{
  leases: ApiLeaseListItem[]
  sort?: LeaseSort
  /** First load: skeleton rows. */
  loading?: boolean
  /** Show a checkbox per lease that can still change status. */
  selectable?: boolean
}>()
const emit = defineEmits<{ sort: [field: LeaseSortField] }>()
const selected = defineModel<string[]>('selected', { default: () => [] })

const canSelect = (lease: ApiLeaseListItem) => ['draft', 'pending', 'active'].includes(lease.status)
const selectableIds = computed(() => props.leases.filter(canSelect).map((l) => l.id))
const allSelected = computed(
  () =>
    selectableIds.value.length > 0 &&
    selectableIds.value.every((id) => selected.value.includes(id)),
)
function toggle(id: string, on: boolean) {
  selected.value = on ? [...selected.value, id] : selected.value.filter((other) => other !== id)
}

const { t, te, locale } = useI18n()
const router = useRouter()

/**
 * A click anywhere on a row opens the lease, like its number does (the link
 * stays the keyboard way in). Clicks on the row's own links, and selecting
 * text, do their own thing; Ctrl/Cmd+click opens it in a new tab.
 */
function openRow(event: MouseEvent, lease: ApiLeaseListItem) {
  if ((event.target as Element).closest('a, button, [data-select-cell]')) return
  if (window.getSelection()?.toString()) return
  const to = { name: 'agency.leases.view', params: { id: lease.id } }
  if (event.metaKey || event.ctrlKey) window.open(router.resolve(to).href, '_blank', 'noopener')
  else void router.push(to)
}

interface Column {
  id: 'lease' | 'property' | 'renter' | 'start' | 'end' | 'rent' | 'status'
  sort?: LeaseSortField
  numeric?: boolean
}
const COLUMNS: Column[] = [
  { id: 'lease', sort: 'lease_number' },
  { id: 'property', sort: 'property_name' },
  { id: 'renter', sort: 'renter_name' },
  { id: 'start', sort: 'start_date' },
  { id: 'end', sort: 'end_date' },
  { id: 'rent', sort: 'rent_amount', numeric: true },
  { id: 'status' },
]

const direction = (column: Column) =>
  column.sort && props.sort?.field === column.sort ? props.sort.direction : null

const ariaSort = (column: Column) => {
  const dir = direction(column)
  return dir === 'asc' ? 'ascending' : dir === 'desc' ? 'descending' : undefined
}

const date = (iso: string) => (iso ? formatDate(iso, locale.value) : '—')
</script>

<template>
  <div class="overflow-hidden rounded-xl border" data-testid="leases-table">
    <Table>
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead v-if="selectable" scope="col" class="w-10 pl-4">
            <Checkbox
              :model-value="allSelected"
              :disabled="!selectableIds.length"
              :aria-label="t('leases.bulk.selectAll')"
              data-testid="lease-select-all"
              @update:model-value="selected = $event === true ? selectableIds : []"
            />
          </TableHead>
          <TableHead
            v-for="column in COLUMNS"
            :key="column.id"
            scope="col"
            class="whitespace-nowrap text-muted-foreground first:pl-4"
            :class="column.numeric && 'text-right'"
            :aria-sort="ariaSort(column)"
          >
            <Button
              v-if="column.sort"
              variant="ghost"
              size="xs"
              class="-mx-2 font-medium text-muted-foreground"
              :data-testid="`lease-sort-${column.id}`"
              @click="emit('sort', column.sort)"
            >
              {{ t(`leases.columns.${column.id}`) }}
              <ArrowUp v-if="direction(column) === 'asc'" aria-hidden="true" />
              <ArrowDown v-else-if="direction(column) === 'desc'" aria-hidden="true" />
              <ArrowUpDown v-else class="opacity-40" aria-hidden="true" />
            </Button>
            <template v-else>{{ t(`leases.columns.${column.id}`) }}</template>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="lease-row-skeleton">
          <TableCell v-if="selectable" class="pl-4"><Skeleton class="size-4" /></TableCell>
          <TableCell class="pl-4"><Skeleton class="h-4 w-24" /></TableCell>
          <TableCell>
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-40" /><Skeleton class="h-3 w-28" />
            </div>
          </TableCell>
          <TableCell>
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-32" /><Skeleton class="h-3 w-16" />
            </div>
          </TableCell>
          <TableCell v-for="m in 3" :key="m"><Skeleton class="h-4 w-20" /></TableCell>
          <TableCell><Skeleton class="h-5 w-16" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow
          v-for="lease in leases"
          :key="lease.id"
          class="cursor-pointer"
          data-testid="lease-row"
          @click="openRow($event, lease)"
        >
          <TableCell v-if="selectable" class="pl-4" data-select-cell>
            <Checkbox
              v-if="canSelect(lease)"
              :model-value="selected.includes(lease.id)"
              :aria-label="t('leases.bulk.select', { number: lease.lease_number })"
              data-testid="lease-select"
              @update:model-value="toggle(lease.id, $event === true)"
            />
          </TableCell>
          <TableCell class="pl-4 whitespace-nowrap">
            <RouterLink
              :to="{ name: 'agency.leases.view', params: { id: lease.id } }"
              class="rounded-sm font-mono text-xs font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              data-testid="lease-link"
            >
              {{ lease.lease_number }}
            </RouterLink>
          </TableCell>
          <TableCell>
            <div class="grid min-w-44 justify-items-start">
              <!-- Another page: with an arrow, like the other lists. -->
              <RouterLink
                :to="{ name: 'agency.properties.view', params: { id: lease.property_id } }"
                class="inline-flex max-w-60 items-center gap-1 rounded-sm text-muted-foreground hover:text-foreground hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                :title="t('leases.table.openProperty', { name: lease.property_name ?? '' })"
                data-testid="lease-property-link"
              >
                <span class="truncate">{{
                  lease.property_name || t('leases.table.untitledProperty')
                }}</span>
                <ArrowUpRight class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
              </RouterLink>
              <span class="max-w-60 truncate text-xs text-muted-foreground">
                {{ leaseUnitLine(lease, t) }}
              </span>
            </div>
          </TableCell>
          <TableCell>
            <div v-if="lease.renter_name || lease.renter_code" class="grid min-w-36">
              <span class="max-w-52 truncate" :title="lease.renter_name ?? undefined">
                {{ lease.renter_name || '—' }}
              </span>
              <span v-if="lease.renter_code" class="font-mono text-xs text-muted-foreground">
                {{ lease.renter_code }}
              </span>
            </div>
            <span v-else class="text-muted-foreground">—</span>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">{{ date(lease.start_date) }}</TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">{{ date(lease.end_date) }}</TableCell>
          <TableCell class="text-right whitespace-nowrap tabular-nums">
            <div class="grid justify-items-end">
              <span>{{ formatMoney(lease.monthly_rent, locale) }}</span>
              <span
                v-if="hasCharges(lease)"
                class="text-xs text-muted-foreground"
                data-testid="lease-charges"
              >
                {{
                  t('leases.table.withCharges', {
                    amount: formatMoney(lease.total_monthly_charges!, locale),
                  })
                }}
              </span>
            </div>
          </TableCell>
          <TableCell>
            <Badge
              :variant="leaseStatusVariant(lease.status)"
              :data-testid="`lease-status-${lease.id}`"
            >
              {{ leaseStatusLabel(t, te, lease.status) }}
            </Badge>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
