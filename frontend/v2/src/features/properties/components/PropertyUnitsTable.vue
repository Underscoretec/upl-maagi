<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { Archive, ArrowBigUp, ChevronDown, Ellipsis, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { initials } from '@/features/owners/display'
import { formatDate, formatMoney } from '@/lib/format'
import { deleteUnit, propertyKeys, setUnitStatus } from '../api'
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
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Separator } from '@/components/ui/separator'
import { useToast } from '@/composables/useToast'

/**
 * A property's units with their current tenant and lease, on the list (a
 * property expanded) and on the detail page's Units tab. Rows are selected
 * with a click (Shift+Click for a range) to archive or delete them together.
 * The lease details come with each unit (`current_lease`): no request per lease.
 */
const props = defineProps<{
  propertyId: string
  units: ApiUnit[]
}>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const queryClient = useQueryClient()
const canEdit = computed(() => auth.can('properties:update'))

const { currency: agencyCurrency } = useAgencyCurrency()

const sort = ref<UnitSort>({ key: 'number', dir: 'asc' })
const rows = computed(() => sortUnitRows(unitRows(props.units, agencyCurrency.value), sort.value))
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

const COLUMNS = [
  'floor',
  'status',
  'rent',
  'tenant',
  'moveIn',
  'due',
  'leaseStart',
  'leaseEnd',
] as const
const SORTABLE: readonly string[] = ['status', 'tenant', 'moveIn'] satisfies UnitSortKey[]
/** The column's sort key, or null when it does not sort. */
const sortKey = (column: string) => (SORTABLE.includes(column) ? (column as UnitSortKey) : null)

useToast().follow(
  notice,
  ({ action, done, failed, kept }) => {
    const parts = [t(`properties.unitTable.done.${action}`, done)]
    if (failed) parts.push(t('properties.unitTable.done.failed', failed))
    if (kept) parts.push(t('properties.unitTable.done.rentedKept', kept))
    const kind = failed ? (done ? 'warning' : 'error') : 'success'
    return { kind, message: parts.join(' '), testId: 'units-notice' }
  },
  () => (notice.value = null),
)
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
          <Separator orientation="vertical" class="h-4" />
          <Button
            variant="link"
            class="h-auto p-0"
            data-testid="units-select-all"
            @click="selectAll"
          >
            {{ t('properties.unitTable.selectAll') }}
          </Button>
          <Separator orientation="vertical" class="h-4" />
          <Button
            variant="link"
            class="h-auto p-0"
            :disabled="selected.size === 0"
            data-testid="units-clear"
            @click="clearSelection"
          >
            {{ t('properties.unitTable.clear') }}
          </Button>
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

    <div class="overflow-hidden rounded-xl border bg-background dark:bg-input/10">
      <Table class="min-w-[60rem]">
        <TableCaption class="sr-only">{{ t('properties.unitTable.caption') }}</TableCaption>
        <TableHeader>
          <TableRow class="hover:bg-transparent">
            <TableHead scope="col" class="h-12 px-5 font-normal text-muted-foreground">
              {{ t('properties.unitTable.columns.number') }}
            </TableHead>
            <TableHead
              v-for="column in COLUMNS"
              :key="column"
              scope="col"
              class="h-12 px-4 font-normal text-muted-foreground"
              :aria-sort="sortKey(column) ? ariaSort(sortKey(column)!) : undefined"
            >
              <Button
                v-if="sortKey(column)"
                variant="ghost"
                size="xs"
                class="-mx-2 font-normal text-muted-foreground"
                :data-testid="`units-sort-${column}`"
                @click="sortBy(sortKey(column)!)"
              >
                {{ t(`properties.unitTable.columns.${column}`) }}
                <ChevronDown
                  class="size-3.5 transition-transform"
                  :class="sort.key === column && sort.dir === 'desc' && 'rotate-180'"
                  aria-hidden="true"
                />
              </Button>
              <template v-else>{{ t(`properties.unitTable.columns.${column}`) }}</template>
            </TableHead>
            <TableHead v-if="canEdit" scope="col" class="h-12 w-12 px-2">
              <span class="sr-only">{{ t('properties.unitTable.columns.actions') }}</span>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="row in rows"
            :key="row.unit.id"
            class="text-[0.9375rem] hover:bg-transparent data-[state=selected]:bg-muted/70 has-[[role=checkbox]:focus-visible]:bg-muted/60"
            :class="[
              canEdit && 'cursor-pointer hover:bg-muted/40',
              selected.has(row.unit.id) && 'bg-muted/70 hover:bg-muted/70',
            ]"
            :data-state="selected.has(row.unit.id) ? 'selected' : undefined"
            data-testid="unit-row"
            @mousedown="onRowMouseDown"
            @click="onRowClick($event, row.unit.id)"
          >
            <TableCell class="h-[4.25rem] px-5 font-medium">
              <!-- The row shows the selection; the checkbox is there for the keyboard and screen readers. -->
              <Checkbox
                v-if="canEdit"
                class="absolute sr-only"
                :model-value="selected.has(row.unit.id)"
                :aria-label="t('properties.unitTable.select', { number: row.unit.unit_number })"
                @click.stop="toggle(row.unit.id, ($event as MouseEvent).shiftKey)"
              />
              {{ row.unit.unit_number }}
            </TableCell>
            <TableCell
              class="px-4 tabular-nums"
              :data-testid="`unit-floor-${row.unit.unit_number}`"
            >
              {{ row.unit.floor_number ?? '—' }}
            </TableCell>
            <TableCell class="px-4">
              <Badge
                :variant="rowStatusVariant(row.status)"
                class="h-6 border-current bg-transparent px-2.5 text-sm font-normal dark:bg-transparent"
                :data-testid="`unit-status-${row.unit.unit_number}`"
              >
                {{ statusLabel(row.status) }}
              </Badge>
            </TableCell>
            <TableCell class="px-4 tabular-nums">
              {{ row.rent ? formatMoney(row.rent, locale) : '—' }}
            </TableCell>
            <TableCell class="px-4">
              <span v-if="row.tenant" class="inline-flex items-center gap-2 whitespace-nowrap">
                <Avatar class="size-8" aria-hidden="true"
                  ><AvatarFallback class="bg-background text-xs font-medium text-foreground">{{
                    initials(row.tenant)
                  }}</AvatarFallback></Avatar
                >
                {{ row.tenant }}
              </span>
              <span v-else class="text-muted-foreground">—</span>
            </TableCell>
            <TableCell class="px-4">{{ date(row.lease?.move_in_date) }}</TableCell>
            <TableCell
              class="px-4 tabular-nums"
              :class="row.due && row.due.amount > 0 && 'text-warning'"
              :data-testid="`unit-due-${row.unit.unit_number}`"
            >
              {{ row.due ? formatMoney(row.due, locale) : '—' }}
            </TableCell>
            <TableCell class="px-4">{{ date(row.lease?.start_date) }}</TableCell>
            <TableCell class="px-4">{{ date(row.lease?.end_date) }}</TableCell>
            <TableCell v-if="canEdit" class="px-2">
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
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <AlertDialog :open="!!confirming" @update:open="(open) => !open && (confirming = null)">
      <AlertDialogContent class="sm:max-w-md" data-testid="units-delete-dialog">
        <AlertDialogHeader>
          <AlertDialogTitle>
            {{ t('properties.unitTable.confirm.title', confirming?.ids.length ?? 0) }}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {{ t('properties.unitTable.confirm.description') }}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel class="rounded-full">
            {{ t('properties.unitTable.confirm.cancel') }}
          </AlertDialogCancel>
          <Button
            variant="destructive"
            class="rounded-full"
            data-testid="units-delete-confirm"
            @click="confirmDelete"
          >
            {{ t('properties.unitTable.confirm.submit', confirming?.ids.length ?? 0) }}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>
