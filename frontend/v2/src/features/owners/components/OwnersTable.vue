<script setup lang="ts">
import { computed } from 'vue'
import { Eye, Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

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
import { useAuthStore } from '@/features/auth/store'
import type { OwnerColumn } from '../columns'
import { ownerDisplayName } from '../display'
import type { ApiOwner } from '../types'
import OwnerRowMenu from './OwnerRowMenu.vue'
import OwnerTableCell from './OwnerTableCell.vue'

const props = defineProps<{
  owners: ApiOwner[]
  /** The columns shown, in order (the name first). */
  columns: OwnerColumn[]
  /** First load: skeleton rows instead of owners. */
  loading?: boolean
  /** The user may activate and deactivate owners (owners:approve). */
  canChangeStatus?: boolean
}>()
const emit = defineEmits<{ status: [owner: ApiOwner, status: 'active' | 'inactive'] }>()

/** Ids of the checked rows (for bulk actions). */
const selected = defineModel<string[]>('selected', { default: () => [] })

const { t } = useI18n()
const auth = useAuthStore()
const canEdit = computed(() => auth.can('owners:write'))

const rows = computed(() =>
  props.owners.map((owner) => ({
    owner,
    name: ownerDisplayName(owner),
  })),
)

const allChecked = computed(() => {
  const count = props.owners.filter((o) => selected.value.includes(o.id)).length
  if (count === 0) return false
  return count === props.owners.length ? true : 'indeterminate'
})

function toggleAll(checked: boolean | 'indeterminate') {
  const ids = props.owners.map((o) => o.id)
  selected.value =
    checked === true
      ? [...new Set([...selected.value, ...ids])]
      : selected.value.filter((id) => !ids.includes(id))
}

function toggleRow(id: string, checked: boolean | 'indeterminate') {
  selected.value =
    checked === true ? [...selected.value, id] : selected.value.filter((value) => value !== id)
}
</script>

<template>
  <div class="overflow-hidden rounded-xl border">
    <Table>
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="w-10 pl-4">
            <Checkbox
              :model-value="allChecked"
              :disabled="loading || owners.length === 0"
              :aria-label="t('owners.table.selectAll')"
              @update:model-value="toggleAll"
            />
          </TableHead>
          <TableHead
            v-for="column in columns"
            :key="column"
            class="text-muted-foreground"
            :data-testid="`owner-col-${column}`"
          >
            {{ t(`owners.columns.${column}`) }}
          </TableHead>
          <TableHead class="w-32"
            ><span class="sr-only">{{ t('owners.table.actions') }}</span></TableHead
          >
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="owner-row-skeleton">
          <TableCell class="pl-4"><Skeleton class="size-4" /></TableCell>
          <TableCell v-for="column in columns" :key="column">
            <div v-if="column === 'name'" class="flex items-center gap-3">
              <Skeleton class="size-9" />
              <div class="grid gap-1.5">
                <Skeleton class="h-3.5 w-32" /><Skeleton class="h-3 w-40" />
              </div>
            </div>
            <Skeleton v-else class="h-4 w-20" />
          </TableCell>
          <TableCell><Skeleton class="h-7 w-16" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow
          v-for="row in rows"
          :key="row.owner.id"
          :data-state="selected.includes(row.owner.id) ? 'selected' : undefined"
          data-testid="owner-row"
        >
          <TableCell class="pl-4">
            <Checkbox
              :model-value="selected.includes(row.owner.id)"
              :aria-label="t('owners.table.select', { name: row.name })"
              @update:model-value="toggleRow(row.owner.id, $event)"
            />
          </TableCell>

          <TableCell v-for="column in columns" :key="column">
            <OwnerTableCell :owner="row.owner" :name="row.name" :column="column" />
          </TableCell>

          <TableCell>
            <div class="flex items-center justify-end gap-1.5 pr-2">
              <Button
                v-if="canEdit"
                variant="outline"
                size="icon-sm"
                as-child
                :aria-label="t('owners.table.edit', { name: row.name })"
              >
                <RouterLink
                  :to="{ name: 'agency.owners.edit', params: { id: row.owner.id } }"
                  data-testid="edit-owner"
                >
                  <Pencil />
                </RouterLink>
              </Button>
              <Button
                variant="outline"
                size="icon-sm"
                as-child
                :aria-label="t('owners.table.view', { name: row.name })"
              >
                <RouterLink
                  :to="{ name: 'agency.owners.detail', params: { id: row.owner.id } }"
                  data-testid="view-owner"
                >
                  <Eye />
                </RouterLink>
              </Button>
              <OwnerRowMenu
                :owner="row.owner"
                :name="row.name"
                :can-change-status="!!canChangeStatus"
                @status="emit('status', row.owner, $event)"
              />
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
