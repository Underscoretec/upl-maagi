<script setup lang="ts">
import { computed } from 'vue'
import { Eye, Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import CopyChip from '@/components/CopyChip.vue'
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
import { useAuthStore } from '@/features/auth/store'
import { formatNumber } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import { OWNER_COLUMNS } from '../columns'
import { initials, ownerDisplayName, statusVariant, typeVariant } from '../display'
import type { ApiOwner } from '../types'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

const props = defineProps<{
  owners: ApiOwner[]
  /** First load: skeleton rows instead of owners. */
  loading?: boolean
}>()

/** Ids of the checked rows (for bulk actions). */
const selected = defineModel<string[]>('selected', { default: () => [] })

const { t, te, locale } = useI18n()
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

/** A label for a known enum value, or the raw value for one the app does not know yet. */
const label = (group: 'types' | 'statuses', value: string) =>
  te(`owners.${group}.${value}`) ? t(`owners.${group}.${value}`) : value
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
          <TableHead v-for="column in OWNER_COLUMNS" :key="column" class="text-muted-foreground">
            {{ t(`owners.columns.${column}`) }}
          </TableHead>
          <TableHead class="w-24"
            ><span class="sr-only">{{ t('owners.table.actions') }}</span></TableHead
          >
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="owner-row-skeleton">
          <TableCell class="pl-4"><Skeleton class="size-4" /></TableCell>
          <TableCell v-for="column in OWNER_COLUMNS" :key="column">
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

          <TableCell v-for="column in OWNER_COLUMNS" :key="column">
            <div v-if="column === 'name'" class="flex min-w-48 items-center gap-3">
              <Avatar class="size-9 rounded-md after:rounded-md" aria-hidden="true"
                ><AvatarFallback
                  class="rounded-md bg-background text-xs font-semibold text-foreground"
                  >{{ initials(row.name) }}</AvatarFallback
                ></Avatar
              >
              <div class="grid min-w-0">
                <!-- The name opens the owner, like the reference of an engagement. -->
                <RouterLink
                  :to="{ name: 'agency.owners.detail', params: { id: row.owner.id } }"
                  class="max-w-52 truncate rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                  :title="row.name"
                  data-testid="owner-name-link"
                  >{{ row.name }}</RouterLink
                >
                <span
                  class="max-w-52 truncate text-xs text-muted-foreground"
                  :title="row.owner.email"
                >
                  {{ row.owner.email }}
                </span>
              </div>
            </div>
            <template v-else-if="column === 'code'">
              <CopyChip v-if="row.owner.owner_code" :value="row.owner.owner_code" />
              <span v-else class="text-muted-foreground">—</span>
            </template>
            <Badge v-else-if="column === 'type'" :variant="typeVariant(row.owner.owner_type)">
              {{ label('types', row.owner.owner_type) }}
            </Badge>
            <span v-else-if="column === 'phone'" class="whitespace-nowrap tabular-nums">
              {{ row.owner.phone ? formatPhone(row.owner.phone) : '—' }}
            </span>
            <span v-else-if="column === 'properties'" class="tabular-nums">
              {{ formatNumber(row.owner.properties_count ?? 0, locale) }}
            </span>
            <Badge v-else-if="column === 'status'" :variant="statusVariant(row.owner.status)">
              {{ label('statuses', row.owner.status) }}
            </Badge>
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
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
