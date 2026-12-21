<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { Archive, ArrowBigUp, ChevronDown, Ellipsis, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import { initials } from '@/features/owners/display'
import { formatDate, formatMoney } from '@/lib/format'
import { deleteUnit, propertyKeys, setUnitStatus } from '../api'
import { listPropertyLeases, propertyDetailKeys } from '../detail/api'
import type { ApiUnit } from '../types'
import {
  canRemoveUnit,
  rangeIds,
  rowStatusVariant,
  sortUnitRows,
  unitRows,
  type UnitSort,
  type UnitSortKey,
} from '../unitRows'

/**
 * A property's units with their current tenant and lease, on the list (a
 * property expanded) and on the detail page's Units tab. Rows are selected
 * with a click (Shift+Click for a range) to archive or delete them together.
 * PLACEHOLDER: "Due" waits for a per-lease balance in GET /leases.
 */
const props = defineProps<{
  propertyId: string
  units: ApiUnit[]
}>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const queryClient = useQueryClient()
const canEdit = computed(() => auth.can('properties:update'))

// The same query (and cache) as the Rental tab's leases.
const leasesQuery = useQuery({
  queryKey: computed(() => propertyDetailKeys.leases(props.propertyId)),
  queryFn: ({ signal }) => listPropertyLeases(props.propertyId, signal),
  staleTime: 60_000,
  retry: false,
})
const leases = computed(() => leasesQuery.data.value?.items ?? [])

const sort = ref<UnitSort>({ key: 'number', dir: 'asc' })
const rows = computed(() => sortUnitRows(unitRows(props.units, leases.value), sort.value))
const order = computed(() => rows.value.map((row) => row.unit.id))

function sortBy(key: UnitSortKey) {
  sort.value =
    sort.value.key === key
      ? { key, dir: sort.value.dir === 'asc' ? 'desc' : 'asc' }
      : { key, dir: 'asc' }
}
const ariaSort = (key: UnitSortKey) =>
  sort.value.key === key ? (sort.value.dir === 'asc' ? 'ascending' : 'descending') : undefined

// --- Selection -------------------------------------------------------------
const selected = ref(new Set<string>())
let anchor: string | null = null

// Units that went away (deleted, reloaded) leave the selection.
watch(order, (ids) => {
  const present = new Set(ids)
  const kept = [...selected.value].filter((id) => present.has(id))
  if (kept.length !== selected.value.size) selected.value = new Set(kept)
})

function toggle(id: string, range: boolean) {
  const next = new Set(selected.value)
  if (range && anchor) {
    const on = !next.has(id)
    for (const rid of rangeIds(order.value, anchor, id)) {
      if (on) next.add(rid)
      else next.delete(rid)
    }
  } else if (next.has(id)) next.delete(id)
  else next.add(id)
  anchor = id
  selected.value = next
}

function onRowClick(event: MouseEvent, id: string) {
  if (!canEdit.value) return
  // Clicks on the row's own controls (menu, checkbox) do their own thing.
  if ((event.target as Element).closest('button, a, input, [role="menuitem"]')) return
  toggle(id, event.shiftKey)
}

/** Shift+Click would also select the page's text. */
function onRowMouseDown(event: MouseEvent) {
  if (event.shiftKey) event.preventDefault()
}

const selectAll = () => {
  selected.value = new Set(order.value)
  anchor = null
}
const clearSelection = () => {
  selected.value = new Set()
  anchor = null
}

const selectedUnits = computed(() => props.units.filter((unit) => selected.value.has(unit.id)))
const archivable = computed(() =>
  selectedUnits.value.filter((unit) => canRemoveUnit(unit) && unit.status !== 'inactive'),
)
const deletable = computed(() => selectedUnits.value.filter(canRemoveUnit))

// --- Archive / delete ------------------------------------------------------
type Action = 'archive' | 'delete'
const notice = ref<{ action: Action; done: number; failed: number; kept: number } | null>(null)
/** The units to delete once confirmed, and how many were selected (rented ones are kept). */
const confirming = ref<{ ids: string[]; asked: number } | null>(null)

const mutation = useMutation({
  mutationFn: async ({ action, ids }: { action: Action; ids: string[] }) => {
    const results = await Promise.allSettled(
      ids.map((id) => (action === 'archive' ? setUnitStatus(id, 'inactive') : deleteUnit(id))),
    )
    return results.filter((result) => result.status === 'fulfilled').length
  },
  onSettled: () => queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
})

async function run(action: Action, units: ApiUnit[], asked: number) {
  const ids = units.map((unit) => unit.id)
  if (!ids.length) return
  notice.value = null
  const done = await mutation.mutateAsync({ action, ids }).catch(() => 0)
  notice.value = { action, done, failed: ids.length - done, kept: asked - ids.length }
  if (done === ids.length) clearSelection()
}

const archiveSelected = () => run('archive', archivable.value, selectedUnits.value.length)
const askDelete = (units: ApiUnit[]) => {
  confirming.value = {
    ids: units.filter(canRemoveUnit).map((unit) => unit.id),
    asked: units.length,
  }
}
async function confirmDelete() {
  if (!confirming.value) return
  const ids = new Set(confirming.value.ids)
  const asked = confirming.value.asked
  confirming.value = null
  await run(
    'delete',
    props.units.filter((unit) => ids.has(unit.id)),
    asked,
  )
}

// --- Display ---------------------------------------------------------------
const statusLabel = (status: string) => {
  if (status === 'notice') return t('properties.unitTable.notice')
  return te(`properties.unitStatuses.${status}`) ? t(`properties.unitStatuses.${status}`) : status
}
const date = (iso: string | null | undefined) => (iso ? formatDate(iso, locale.value) : '—')

const COLUMNS = ['status', 'rent', 'tenant', 'moveIn', 'due', 'leaseStart', 'leaseEnd'] as const
const SORTABLE: readonly string[] = ['status', 'tenant', 'moveIn'] satisfies UnitSortKey[]
/** The column's sort key, or null when it does not sort. */
const sortKey = (column: string) => (SORTABLE.includes(column) ? (column as UnitSortKey) : null)
</script>

<template>
  <div class="grid gap-3" data-testid="units-table">
    <div v-if="canEdit" class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-x-8 gap-y-2 text-sm">
        <p class="flex items-center gap-2 text-muted-foreground">
          <span class="text-foreground/80">{{ t('properties.unitTable.selectRow') }}</span>
          <span class="inline-flex items-center gap-0.5">
            <ArrowBigUp class="size-4" aria-hidden="true" />{{
              t('properties.unitTable.shiftClick')
            }}
          </span>
        </p>
        <p class="flex items-center gap-3" aria-live="polite">
          <span class="font-medium" data-testid="units-selected">{{
            t('properties.unitTable.selected', selected.size)
          }}</span>
          <span class="text-muted-foreground" aria-hidden="true">|</span>
          <button
            type="button"
            class="rounded-sm text-primary hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            data-testid="units-select-all"
            @click="selectAll"
          >
            {{ t('properties.unitTable.selectAll') }}
          </button>
          <span class="text-muted-foreground" aria-hidden="true">|</span>
          <button
            type="button"
            class="rounded-sm text-primary hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:pointer-events-none disabled:opacity-50"
            :disabled="selected.size === 0"
            data-testid="units-clear"
            @click="clearSelection"
          >
            {{ t('properties.unitTable.clear') }}
          </button>
        </p>
      </div>
      <div class="flex gap-2">
        <Button
          variant="outline"
          size="icon"
          :disabled="archivable.length === 0 || mutation.isPending.value"
          :aria-label="t('properties.unitTable.archiveSelected', archivable.length)"
          :title="t('properties.unitTable.archiveSelected', archivable.length)"
          data-testid="units-archive"
          @click="archiveSelected"
        >
          <Archive />
        </Button>
        <Button
          variant="outline"
          size="icon"
          :disabled="deletable.length === 0 || mutation.isPending.value"
          :aria-label="t('properties.unitTable.deleteSelected', deletable.length)"
          :title="t('properties.unitTable.deleteSelected', deletable.length)"
          data-testid="units-delete"
          @click="askDelete(selectedUnits)"
        >
          <Trash2 />
        </Button>
      </div>
    </div>

    <p v-if="notice" class="text-sm" role="status" data-testid="units-notice">
      {{ t(`properties.unitTable.done.${notice.action}`, notice.done) }}
      <template v-if="notice.failed">
        {{ t('properties.unitTable.done.failed', notice.failed) }}
      </template>
      <template v-if="notice.kept">
        {{ t('properties.unitTable.done.rentedKept', notice.kept) }}
      </template>
    </p>
    <p v-if="leasesQuery.isError.value" class="text-sm text-muted-foreground" role="status">
      {{ t('properties.unitTable.leasesError') }}
    </p>

    <div class="overflow-x-auto rounded-xl border bg-background dark:border-input dark:bg-input/10">
      <table class="w-full min-w-[60rem] text-sm">
        <caption class="sr-only">
          {{
            t('properties.unitTable.caption')
          }}
        </caption>
        <thead>
          <tr class="border-b text-left text-muted-foreground">
            <th scope="col" class="h-12 px-5 font-normal whitespace-nowrap">
              {{ t('properties.unitTable.columns.number') }}
            </th>
            <th
              v-for="column in COLUMNS"
              :key="column"
              scope="col"
              class="h-12 px-4 font-normal whitespace-nowrap"
              :aria-sort="sortKey(column) ? ariaSort(sortKey(column)!) : undefined"
            >
              <button
                v-if="sortKey(column)"
                type="button"
                class="-mx-1 inline-flex items-center gap-1 rounded-sm px-1 hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                :data-testid="`units-sort-${column}`"
                @click="sortBy(sortKey(column)!)"
              >
                {{ t(`properties.unitTable.columns.${column}`) }}
                <ChevronDown
                  class="size-3.5 transition-transform"
                  :class="sort.key === column && sort.dir === 'desc' && 'rotate-180'"
                  aria-hidden="true"
                />
              </button>
              <template v-else>{{ t(`properties.unitTable.columns.${column}`) }}</template>
            </th>
            <th v-if="canEdit" scope="col" class="h-12 w-12 px-2">
              <span class="sr-only">{{ t('properties.unitTable.columns.actions') }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="row in rows"
            :key="row.unit.id"
            class="border-b text-[0.9375rem] transition-colors last:border-b-0 has-[input:focus-visible]:bg-muted/60"
            :class="[
              canEdit && 'cursor-pointer hover:bg-muted/40',
              selected.has(row.unit.id) && 'bg-muted/70 hover:bg-muted/70',
            ]"
            :data-state="selected.has(row.unit.id) ? 'selected' : undefined"
            data-testid="unit-row"
            @mousedown="onRowMouseDown"
            @click="onRowClick($event, row.unit.id)"
          >
            <td class="h-[4.25rem] px-5 font-medium whitespace-nowrap">
              <label v-if="canEdit" class="contents">
                <input
                  type="checkbox"
                  class="sr-only"
                  :checked="selected.has(row.unit.id)"
                  :aria-label="t('properties.unitTable.select', { number: row.unit.unit_number })"
                  @click.stop="toggle(row.unit.id, ($event as MouseEvent).shiftKey)"
                />
              </label>
              {{ row.unit.unit_number }}
            </td>
            <td class="px-4">
              <Badge
                :variant="rowStatusVariant(row.status)"
                class="h-6 border-current bg-transparent px-2.5 text-sm font-normal dark:bg-transparent"
                :data-testid="`unit-status-${row.unit.unit_number}`"
              >
                {{ statusLabel(row.status) }}
              </Badge>
            </td>
            <td class="px-4 whitespace-nowrap tabular-nums">
              {{ row.rent ? formatMoney(row.rent, locale) : '—' }}
            </td>
            <td class="px-4">
              <span v-if="row.tenant" class="inline-flex items-center gap-2 whitespace-nowrap">
                <span
                  class="flex size-8 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-medium"
                  aria-hidden="true"
                  >{{ initials(row.tenant) }}</span
                >
                {{ row.tenant }}
              </span>
              <span v-else class="text-muted-foreground">—</span>
            </td>
            <td class="px-4 whitespace-nowrap">{{ date(row.lease?.move_in_date) }}</td>
            <!-- PLACEHOLDER: no balance per lease in GET /leases. -->
            <td class="px-4 text-muted-foreground">—</td>
            <td class="px-4 whitespace-nowrap">{{ date(row.lease?.start_date) }}</td>
            <td class="px-4 whitespace-nowrap">{{ date(row.lease?.end_date) }}</td>
            <td v-if="canEdit" class="px-2">
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="text-muted-foreground"
                    :aria-label="
                      t('properties.unitTable.rowActions', { number: row.unit.unit_number })
                    "
                    :data-testid="`unit-actions-${row.unit.unit_number}`"
                  >
                    <Ellipsis />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    :disabled="!canRemoveUnit(row.unit) || row.unit.status === 'inactive'"
                    @select="run('archive', [row.unit], 1)"
                  >
                    <Archive />
                    {{ t('properties.unitTable.archive') }}
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    variant="destructive"
                    :disabled="!canRemoveUnit(row.unit)"
                    @select="askDelete([row.unit])"
                  >
                    <Trash2 />
                    {{ t('properties.unitTable.delete') }}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Dialog :open="!!confirming" @update:open="(open) => !open && (confirming = null)">
      <DialogContent class="sm:max-w-md" data-testid="units-delete-dialog">
        <DialogHeader>
          <DialogTitle>
            {{ t('properties.unitTable.confirm.title', confirming?.ids.length ?? 0) }}
          </DialogTitle>
          <DialogDescription>{{ t('properties.unitTable.confirm.description') }}</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" @click="confirming = null">
            {{ t('properties.unitTable.confirm.cancel') }}
          </Button>
          <Button variant="destructive" data-testid="units-delete-confirm" @click="confirmDelete">
            {{ t('properties.unitTable.confirm.submit', confirming?.ids.length ?? 0) }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
